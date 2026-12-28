import { useQueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useId, useState } from 'react';

import { getListDecisionTemplatesQueryKey, useCreateDecisionTemplate, useSaveDecisionTemplate } from '@/api/gen/endpoints/governance/governance';
import type { DecisionTemplate, LibraryDocument } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogTitleWithHint } from '@/components/ui/dialog';
import { InfoHint } from '@/components/ui/info-hint';
import { Input } from '@/components/ui/input';
import { Label, RequiredNote } from '@/components/ui/label';
import { selectClass } from '@/components/ui/select-class';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Textarea } from '@/components/ui/textarea';
import { isNoAccessProblem } from '@/features/identity/shell/entry';
import { RequestFallback } from '@/features/identity/shell/request-fallback';
import { boardOnlyText } from '@/features/identity/shell/use-rights';
import { uk } from '@/i18n/uk';

import { readAmount, writeAmount } from '../documents/amounts';
import { documentTitle, useDebounced, useDocumentPages } from '../documents/shared';
import { InlineAlert } from '../inline-alert';
import { LeaveDialog, useLeaveBlocker } from '../leave-guard';
import { PdfPages } from '../pdf-pages';
import { percentText } from '../protocols/computed';
import { MarksLegend } from '../protocols/preview';
import { insertTable } from '../protocols/tables';
import { useWide } from '../use-wide';
import { OriginalFile } from './original-file';
import { FactsConfirm, typedFacts } from './typed-facts';
import { useCaret } from './use-caret';
import { splitView, useSamplePreview } from './use-sample-preview';

const t = uk.decisionTemplates;
const tabs = uk.protocolLayouts;
const parts = ['report', 'motion', 'decision'] as const;
const partName = uk.protocolPage.proposal.part;
// The fields the server names when it lists typed facts.
const factFields = { '/name': t.name, '/context': t.context, '/report': partName.report, '/motion': partName.motion, '/decision': partName.decision };
// Counted in characters, as the server counts them.
const length = (text: string) => [...text.trim()].length;
// The largest area the API takes, in hundredths of a square metre.
const maxArea = 99999999999;

// What the form opens with: a saved template, one of the three beginnings, or nothing.
export type Start = { template?: DecisionTemplate; beginning?: (typeof t.beginnings)[number] };

type Field = keyof typeof t.fieldErrors;

export const fromStart = ({ template, beginning }: Start) => ({
  name: template?.name ?? beginning?.label ?? '',
  context: template?.context ?? beginning?.context ?? '',
  report: template?.report ?? beginning?.report ?? '',
  motion: template?.motion ?? beginning?.motion ?? '',
  decision: template?.decision ?? beginning?.decision ?? '',
  share: beginning?.share ?? template?.share_part != null,
  share_part: writeAmount(template?.share_part ?? null),
  share_whole: writeAmount(template?.share_whole ?? null),
  basis: template?.basis_document ?? null,
});
type Values = ReturnType<typeof fromStart>;

// The request body and the broken fields; areas go to hundredths without a float.
export function read(v: Values) {
  const errors: Partial<Record<Field, string>> = {};
  const name = v.name.trim();
  const context = v.context.trim();
  if (!name || length(name) > 100) errors.name = t.fieldErrors.name;
  // A note or a text of «Вирішили» is needed (AC-90).
  if (length(context) > 2000 || (!context && !length(v.decision))) errors.context = t.fieldErrors.context;
  for (const part of parts) if (length(v[part]) > 5000) errors[part] = t.fieldErrors[part];

  let part: number | null = null;
  let whole: number | null = null;
  const basis = v.share ? v.basis : null;
  if (v.share) {
    const area = (text: string) => {
      const n = readAmount(text);
      return n != null && n >= 1 && n <= maxArea ? n : null;
    };
    part = area(v.share_part);
    whole = area(v.share_whole);
    if (part === null || (whole !== null && part > whole)) errors.share_part = t.fieldErrors.share_part;
    if (whole === null) errors.share_whole = t.fieldErrors.share_whole;
  }
  const text = (value: string) => value.trim() || null;
  return { errors, data: { name, context, report: text(v.report), motion: text(v.motion), decision: text(v.decision), share_part: part, share_whole: whole, basis_document_id: basis?.id ?? null } };
}

export function TemplateForm({
  associationId,
  start,
  readOnly,
  reload,
  onClose,
}: {
  associationId: string;
  start: Start;
  readOnly: boolean;
  // The fresh list, undefined when it could not be read.
  reload: () => Promise<DecisionTemplate[] | undefined>;
  onClose: (saved: boolean) => void;
}) {
  const queryClient = useQueryClient();
  // The template as the person saw it; gone once it turns out to be deleted.
  const [template, setTemplate] = useState(start.template);
  const [initial, setInitial] = useState(() => fromStart(start));
  const [values, setValues] = useState(initial);
  const [tried, setTried] = useState(false);
  const [serverErrors, setServerErrors] = useState<Partial<Record<Field, string>>>({});
  const [gone, setGone] = useState(false);
  // The kept original goes with the next save.
  const [dropOriginal, setDropOriginal] = useState(false);
  const [picking, setPicking] = useState(false);

  const mutation = { onSettled: () => queryClient.invalidateQueries({ queryKey: getListDecisionTemplatesQueryKey(associationId) }) };
  const create = useCreateDecisionTemplate({ mutation });
  const save = useSaveDecisionTemplate({ mutation });
  const pending = create.isPending || save.isPending;
  const error = template ? save.error : create.error;

  const blocker = useLeaveBlocker(() => !readOnly && (dropOriginal || JSON.stringify(values) !== JSON.stringify(initial)));

  const id = useId();
  const [tab, setTab] = useState('text');
  const wide = useWide();
  const [kind, setKind] = useState<string>(t.kinds[0]!.suffix);
  const edit = <K extends keyof Values>(name: K, value: Values[K]) => {
    setValues((v) => ({ ...v, [name]: value }));
    setServerErrors((e) => ({ ...e, [name === 'basis' ? 'basis_document_id' : name]: undefined }));
  };

  const caret = useCaret<(typeof parts)[number]>('decision', (part) => values[part], (part, text) => edit(part, text));
  const checked = read(values);
  const { report, motion, decision } = checked.data;
  const preview = useSamplePreview(
    associationId,
    { layout_body: null, layout_id: null, report, motion, decision },
    wide || tab === 'preview',
    (r) => [r.report, r.motion, r.decision].every((x) => length(x ?? '') <= 5000),
  );

  if (error && (error.status === 401 || isNoAccessProblem(error))) {
    return (
      <RequestFallback
        error={error}
        onRetry={() => {
          create.reset();
          save.reset();
        }}
      />
    );
  }

  const info = error?.info as { code?: string; detail?: string } | undefined;
  const conflict = !!template && !!error && (error.status === 404 || info?.code === 'governance.template_conflict');
  // What the last save said is about the texts it sent: a change asks again.
  const sent = (template ? save.variables : create.variables)?.data;
  const same = !!sent && (['name', 'context', 'report', 'motion', 'decision'] as const).every((field) => sent[field] === checked.data[field]);
  const facts = same ? typedFacts(error) : undefined;
  const refusal =
    !error || conflict || Object.keys(serverErrors).length > 0 || typedFacts(error)
      ? undefined
      : info?.code === 'governance.template_limit_reached'
        ? t.limit(20)
        : info?.code === 'governance.storage_moving'
          ? uk.storage.moving
          : info?.code === 'identity.association_disabled'
            ? uk.association.disabled(info.detail ?? '')
            : (boardOnlyText(error) ?? t.failed);

  const errors = { ...serverErrors, ...(tried ? checked.errors : {}) };

  const send = (confirmed: boolean) => {
    setTried(true);
    setServerErrors({});
    if (Object.keys(checked.errors).length > 0) return;
    const answer = {
      onSuccess: () => onClose(true),
      onError: (err: unknown) => {
        const { info } = err as { info?: { errors?: { pointer: string }[] } };
        const names = (info?.errors ?? []).map((x) => x.pointer.slice(1)).filter((n): n is Field => n in t.fieldErrors);
        setServerErrors(Object.fromEntries(names.map((n) => [n, t.fieldErrors[n]])));
      },
    };
    setGone(false);
    const data = { ...checked.data, facts_confirmed: confirmed, ...(dropOriginal && { remove_example_file: true }) };
    if (template) save.mutate({ associationId, templateId: template.id, params: { revision: template.revision }, data }, answer);
    else create.mutate({ associationId, data }, answer);
  };

  const load = async () => {
    const items = await reload();
    if (!items) return;
    const current = items.find((x) => x.id === template?.id);
    save.reset();
    setServerErrors({});
    setTried(false);
    setDropOriginal(false);
    setTemplate(current);
    if (current) {
      const next = fromStart({ template: current });
      setInitial(next);
      setValues(next);
    } else {
      setGone(true);
    }
  };

  const field = (name: Field, label: string, hint: string | undefined, control: (p: React.ComponentProps<'input'>) => React.ReactNode, required = true) => {
    const message = errors[name];
    const describedBy = [message && `${id}-${name}-error`, hint && `${id}-${name}-hint`].filter(Boolean).join(' ');
    return (
      <div className="grid gap-1.5">
        <div className="flex items-center gap-1">
          <Label htmlFor={`${id}-${name}`} required={required && !readOnly}>
            {label}
          </Label>
          {hint && <InfoHint id={`${id}-${name}-hint`}>{hint}</InfoHint>}
        </div>
        {control({ id: `${id}-${name}`, readOnly, 'aria-required': (required && !readOnly) || undefined, 'aria-invalid': message ? true : undefined, 'aria-describedby': describedBy || undefined })}
        {message && (
          <p id={`${id}-${name}-error`} className="text-[13px] text-destructive">
            {message}
          </p>
        )}
      </div>
    );
  };

  const area = (name: 'share_part' | 'share_whole', label: string) =>
    field(name, label, undefined, (p) => <Input {...p} inputMode="decimal" value={values[name]} onChange={(e) => edit(name, e.target.value)} />);

  const variable = (name: string, words: string) => (
    <li key={name} className="flex flex-wrap items-center gap-x-2 text-[13px]">
      <Button type="button" variant="outline" className="h-auto min-h-8 max-w-full py-1 break-all whitespace-normal" onClick={() => caret.insert(`{${name}}`)}>
        {`{${name}}`}
      </Button>
      <span className="min-w-0 text-muted-foreground">{words}</span>
    </li>
  );

  const { share_part: part, share_whole: whole } = checked.data;
  const title = readOnly ? start.template!.name : template ? t.editTitle : t.newTitle;

  return (
    <form
      aria-label={title}
      noValidate
      onSubmit={(e) => {
        e.preventDefault();
        if (!readOnly) send(false);
      }}
      className="grid min-w-0 gap-4"
    >
      <h3 className="font-semibold break-words">{title}</h3>
      {conflict && (
        <InlineAlert
          title={t.conflict}
          action={
            <Button type="button" variant="outline" onClick={() => void load()}>
              {t.load}
            </Button>
          }
        >
          {t.loadHint}
        </InlineAlert>
      )}
      {gone && <InlineAlert tone="neutral" title={t.gone} />}
      {refusal && <InlineAlert title={refusal} />}
      <Tabs value={tab} onValueChange={setTab}>
        <TabsList aria-label={tabs.tabs} className="mb-4 lg:hidden">
          <TabsTrigger value="text">{tabs.text}</TabsTrigger>
          <TabsTrigger value="preview">{tabs.preview}</TabsTrigger>
        </TabsList>
        <div className={splitView}>
          <TabsContent value="text" forceMount className="grid min-w-0 gap-4 max-lg:data-[state=inactive]:hidden">
            {!readOnly && <RequiredNote />}
            {/* Off while saving: the form closes on success, and nothing typed meanwhile may be lost with it. */}
            <fieldset disabled={pending} className="grid min-w-0 gap-4">
              {field('name', t.name, undefined, (p) => (
                <Input {...p} value={values.name} onChange={(e) => edit('name', e.target.value)} />
              ))}
              <div className="flex items-center gap-1">
                <p className="text-sm font-medium">{t.textsTitle}</p>
                <InfoHint>{t.textsHint}</InfoHint>
              </div>
              {parts.map((part) => (
                <div key={part} className="contents">
                  {field(
                    part,
                    partName[part],
                    undefined,
                    (p) => <Textarea {...(p as React.ComponentProps<'textarea'>)} {...caret.bind(part)} rows={3} value={values[part]} onChange={(e) => edit(part, e.target.value)} />,
                    false,
                  )}
                </div>
              ))}
              {!readOnly && (
                <>
                  <Button type="button" variant="outline" className="justify-self-start" onClick={() => caret.put((text, _, to) => insertTable(text, to))}>
                    {uk.protocolPage.insertTable}
                  </Button>
                  <div className="grid min-w-0 gap-1.5">
                    <div className="flex items-center gap-1">
                      <p id={`${id}-variables`} className="text-sm font-medium">
                        {t.variables}
                      </p>
                      <InfoHint>{t.variablesHint}</InfoHint>
                    </div>
                    <Label htmlFor={`${id}-kind`}>{t.kind}</Label>
                    <select id={`${id}-kind`} className={selectClass} value={kind} onChange={(e) => setKind(e.target.value)}>
                      {t.kinds.map((k) => (
                        <option key={k.suffix} value={k.suffix}>
                          {k.label}
                        </option>
                      ))}
                    </select>
                    <ul aria-labelledby={`${id}-variables`} className="grid gap-1">
                      {t.cardVariables.map((v) => variable(`${v.name}_${kind}`, v.words))}
                      {t.otherVariables.map((v) => variable(v.name, v.words))}
                    </ul>
                  </div>
                </>
              )}
              {field('context', t.context, t.contextHint, (p) => (
                <Textarea {...(p as React.ComponentProps<'textarea'>)} value={values.context} onChange={(e) => edit('context', e.target.value)} />
              ), !values.decision.trim())}
              <label className="flex items-center gap-2 text-sm">
                <input type="checkbox" className="size-4 accent-primary" checked={values.share} disabled={readOnly} onChange={(e) => edit('share', e.target.checked)} />
                {t.share}
              </label>
              {values.share && (
                <>
                  {area('share_part', t.part)}
                  {area('share_whole', t.whole)}
                  {part !== null && whole !== null && part <= whole && (
                    <div className="flex items-center gap-1 text-sm">
                      <p>{t.percent(percentText({ part, whole }))}</p>
                      <InfoHint>{t.percentHint}</InfoHint>
                    </div>
                  )}
                  <div className="grid justify-items-start gap-1.5">
                    <p className="text-sm font-medium">{t.basis}</p>
                    {values.basis && (
                      <Link className="text-sm break-words underline" to="/o/$associationId/documents/$documentId" params={{ associationId, documentId: values.basis.id }}>
                        {documentTitle(values.basis)}
                      </Link>
                    )}
                    {!readOnly && (
                      <div className="flex flex-wrap gap-2">
                        <Button type="button" variant="outline" aria-describedby={errors.basis_document_id ? `${id}-basis-error` : undefined} onClick={() => setPicking(true)}>
                          {t.basisChoose}
                        </Button>
                        {values.basis && (
                          <Button type="button" variant="outline" onClick={() => edit('basis', null)}>
                            {t.basisRemove}
                          </Button>
                        )}
                      </div>
                    )}
                    {errors.basis_document_id && (
                      <p id={`${id}-basis-error`} className="text-[13px] text-destructive">
                        {errors.basis_document_id}
                      </p>
                    )}
                  </div>
                </>
              )}
            </fieldset>
            {template?.example_file && (
              <OriginalFile associationId={associationId} file={template.example_file} removing={dropOriginal} onRemove={readOnly || pending ? undefined : setDropOriginal} />
            )}
            {facts && <FactsConfirm facts={facts} fields={factFields} pending={pending} onConfirm={() => send(true)} />}
            <div className="flex flex-wrap gap-2">
              {!readOnly && (
                <Button type="submit" disabled={pending}>
                  {pending ? t.saving : t.save}
                </Button>
              )}
              <Button type="button" variant="outline" disabled={pending} onClick={() => onClose(false)}>
                {readOnly ? tabs.close : t.cancel}
              </Button>
            </div>
          </TabsContent>
          <TabsContent value="preview" forceMount className="min-w-0 space-y-2 max-lg:data-[state=inactive]:hidden lg:sticky lg:top-4">
            <p className="text-[13px] text-muted-foreground">{t.previewNote}</p>
            <MarksLegend marks={['unsure', 'fact']} />
            {preview.shown && <PdfPages query={preview.query} label={t.pages} className="lg:max-h-[calc(100svh-12rem)]" />}
          </TabsContent>
        </div>
      </Tabs>
      {picking && (
        <BasisPicker
          associationId={associationId}
          onPick={(d) => {
            edit('basis', d);
            setPicking(false);
          }}
          onClose={() => setPicking(false)}
        />
      )}
      <LeaveDialog blocker={blocker} />
    </form>
  );
}

// One document of the library; the picker of a protocol's item takes several and links them there.
function BasisPicker({ associationId, onPick, onClose }: { associationId: string; onPick: (d: LibraryDocument) => void; onClose: () => void }) {
  const [text, setText] = useState('');
  const q = useDebounced(text.trim());
  const query = useDocumentPages(associationId, q ? { q } : {});
  const documents = (query.data?.pages ?? []).flatMap((page) => page.data.items);

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="max-h-[90svh] overflow-y-auto">
        <DialogTitleWithHint hint={t.basisHint}>{t.basisTitle}</DialogTitleWithHint>
        <Input
          type="search"
          aria-label={uk.documents.search}
          placeholder={uk.documents.search}
          maxLength={200}
          value={text}
          onChange={(e) => setText(e.target.value)}
          // The dialog is outside the form on the page but inside it for React: Enter must not save the template.
          onKeyDown={(e) => e.key === 'Enter' && e.preventDefault()}
        />
        {query.isError && <RequestFallback error={query.error} onRetry={() => void query.refetch()} />}
        {query.isSuccess && documents.length === 0 && <p className="text-sm text-muted-foreground">{q ? uk.documents.noMatch : uk.documents.empty}</p>}
        {documents.length > 0 && (
          <ul aria-label={uk.documents.title} className="divide-y rounded-lg border">
            {documents.map((d) => (
              <li key={d.id}>
                <button type="button" className="w-full px-3 py-2 text-left text-sm break-words hover:bg-muted" onClick={() => onPick(d)}>
                  {documentTitle(d)}
                  <span className="block text-xs text-muted-foreground">{d.card.counterparty}</span>
                </button>
              </li>
            ))}
          </ul>
        )}
        {query.hasNextPage && (
          <Button type="button" variant="outline" disabled={query.isFetchingNextPage} onClick={() => query.fetchNextPage()}>
            {query.isFetchingNextPage ? uk.documents.loadingMore : uk.documents.more}
          </Button>
        )}
      </DialogContent>
    </Dialog>
  );
}
