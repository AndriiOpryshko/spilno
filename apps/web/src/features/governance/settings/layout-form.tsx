// The editor of a layout: one text with named variables, and beside it the protocol it prints (AC-127, AC-128).
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useId, useRef, useState } from 'react';

import { getPreviewSampleUrl, previewSample, useCreateProtocolLayout, useSaveProtocolLayout } from '@/api/gen/endpoints/governance/governance';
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

import { useDebounced } from '../documents/shared';
import { InlineAlert } from '../inline-alert';
import { LeaveDialog, useLeaveBlocker } from '../leave-guard';
import { PdfPages } from '../pdf-pages';
import { insertTable } from '../protocols/tables';
import type { ProblemError } from '../upload-refusal';
import { useWide } from '../use-wide';
import { useRefreshLayouts } from './layout-writes';
import { FactsConfirm, typedFacts } from './typed-facts';

const t = uk.protocolLayouts;
// A preview is made once the typing has paused this long, so that it does not flood the API.
const pause = 1000;

// What the form opens with: a saved layout, or the text a new one starts from.
export type LayoutStart = { layout?: ProtocolLayout; name: string; body: string };

// Counted in characters, as the server counts them.
const fits = (text: string, max: number) => {
  const n = [...text.trim()].length;
  return n > 0 && n <= max;
};

// Every broken rule of the text, in our words.
function reasonsOf(error: unknown) {
  const { status, info } = (error ?? {}) as { status?: number; info?: { errors?: { pointer: string; detail: string }[] } };
  if (status !== 422) return [];
  return [
    ...new Set(
      (info?.errors ?? [])
        .filter((e) => e.pointer !== '/name')
        .map((e) => {
          const [, rule, name] = /^(\w+) (\{.+\})$/.exec(e.detail) ?? [];
          return t.rules[rule ?? '']?.(name!) ?? t.fieldErrors.body;
        }),
    ),
  ];
}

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
  const [tab, setTab] = useState('text');
  const wide = useWide();
  const area = useRef<HTMLTextAreaElement>(null);
  const focused = useRef(false);
  const id = useId();

  const create = useCreateProtocolLayout({ mutation: { onSettled: refresh } });
  const save = useSaveProtocolLayout({ mutation: { onSettled: refresh } });
  const mutation = layout ? save : create;
  const pending = create.isPending || save.isPending;
  const error = mutation.error;
  const blocker = useLeaveBlocker(() => !readOnly && JSON.stringify(values) !== JSON.stringify(initial));
  const preview = useLayoutPreview(associationId, values.body, wide || tab === 'preview');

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
        : info?.code === 'identity.association_disabled'
          ? uk.association.disabled(info.detail ?? '')
          : (boardOnlyText(error) ?? t.failed);

  const nameError = (tried && !fits(values.name, 100)) || (error?.status === 422 && sent?.name === values.name && (error.info as { errors?: { pointer: string }[] })?.errors?.some((e) => e.pointer === '/name'));
  const bodyError = tried && !fits(values.body, 10000) ? t.fieldErrors.body : undefined;

  const send = (confirmed: boolean) => {
    setTried(true);
    if (!fits(values.name, 100) || !fits(values.body, 10000)) return;
    setGone(false);
    const data = { ...values, is_default: layout?.is_default ?? false, facts_confirmed: confirmed, remove_example_file: false };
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
    setLayout(current);
    if (current) {
      const next = { name: current.name, body: current.body };
      setInitial(next);
      setValues(next);
    } else {
      setGone(true);
    }
  };

  // At the caret, else at the end; the caret then stands after what was put in.
  const put = (change: (text: string, from: number, to: number) => { text: string; cursor: number }) => {
    const element = area.current!;
    const from = focused.current ? element.selectionStart : values.body.length;
    const next = change(values.body, from, focused.current ? element.selectionEnd : from);
    setValues((v) => ({ ...v, body: next.text }));
    requestAnimationFrame(() => {
      element.focus();
      element.setSelectionRange(next.cursor, next.cursor);
    });
  };
  const insert = (words: string) => put((text, from, to) => ({ text: text.slice(0, from) + words + text.slice(to), cursor: from + words.length }));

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
        <div className="grid items-start gap-6 lg:grid-cols-2">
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
                  ref={area}
                  rows={20}
                  readOnly={readOnly}
                  aria-required={readOnly ? undefined : true}
                  aria-invalid={bodyError || reasons.length > 0 ? true : undefined}
                  aria-describedby={described}
                  value={values.body}
                  onFocus={() => (focused.current = true)}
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
                  <Button type="button" variant="outline" className="justify-self-start" onClick={() => put((text, _, to) => insertTable(text, to))}>
                    {uk.protocolPage.insertTable}
                  </Button>
                  <div className="grid gap-1.5">
                    <p id={`${id}-variables`} className="text-sm font-medium">
                      {t.variables}
                    </p>
                    <ul aria-labelledby={`${id}-variables`} className="grid gap-1">
                      {t.variableWords.map((v) => (
                        <li key={v.name} className="flex flex-wrap items-center gap-x-2 text-[13px]">
                          <Button type="button" variant="outline" className="h-auto min-h-8 max-w-full py-1 break-all whitespace-normal" onClick={() => insert(`{${v.name}}`)}>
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

// The pages of an unsaved text. A text with broken rules keeps the last good pages on the screen.
function useLayoutPreview(associationId: string, body: string, visible: boolean) {
  const queryClient = useQueryClient();
  const text = useDebounced(body, pause);
  const key = [getPreviewSampleUrl(associationId), text];
  const query = useQuery(
    {
      queryKey: key,
      // The signal drops the request for a text that was typed over.
      queryFn: ({ signal }) => previewSample(associationId, { layout_body: text, layout_id: null, report: null, motion: null, decision: null }, { signal }),
      enabled: visible && fits(text, 10000),
      retry: false,
      gcTime: 0,
      refetchOnWindowFocus: false,
    },
    queryClient,
  );
  const [good, setGood] = useState(query.data);
  if (query.data && query.data !== good) setGood(query.data);
  const reasons = reasonsOf(query.error as ProblemError | null);
  const data = query.data ?? good;
  return {
    reasons,
    shown: !!data || reasons.length === 0,
    query: { data, error: reasons.length > 0 ? null : query.error, isFetching: query.isFetching, refetch: query.refetch },
  };
}
