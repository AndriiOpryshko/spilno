// The editor of a layout: one text with named variables, and beside it the protocol it prints (AC-127, AC-128).
import { useId, useState } from 'react';

import { useCreateProtocolLayout, useSaveProtocolLayout } from '@/api/gen/endpoints/governance/governance';
import type { ProtocolLayout } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { InfoHint } from '@/components/ui/info-hint';
import { Input } from '@/components/ui/input';
import { Label, RequiredNote } from '@/components/ui/label';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Textarea } from '@/components/ui/textarea';
import { isNoAccessProblem } from '@/features/identity/shell/entry';
import { RequestFallback } from '@/features/identity/shell/request-fallback';
import { boardOnlyText } from '@/features/identity/shell/use-rights';
import { uk } from '@/i18n/uk';

import { InlineAlert } from '../inline-alert';
import { LeaveDialog, useLeaveBlocker } from '../leave-guard';
import { PdfPages } from '../pdf-pages';
import { insertTable } from '../protocols/tables';
import { useWide } from '../use-wide';
import { useRefreshLayouts } from './layout-writes';
import { OriginalFile } from './original-file';
import { FactsConfirm, typedFacts } from './typed-facts';
import { useCaret } from './use-caret';
import { reasonsOf, splitView, useSamplePreview } from './use-sample-preview';

const t = uk.protocolLayouts;

// What the form opens with: a saved layout, or the text a new one starts from.
export type LayoutStart = { layout?: ProtocolLayout; name: string; body: string };

// Counted in characters, as the server counts them.
const fits = (text: string, max: number) => {
  const n = [...text.trim()].length;
  return n > 0 && n <= max;
};

export function LayoutForm({
  associationId,
  start,
  readOnly,
  reload,
  onClose,
}: {
  associationId: string;
  start: LayoutStart;
  readOnly: boolean;
  // The fresh list, undefined when it could not be read.
  reload: () => Promise<ProtocolLayout[] | undefined>;
  onClose: (saved: boolean) => void;
}) {
  const refresh = useRefreshLayouts(associationId);
  // The layout as the person saw it; gone once it turns out to be deleted.
  const [layout, setLayout] = useState(start.layout);
  const [initial, setInitial] = useState({ name: start.name, body: start.body });
  const [values, setValues] = useState(initial);
  const [tried, setTried] = useState(false);
  const [gone, setGone] = useState(false);
  // The kept original goes with the next save.
  const [dropOriginal, setDropOriginal] = useState(false);
  const [tab, setTab] = useState('text');
  const wide = useWide();
  const caret = useCaret<'body'>('body', () => values.body, (_, body) => setValues((v) => ({ ...v, body })));
  const id = useId();

  const create = useCreateProtocolLayout({ mutation: { onSettled: refresh } });
  const save = useSaveProtocolLayout({ mutation: { onSettled: refresh } });
  const mutation = layout ? save : create;
  const pending = create.isPending || save.isPending;
  const error = mutation.error;
  const blocker = useLeaveBlocker(() => !readOnly && (dropOriginal || JSON.stringify(values) !== JSON.stringify(initial)));
  const preview = useSamplePreview(
    associationId,
    { layout_body: values.body, layout_id: null, report: null, motion: null, decision: null },
    wide || tab === 'preview',
    (r) => fits(r.layout_body!, 10000),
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
  const conflict = !!layout && !!error && (error.status === 404 || info?.code === 'governance.layout_conflict');
  // What the last save said is about the text it sent.
  const sent = mutation.variables?.data;
  const facts = sent?.body === values.body ? typedFacts(error) : undefined;
  const saveReasons = sent?.body === values.body ? reasonsOf(error) : [];
  const reasons = [...new Set([...saveReasons, ...preview.reasons])];
  const refusal =
    !error || conflict || error.status === 422 || typedFacts(error)
      ? undefined
      : info?.code === 'governance.layout_limit_reached'
        ? t.limit(10)
        : info?.code === 'governance.storage_moving'
          ? uk.storage.moving
          : info?.code === 'identity.association_disabled'
            ? uk.association.disabled(info.detail ?? '')
            : (boardOnlyText(error) ?? t.failed);

  const nameError = (tried && !fits(values.name, 100)) || (error?.status === 422 && sent?.name === values.name && (error.info as { errors?: { pointer: string }[] })?.errors?.some((e) => e.pointer === '/name'));
  const bodyError = tried && !fits(values.body, 10000) ? t.fieldErrors.body : undefined;

  const send = (confirmed: boolean) => {
    setTried(true);
    if (!fits(values.name, 100) || !fits(values.body, 10000)) return;
    setGone(false);
    const data = { ...values, is_default: layout?.is_default ?? false, facts_confirmed: confirmed, remove_example_file: dropOriginal };
    const answer = { onSuccess: () => onClose(true) };
    if (layout) save.mutate({ associationId, layoutId: layout.id, params: { revision: layout.revision }, data }, answer);
    else create.mutate({ associationId, data }, answer);
  };

  const load = async () => {
    const items = await reload();
    if (!items) return;
    const current = items.find((x) => x.id === layout?.id);
    save.reset();
    setTried(false);
    setDropOriginal(false);
    setLayout(current);
    if (current) {
      const next = { name: current.name, body: current.body };
      setInitial(next);
      setValues(next);
    } else {
      setGone(true);
    }
  };

  const title = readOnly ? start.name : layout ? t.editTitle : t.newTitle;
  const described = [(bodyError || reasons.length > 0) && `${id}-body-error`, `${id}-markup`].filter(Boolean).join(' ');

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
        <TabsList aria-label={t.tabs} className="mb-4 lg:hidden">
          <TabsTrigger value="text">{t.text}</TabsTrigger>
          <TabsTrigger value="preview">{t.preview}</TabsTrigger>
        </TabsList>
        <div className={splitView}>
          <TabsContent value="text" forceMount className="grid min-w-0 gap-4 max-lg:data-[state=inactive]:hidden">
            {!readOnly && <RequiredNote />}
            {/* Off while saving: the form closes on success, and nothing typed meanwhile may be lost with it. */}
            <fieldset disabled={pending} className="grid min-w-0 gap-4">
              {!readOnly && (
                <div className="grid gap-1.5">
                  <Label htmlFor={`${id}-name`} required>
                    {t.name}
                  </Label>
                  <Input
                    id={`${id}-name`}
                    aria-required
                    aria-invalid={nameError ? true : undefined}
                    aria-describedby={nameError ? `${id}-name-error` : undefined}
                    value={values.name}
                    onChange={(e) => setValues((v) => ({ ...v, name: e.target.value }))}
                  />
                  {nameError && (
                    <p id={`${id}-name-error`} className="text-[13px] text-destructive">
                      {t.fieldErrors.name}
                    </p>
                  )}
                </div>
              )}
              <div className="grid gap-1.5">
                <div className="flex items-center gap-1">
                  <Label htmlFor={`${id}-body`} required={!readOnly}>
                    {t.body}
                  </Label>
                  <InfoHint id={`${id}-markup`}>{t.markup}</InfoHint>
                </div>
                <Textarea
                  id={`${id}-body`}
                  {...caret.bind('body')}
                  rows={20}
                  readOnly={readOnly}
                  aria-required={readOnly ? undefined : true}
                  aria-invalid={bodyError || reasons.length > 0 ? true : undefined}
                  aria-describedby={described}
                  value={values.body}
                  onChange={(e) => setValues((v) => ({ ...v, body: e.target.value }))}
                />
                <div id={`${id}-body-error`} role="status" className="text-[13px] text-destructive empty:sr-only">
                  {bodyError ??
                    (reasons.length > 0 && (
                      <>
                        <p>{t.reasons}</p>
                        <ul className="list-disc pl-5 break-words">
                          {reasons.map((r) => (
                            <li key={r}>{r}</li>
                          ))}
                        </ul>
                      </>
                    ))}
                </div>
              </div>
              {!readOnly && (
                <>
                  <Button type="button" variant="outline" className="justify-self-start" onClick={() => caret.put((text, _, to) => insertTable(text, to))}>
                    {uk.protocolPage.insertTable}
                  </Button>
                  <div className="grid gap-1.5">
                    <p id={`${id}-variables`} className="text-sm font-medium">
                      {t.variables}
                    </p>
                    <ul aria-labelledby={`${id}-variables`} className="grid gap-1">
                      {t.variableWords.map((v) => (
                        <li key={v.name} className="flex flex-wrap items-center gap-x-2 text-[13px]">
                          <Button type="button" variant="outline" className="h-auto min-h-8 max-w-full py-1 break-all whitespace-normal" onClick={() => caret.insert(`{${v.name}}`)}>
                            {`{${v.name}}`}
                          </Button>
                          <span className="min-w-0 text-muted-foreground">{v.required ? `${v.words} · ${t.required}` : v.words}</span>
                        </li>
                      ))}
                    </ul>
                  </div>
                </>
              )}
            </fieldset>
            {layout?.example_file && (
              <OriginalFile associationId={associationId} file={layout.example_file} removing={dropOriginal} onRemove={readOnly || pending ? undefined : setDropOriginal} />
            )}
            {facts && <FactsConfirm facts={facts} pending={pending} onConfirm={() => send(true)} />}
            <div className="flex flex-wrap gap-2">
              {!readOnly && (
                <Button type="submit" disabled={pending}>
                  {pending ? t.saving : t.save}
                </Button>
              )}
              <Button type="button" variant="outline" disabled={pending} onClick={() => onClose(false)}>
                {readOnly ? t.close : t.cancel}
              </Button>
            </div>
          </TabsContent>
          <TabsContent value="preview" forceMount className="min-w-0 space-y-2 max-lg:data-[state=inactive]:hidden lg:sticky lg:top-4">
            <p className="text-[13px] text-muted-foreground">{uk.protocolPage.preview.marks.fact}</p>
            {preview.reasons.length > 0 && <p className="text-[13px] text-destructive">{t.stale}</p>}
            {preview.shown && <PdfPages query={preview.query} label={t.pages} className="lg:max-h-[calc(100svh-12rem)]" />}
          </TabsContent>
        </div>
      </Tabs>
      <LeaveDialog blocker={blocker} />
    </form>
  );
}
