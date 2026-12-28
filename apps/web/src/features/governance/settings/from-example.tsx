// «Зі старого протоколу»: samples and a layout from an earlier protocol (AC-124–AC-126, AC-133, AC-134, ADR-0025).
// What goes to Google is exactly what stands in the fields, or a whole scan after its own press.
import { useQueryClient } from '@tanstack/react-query';
import { useId, useState } from 'react';

import {
  composeSamples,
  composeSamplesFromScan,
  getListDecisionTemplatesQueryKey,
  keepExampleFile,
  readExample,
  useCreateDecisionTemplate,
  useCreateProtocolLayout,
  useListDecisionTemplates,
} from '@/api/gen/endpoints/governance/governance';
import type { ExampleQuestion, SampleComposition } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { FileField } from '@/components/ui/file-field';
import { InfoHint } from '@/components/ui/info-hint';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { selectClass } from '@/components/ui/select-class';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Textarea } from '@/components/ui/textarea';
import { AssociationProblemNotice } from '@/features/identity/association/suspended-notice';
import { isNoAccessProblem } from '@/features/identity/shell/entry';
import { RequestFallback } from '@/features/identity/shell/request-fallback';
import { boardOnlyText } from '@/features/identity/shell/use-rights';
import { uk } from '@/i18n/uk';

import { InlineAlert } from '../inline-alert';
import { LeaveDialog, useLeaveBlocker } from '../leave-guard';
import { PdfPages } from '../pdf-pages';
import { MarksLegend } from '../protocols/preview';
import { checkFile, type ProblemError } from '../upload-refusal';
import { useWide } from '../use-wide';
import { type Fact, groupFacts, maxPages, maxText, pdfText, swapFact, variableName } from './example';
import { useRefreshLayouts } from './layout-writes';
import { fromStart, read } from './template-form';
import { FactsConfirm, typedFacts } from './typed-facts';
import { useCaret } from './use-caret';
import { reasonsOf, useSamplePreview } from './use-sample-preview';

const t = uk.fromExample;
const parts = ['report', 'motion', 'decision'] as const;
type Part = (typeof parts)[number];
const partName = uk.protocolPage.proposal.part;
const maxDocx = 10 * 1024 * 1024;
const length = (text: string) => [...text].length;

type Texts = { name: string } & Record<Part, string>;
// The texts as read and edited by hand, before a model.
type Draft = { layout: string; questions: (Texts & { key: number })[] };
// What may be saved: each once.
type Save = { use: boolean; saved?: string; error?: unknown; sent?: string };
type Sample = Texts & Save & { key: number; context: string };
type Layout = Save & { name: string; body: string };
type Result = { questions: Sample[]; layout: Layout | null; newFacts: string[] };

const empty = (key: number) => ({ key, name: '', report: '', motion: '', decision: '' });
const blank = (q: Texts) => !q.name && !q.report && !q.motion && !q.decision;
const fromApi = (q: ExampleQuestion, key: number) => ({ key, name: q.name, report: q.report ?? '', motion: q.motion ?? '', decision: q.decision ?? '' });
const toApi = (q: Texts): ExampleQuestion => ({ name: q.name, report: q.report || null, motion: q.motion || null, decision: q.decision || null });
const toResult = (layout: string, questions: Texts[], newFacts: string[]): Result => ({
  layout: layout ? { name: t.layoutName, body: layout, use: true } : null,
  questions: questions.filter((q) => !blank(q)).map((q, key) => ({ ...q, key, context: '', use: true })),
  newFacts,
});

// The limits of a composition's request; the first broken one in words.
function tooLong({ layout, questions }: Draft) {
  if (length(layout) > 10_000) return t.long.layout;
  if (questions.some((q) => length(q.name) > 500)) return t.long.name;
  if (questions.some((q) => parts.some((p) => length(q[p]) > 5000))) return t.long.text;
}

const sampleData = (q: Sample) => read({ ...fromStart({}), name: q.name, context: q.context, report: q.report, motion: q.motion, decision: q.decision });
const layoutData = (l: Layout) => ({ name: l.name.trim(), body: l.body, is_default: false, remove_example_file: false });
const layoutErrors = (l: Layout) => ({
  name: !l.name.trim() || length(l.name.trim()) > 100 ? uk.protocolLayouts.fieldErrors.name : undefined,
  body: !l.body.trim() || length(l.body) > 10_000 ? uk.protocolLayouts.fieldErrors.body : undefined,
});

const noAccess = (error: unknown) => !!error && ((error as ProblemError).status === 401 || isNoAccessProblem(error));

// Our words for any refusal; the server's text is never shown, but for the reason an association is disabled.
function words(error: unknown) {
  const { status, info } = (error ?? {}) as ProblemError;
  if (info?.code === 'identity.association_disabled') return uk.association.disabled(info.detail ?? '');
  if (info?.code === 'governance.example_invalid') {
    const { errors } = info as { errors?: { detail: string }[] };
    return t.invalid[errors?.[0]?.detail ?? ''] ?? t.failed;
  }
  if (status === 413) return t.invalid.too_large!;
  return t.refusal[info?.code ?? ''] ?? boardOnlyText(error as ProblemError) ?? (status === 422 ? t.rejected : t.failed);
}

export function FromExample({ associationId, onClose }: { associationId: string; onClose: (saved: boolean) => void }) {
  const id = useId();
  const queryClient = useQueryClient();
  const refreshLayouts = useRefreshLayouts(associationId);
  const createSample = useCreateDecisionTemplate();
  const createLayout = useCreateProtocolLayout();

  const [step, setStep] = useState<'choose' | 'texts' | 'scan' | 'answer'>('choose');
  // The chosen file, kept as the original; none for a pasted text.
  const [file, setFile] = useState<File>();
  const [pasted, setPasted] = useState('');
  const [whole, setWhole] = useState<string | null>(null);
  const [draft, setDraft] = useState<Draft>({ layout: '', questions: [] });
  const [facts, setFacts] = useState<Fact[]>([]);
  const [result, setResult] = useState<Result>({ questions: [], layout: null, newFacts: [] });
  const [busy, setBusy] = useState<'reading' | 'composing' | 'saving'>();
  // A word of our own, or what the server answered.
  const [refusal, setRefusal] = useState<string | { error: unknown }>();
  const [refusedOff, setModelOff] = useState(false);
  const list = useListDecisionTemplates(associationId, { query: { retry: false } });
  // Known beforehand from the list; a 503 says it too, should the list be behind.
  const modelOff = refusedOff || list.data?.data.composing_available === false;
  const [keepOriginal, setKeepOriginal] = useState(true);
  const [kept, setKept] = useState<'done' | { error: unknown }>();
  const [name, setName] = useState('');
  const [noSelection, setNoSelection] = useState(false);
  const [tried, setTried] = useState(false);

  const saved = !!result.layout?.saved || result.questions.some((q) => q.saved);
  const chosen = [...result.questions, ...(result.layout ? [result.layout] : [])].filter((x) => x.use);
  const done = step === 'answer' && saved && chosen.every((x) => x.saved);
  const blocker = useLeaveBlocker(() => (step === 'texts' || step === 'answer' ? !done : step === 'choose' && !!pasted.trim()));

  const textOf = (key: string) => {
    if (key === 'layout') return draft.layout;
    const [n, field] = key.split('.') as [string, keyof Texts];
    return draft.questions.find((q) => q.key === Number(n))![field];
  };
  const setText = (key: string, text: string) =>
    setDraft((d) => {
      if (key === 'layout') return { ...d, layout: text };
      const [n, field] = key.split('.') as [string, keyof Texts];
      return { ...d, questions: d.questions.map((q) => (q.key === Number(n) ? { ...q, [field]: text } : q)) };
    });
  const caret = useCaret<string>('layout', textOf, setText);

  const failed = (error: unknown) => {
    if ((error as ProblemError | null)?.info?.code === 'governance.reading_unavailable') setModelOff(true);
    setRefusal({ error });
  };

  const readText = async (data: { file: File } | { text: string }) => {
    const { data: reading } = await readExample(associationId, data);
    setFacts(groupFacts(reading.facts));
    setWhole(reading.recognised ? null : reading.whole_text);
    const questions = reading.questions.map(fromApi);
    setDraft({ layout: reading.layout ?? '', questions: questions.length > 0 ? questions : [empty(0)] });
    setStep('texts');
  };

  const open = async () => {
    setRefusal(undefined);
    if (!file) return setRefusal(t.chooseFile);
    const lower = file.name.toLowerCase();
    const docx = lower.endsWith('.docx');
    if (lower.endsWith('.doc')) return setRefusal(t.invalid.old_doc!);
    const refused = docx ? (file.size === 0 ? 'empty' : length(file.name) > 255 ? 'name' : file.size > maxDocx ? 'invalid' : undefined) : checkFile(file);
    if (refused === 'empty') return setRefusal(uk.documents.fileEmpty);
    if (refused === 'name') return setRefusal(uk.documents.fileNameInvalid);
    if (refused) return setRefusal(docx ? t.invalid.too_large! : t.kind);
    if (!docx && file.type !== 'application/pdf') return setStep('scan');
    setBusy('reading');
    try {
      if (docx) await readText({ file });
      else {
        const pdf = await pdfText(file);
        if ('text' in pdf) await readText({ text: pdf.text });
        else if (pdf.refusal === 'scan') setStep('scan');
        else setRefusal(pdf.refusal === 'too_many_pages' ? t.tooManyPages(maxPages) : t.invalid[pdf.refusal]!);
      }
    } catch (error) {
      failed(error);
    } finally {
      setBusy(undefined);
    }
  };

  const openPasted = async () => {
    setRefusal(undefined);
    if (!pasted.trim()) return setRefusal(t.invalid.no_text!);
    if (length(pasted) > maxText) return setRefusal(t.invalid.text_too_long!);
    setFile(undefined);
    setBusy('reading');
    try {
      await readText({ text: pasted });
    } catch (error) {
      failed(error);
    } finally {
      setBusy(undefined);
    }
  };

  const compose = async (ask: () => Promise<{ data: SampleComposition }>) => {
    setRefusal(undefined);
    setBusy('composing');
    try {
      const { data } = await ask();
      setResult(toResult(data.layout ?? '', data.questions.map(fromApi), data.new_facts));
      setTried(false);
      setStep('answer');
    } catch (error) {
      failed(error);
    } finally {
      setBusy(undefined);
    }
  };

  const composeText = () => {
    const long = tooLong(draft);
    const questions = draft.questions.filter((q) => !blank(q));
    if (long) return setRefusal(long);
    if (!draft.layout && questions.length === 0) return setRefusal(t.nothing);
    void compose(() => composeSamples(associationId, { layout: draft.layout || null, questions: questions.map(toApi) }));
  };

  const withoutModel = () => {
    setRefusal(undefined);
    if (!draft.layout && draft.questions.every(blank)) return setRefusal(t.nothing);
    setResult(toResult(draft.layout, draft.questions, []));
    setTried(false);
    setStep('answer');
  };

  const toggle = (fact: Fact) => {
    const swap = (text: string) => swapFact(text, fact);
    setDraft((d) => ({
      layout: swap(d.layout),
      questions: d.questions.map((q) => ({ ...q, name: swap(q.name), report: swap(q.report), motion: swap(q.motion), decision: swap(q.decision) })),
    }));
    setWhole((w) => (w === null ? null : swap(w)));
    setFacts((all) => all.map((f) => (f.variable === fact.variable ? { ...f, back: !f.back } : f)));
  };

  const replace = () => {
    const variable = `{${name}}`;
    let replaced = '';
    caret.put((text, from, to) => {
      replaced = text.slice(from, to);
      return replaced ? { text: text.slice(0, from) + variable + text.slice(to), cursor: from + variable.length } : { text, cursor: to };
    });
    setNoSelection(!replaced);
    if (!replaced) return;
    setFacts((all) =>
      all.some((f) => f.variable === variable)
        ? all.map((f) => (f.variable === variable ? { ...f, back: false } : f))
        : [...all, { variable, texts: [replaced], back: false }],
    );
  };

  const keep = async (samples: string[], layout: string | undefined) => {
    setKept(undefined);
    try {
      await keepExampleFile(associationId, { file: file!, ...(samples.length > 0 && { template_ids: samples }), ...(layout && { layout_id: layout }) });
      setKept('done');
    } catch (error) {
      setKept({ error });
    }
    await refresh();
  };
  const refresh = () => Promise.all([queryClient.invalidateQueries({ queryKey: getListDecisionTemplatesQueryKey(associationId) }), refreshLayouts()]);

  // With `confirmed`, only those refused for their typed facts and not changed since; else every ticked one not saved.
  const save = async (confirmed: boolean) => {
    setTried(true);
    setRefusal(undefined);
    const questions = [...result.questions];
    let layout = result.layout;
    const pending = <T extends Save>(x: T, data: unknown) => x.use && !x.saved && (!confirmed || (!!typedFacts(x.error) && x.sent === JSON.stringify(data)));
    const invalid =
      questions.some((q) => q.use && !q.saved && Object.keys(sampleData(q).errors).length > 0) ||
      (!!layout?.use && !layout.saved && Object.values(layoutErrors(layout)).some(Boolean));
    if (invalid) return;
    setBusy('saving');
    let added = false;
    let stopped = false;
    const one = async <T extends Save>(x: T, data: unknown, create: () => Promise<{ data: { id: string } }>): Promise<T> => {
      if (stopped || !pending(x, data)) return x;
      try {
        const answer = await create();
        added = true;
        return { ...x, saved: answer.data.id, error: undefined };
      } catch (error) {
        if (noAccess(error)) {
          stopped = true;
          setRefusal({ error });
        }
        return { ...x, error, sent: JSON.stringify(data) };
      }
    };
    for (const [i, q] of questions.entries()) {
      const { data } = sampleData(q);
      questions[i] = await one(q, data, () => createSample.mutateAsync({ associationId, data: { ...data, facts_confirmed: confirmed } }));
      setResult((r) => ({ ...r, questions: [...questions] }));
    }
    if (layout) {
      const data = layoutData(layout);
      layout = await one(layout, data, () => createLayout.mutateAsync({ associationId, data: { ...data, facts_confirmed: confirmed } }));
      setResult((r) => ({ ...r, layout }));
    }
    await refresh();
    if (added && !stopped && file && keepOriginal) await keep(questions.flatMap((q) => (q.saved ? [q.saved] : [])), layout?.saved);
    setBusy(undefined);
  };

  const fatal = refusal && typeof refusal === 'object' && noAccess(refusal.error) ? refusal.error : undefined;
  if (fatal) return <RequestFallback error={fatal} onRetry={() => setRefusal(undefined)} />;

  const alert = refusal && <InlineAlert title={typeof refusal === 'string' ? refusal : words(refusal.error)} />;
  const close = (
    <Button type="button" variant="outline" disabled={!!busy} onClick={() => onClose(saved)}>
      {done ? t.done : t.close}
    </Button>
  );
  const status = (
    <p role="status" className="text-[13px] text-muted-foreground empty:sr-only">
      {busy ? t.busy[busy] : null}
    </p>
  );
  const modelReason = modelOff && (
    <p id={`${id}-model-off`} className="text-[13px] text-muted-foreground">
      {t.modelOff}
    </p>
  );
  const modelButton = (label: string, press: () => void) => (
    <Button
      type="button"
      // aria-disabled, not disabled: it still takes the focus, and its reason is read.
      aria-disabled={modelOff || undefined}
      aria-describedby={modelOff ? `${id}-model-off` : undefined}
      className={modelOff ? 'cursor-not-allowed opacity-50' : undefined}
      disabled={!!busy}
      onClick={() => !modelOff && press()}
    >
      {label}
    </Button>
  );

  return (
    <div role="group" aria-labelledby={`${id}-title`} className="grid min-w-0 gap-4">
      <h3 id={`${id}-title`} className="flex items-center gap-1 font-semibold">
        {t.title}
        <InfoHint>{t.titleHint}</InfoHint>
      </h3>

      {step === 'choose' && (
        <>
          <fieldset disabled={!!busy} className="grid min-w-0 gap-4">
            <div className="grid justify-items-start gap-2 rounded-lg border bg-card p-4">
              <div className="flex items-center gap-1">
                <Label htmlFor={`${id}-file`}>{t.file}</Label>
                <InfoHint>{t.fileHint}</InfoHint>
              </div>
              <FileField
                id={`${id}-file`}
                accept=".docx,.doc,.pdf,.jpg,.jpeg,.png,application/pdf,image/jpeg,image/png"
                onChange={(e) => {
                  setFile(e.target.files?.[0]);
                  setRefusal(undefined);
                }}
              />
              <Button type="button" onClick={() => void open()}>
                {t.read}
              </Button>
            </div>
            <div className="grid justify-items-start gap-2 rounded-lg border bg-card p-4">
              <Label htmlFor={`${id}-pasted`}>{t.paste}</Label>
              <Textarea id={`${id}-pasted`} rows={6} value={pasted} onChange={(e) => setPasted(e.target.value)} />
              <Button type="button" variant="outline" onClick={() => void openPasted()}>
                {t.readPasted}
              </Button>
            </div>
          </fieldset>
          {status}
          {alert}
          <div>{close}</div>
        </>
      )}

      {step === 'scan' && file && (
        <>
          <p className="text-sm font-semibold break-all">{file.name}</p>
          <InlineAlert title={t.scanTitle}>{t.scanText}</InlineAlert>
          {status}
          {alert}
          {modelReason}
          <div className="flex flex-wrap gap-2">
            {modelButton(t.sendScan, () => void compose(() => composeSamplesFromScan(associationId, { file, whole_file_confirmed: true })))}
            <Button
              type="button"
              variant="outline"
              disabled={!!busy}
              onClick={() => {
                setRefusal(undefined);
                setFile(undefined);
                setStep('choose');
              }}
            >
              {t.otherFile}
            </Button>
            {close}
          </div>
        </>
      )}

      {step === 'texts' && (
        <>
          <InlineAlert tone="neutral" title={t.notSent}>
            {t.readFirst}
          </InlineAlert>
          <fieldset disabled={!!busy} className="grid min-w-0 gap-4">
            {whole !== null && (
              <div className="grid gap-1.5">
                <p className="text-sm font-semibold">{t.unrecognised}</p>
                <Label htmlFor={`${id}-whole`}>{t.whole}</Label>
                <Textarea id={`${id}-whole`} rows={12} readOnly value={whole} />
              </div>
            )}
            {facts.length > 0 && (
              <div className="grid min-w-0 gap-1.5">
                <div className="flex items-center gap-1">
                  <p id={`${id}-facts`} className="text-sm font-semibold">
                    {t.facts}
                  </p>
                  <InfoHint>{t.factsHint}</InfoHint>
                </div>
                <ul aria-labelledby={`${id}-facts`} tabIndex={0} className="max-h-72 divide-y overflow-y-auto rounded-lg border bg-card">
                  {facts.map((f) => (
                    <li key={f.variable} className="flex flex-wrap items-center justify-between gap-2 px-3 py-2 text-sm">
                      <p className="min-w-0 break-all">
                        <span className="font-semibold">{f.variable}</span> ← {f.texts.join(' · ')}
                        {f.back && <span className="block text-[13px] text-muted-foreground">{t.isBack}</span>}
                      </p>
                      <Button type="button" variant="outline" aria-label={f.back ? t.takeLabel(f.variable) : t.backLabel(f.variable)} onClick={() => toggle(f)}>
                        {f.back ? t.take : t.back}
                      </Button>
                    </li>
                  ))}
                </ul>
              </div>
            )}
            <div className="flex flex-wrap items-center gap-2">
              <Label htmlFor={`${id}-variable`}>{t.variable}</Label>
              <Input id={`${id}-variable`} list={`${id}-variables`} className="w-48" value={name} onChange={(e) => setName(e.target.value)} />
              <datalist id={`${id}-variables`}>
                {[...new Set([...facts.map((f) => f.variable.slice(1, -1)), ...t.variableNames])].map((v) => (
                  <option key={v} value={v} />
                ))}
              </datalist>
              <Button type="button" variant="outline" disabled={!variableName.test(name)} onClick={replace}>
                {t.replace}
              </Button>
              <InfoHint>{t.replaceHint}</InfoHint>
              <p role="status" className="w-full text-[13px] text-destructive empty:sr-only">
                {noSelection ? t.noSelection : null}
              </p>
            </div>
            {draft.questions.map((q, i) => (
              <fieldset key={q.key} className="grid min-w-0 gap-3 rounded-lg border bg-card p-4">
                <legend className="px-1 text-sm font-semibold">{t.question(i + 1)}</legend>
                <div className="grid gap-1.5">
                  <Label htmlFor={`${id}-${q.key}-name`}>{t.questionName}</Label>
                  <Input id={`${id}-${q.key}-name`} {...caret.bind(`${q.key}.name`)} value={q.name} onChange={(e) => setText(`${q.key}.name`, e.target.value)} />
                </div>
                {parts.map((part) => (
                  <div key={part} className="grid gap-1.5">
                    <Label htmlFor={`${id}-${q.key}-${part}`}>{partName[part]}</Label>
                    <Textarea
                      id={`${id}-${q.key}-${part}`}
                      {...caret.bind(`${q.key}.${part}`)}
                      rows={3}
                      value={q[part]}
                      onChange={(e) => setText(`${q.key}.${part}`, e.target.value)}
                    />
                  </div>
                ))}
              </fieldset>
            ))}
            <Button
              type="button"
              variant="outline"
              className="justify-self-start"
              disabled={draft.questions.length >= 20}
              onClick={() => setDraft((d) => ({ ...d, questions: [...d.questions, empty(d.questions.length)] }))}
            >
              {t.addQuestion}
            </Button>
            <div className="grid gap-1.5">
              <Label htmlFor={`${id}-layout`}>{t.layout}</Label>
              <Textarea id={`${id}-layout`} {...caret.bind('layout')} rows={draft.layout ? 12 : 3} value={draft.layout} onChange={(e) => setText('layout', e.target.value)} />
            </div>
          </fieldset>
          {status}
          {alert}
          {modelReason}
          <div className="flex flex-wrap gap-2">
            {modelButton(t.compose, composeText)}
            <Button type="button" variant="outline" disabled={!!busy} onClick={withoutModel}>
              {t.withoutModel}
            </Button>
            {close}
          </div>
        </>
      )}

      {step === 'answer' && (
        <Answer
          associationId={associationId}
          result={result}
          setResult={setResult}
          tried={tried}
          busy={!!busy}
          onSave={(confirmed) => void save(confirmed)}
          footer={
            <>
              {file && (
                <div className="flex items-center gap-1">
                  <label className="flex items-center gap-2 text-sm">
                    <input type="checkbox" className="size-4 accent-primary" checked={keepOriginal} disabled={!!busy || kept === 'done'} onChange={(e) => setKeepOriginal(e.target.checked)} />
                    {t.keep}
                  </label>
                  <InfoHint>{t.keepHint}</InfoHint>
                </div>
              )}
              {file && keepOriginal && <p className="text-[13px] text-muted-foreground">{t.keepWhere}</p>}
              {status}
              {alert}
              <p role="status" className="text-sm font-semibold empty:sr-only">
                {done ? (kept === 'done' ? t.savedWithOriginal : t.saved) : null}
              </p>
              {kept && typeof kept === 'object' && (
                <div className="grid justify-items-start gap-2">
                  {(kept.error as ProblemError).info?.code === 'governance.drive_not_connected' ? (
                    <AssociationProblemNotice error={kept.error as ProblemError} associationId={associationId} />
                  ) : (
                    <InlineAlert title={words(kept.error)} />
                  )}
                  <p className="text-sm">{t.notKept}</p>
                  <Button
                    type="button"
                    variant="outline"
                    disabled={!!busy}
                    onClick={() => {
                      setBusy('saving');
                      void keep(
                        result.questions.flatMap((q) => (q.saved ? [q.saved] : [])),
                        result.layout?.saved,
                      ).then(() => setBusy(undefined));
                    }}
                  >
                    {t.keepAgain}
                  </Button>
                </div>
              )}
            </>
          }
          buttons={
            <>
              {!saved && (
                <Button
                  type="button"
                  variant="outline"
                  disabled={!!busy}
                  onClick={() => {
                    setRefusal(undefined);
                    setStep(draft.questions.length === 0 ? 'scan' : 'texts');
                  }}
                >
                  {draft.questions.length === 0 ? t.toFile : t.toText}
                </Button>
              )}
              {close}
            </>
          }
          done={done}
        />
      )}
      <LeaveDialog blocker={blocker} />
    </div>
  );
}

function Answer({
  associationId,
  result,
  setResult,
  tried,
  busy,
  done,
  onSave,
  footer,
  buttons,
}: {
  associationId: string;
  result: Result;
  setResult: React.Dispatch<React.SetStateAction<Result>>;
  tried: boolean;
  busy: boolean;
  done: boolean;
  onSave: (confirmed: boolean) => void;
  footer: React.ReactNode;
  buttons: React.ReactNode;
}) {
  const id = useId();
  const wide = useWide();
  const [tab, setTab] = useState('text');
  // The index of a sample, or the layout.
  const [shown, setShown] = useState(result.questions.length > 0 ? '0' : 'layout');
  const { questions, layout, newFacts } = result;
  const sample = shown === 'layout' ? undefined : questions[Number(shown)];
  const preview = useSamplePreview(
    associationId,
    {
      layout_body: sample ? null : (layout?.body ?? null),
      layout_id: null,
      report: sample?.report.trim() || null,
      motion: sample?.motion.trim() || null,
      decision: sample?.decision.trim() || null,
    },
    wide || tab === 'preview',
    (r) => length(r.layout_body ?? '') <= 10_000 && parts.every((p) => length(r[p] ?? '') <= 5000),
  );

  const edit = (key: number, change: Partial<Sample>) => setResult((r) => ({ ...r, questions: r.questions.map((q) => (q.key === key ? { ...q, ...change } : q)) }));
  const editLayout = (change: Partial<Layout>) => setResult((r) => ({ ...r, layout: { ...r.layout!, ...change } }));

  // The facts that were not sent, where they stand (AC-125, AC-133).
  const check = (text: string) => {
    const found = newFacts.filter((f) => text.includes(f));
    return found.length > 0 ? <p className="text-[13px] font-medium break-words text-destructive">{t.check(found.join(' · '))}</p> : null;
  };
  const refusalOf = (x: Save) => {
    if (!x.error || typedFacts(x.error)) return undefined;
    const reasons = reasonsOf(x.error);
    if (reasons.length > 0) return `${uk.protocolLayouts.reasons} ${reasons.join('; ')}`;
    const { info } = x.error as { info?: { code?: string; errors?: { pointer: string }[] } };
    const fields = (info?.errors ?? []).flatMap((e) => (uk.decisionTemplates.fieldErrors as Record<string, string>)[e.pointer.slice(1)] ?? []);
    return fields.length > 0 ? fields.join(' ') : words(x.error);
  };

  // Every refusal for typed facts at once; one changed since is asked anew by «Зберегти».
  const facts: { pointer: string; detail: string }[] = [];
  const fields: Record<string, string> = {};
  const list = (x: Save, data: unknown, title: string, labels: Record<string, string>) => {
    if (x.saved || !x.use || x.sent !== JSON.stringify(data)) return;
    for (const f of typedFacts(x.error) ?? []) {
      facts.push({ pointer: title + f.pointer, detail: f.detail });
      fields[title + f.pointer] = labels[f.pointer] ? `${title}, ${labels[f.pointer]}` : title;
    }
  };
  questions.forEach((q, i) =>
    list(q, sampleData(q).data, t.question(i + 1), {
      '/name': t.questionName,
      '/context': uk.decisionTemplates.context,
      '/report': partName.report,
      '/motion': partName.motion,
      '/decision': partName.decision,
    }),
  );
  if (layout) list(layout, layoutData(layout), t.layout, {});

  const field = (key: string, label: string, error: string | undefined, control: (p: { id: string; 'aria-invalid': true | undefined; 'aria-describedby': string | undefined }) => React.ReactNode) => (
    <div className="grid gap-1.5">
      <Label htmlFor={`${id}-${key}`}>{label}</Label>
      {control({ id: `${id}-${key}`, 'aria-invalid': error ? true : undefined, 'aria-describedby': error ? `${id}-${key}-error` : undefined })}
      {error && (
        <p id={`${id}-${key}-error`} className="text-[13px] text-destructive">
          {error}
        </p>
      )}
    </div>
  );
  const outcome = (x: Save) => (
    <>
      {x.saved && <p className="text-sm font-semibold">{t.isSaved}</p>}
      {!x.saved && refusalOf(x) && <InlineAlert title={refusalOf(x)!} />}
    </>
  );
  const tick = (checked: boolean, saved: boolean, label: string, change: (use: boolean) => void) => (
    <label className="flex items-center gap-2 text-sm">
      <input type="checkbox" className="size-4 accent-primary" checked={checked} disabled={saved} onChange={(e) => change(e.target.checked)} />
      {label}
    </label>
  );

  if (questions.length === 0 && !layout) {
    return (
      <>
        <InlineAlert tone="neutral" title={t.answerEmpty} />
        <div className="flex flex-wrap gap-2">{buttons}</div>
      </>
    );
  }

  return (
    <Tabs value={tab} onValueChange={setTab}>
      <TabsList aria-label={uk.protocolLayouts.tabs} className="mb-4 lg:hidden">
        <TabsTrigger value="text">{uk.protocolLayouts.text}</TabsTrigger>
        <TabsTrigger value="preview">{uk.protocolLayouts.preview}</TabsTrigger>
      </TabsList>
      <div className="grid items-start gap-6 lg:grid-cols-2">
        <TabsContent value="text" forceMount className="grid min-w-0 gap-4 max-lg:data-[state=inactive]:hidden">
          {newFacts.length > 0 && <InlineAlert title={t.newFacts}>{newFacts.join(' · ')}</InlineAlert>}
          <fieldset disabled={busy} className="grid min-w-0 gap-4">
            {questions.map((q, i) => {
              const errors = tried && q.use && !q.saved ? sampleData(q).errors : {};
              return (
                <fieldset key={q.key} className="grid min-w-0 gap-3 rounded-lg border bg-card p-4">
                  <legend className="px-1 text-sm font-semibold">{t.question(i + 1)}</legend>
                  {tick(q.use, !!q.saved, t.saveQuestion, (use) => edit(q.key, { use }))}
                  {field(`${q.key}-name`, t.questionName, errors.name, (p) => (
                    <Input {...p} readOnly={!!q.saved} value={q.name} onChange={(e) => edit(q.key, { name: e.target.value })} />
                  ))}
                  {check(q.name)}
                  {parts.map((part) => (
                    <div key={part} className="grid gap-1.5">
                      {field(`${q.key}-${part}`, partName[part], errors[part], (p) => (
                        <Textarea {...p} rows={3} readOnly={!!q.saved} value={q[part]} onChange={(e) => edit(q.key, { [part]: e.target.value })} />
                      ))}
                      {check(q[part])}
                    </div>
                  ))}
                  {/* A sample needs a note or a text of «Вирішили» (AC-90). */}
                  {(!q.decision.trim() || q.context) &&
                    field(`${q.key}-context`, uk.decisionTemplates.context, errors.context, (p) => (
                      <Textarea {...p} rows={2} readOnly={!!q.saved} value={q.context} onChange={(e) => edit(q.key, { context: e.target.value })} />
                    ))}
                  {outcome(q)}
                </fieldset>
              );
            })}
            {layout && (
              <fieldset className="grid min-w-0 gap-3 rounded-lg border bg-card p-4">
                <legend className="px-1 text-sm font-semibold">{t.layout}</legend>
                {tick(layout.use, !!layout.saved, t.saveLayout, (use) => editLayout({ use }))}
                {field('layout-name', t.layoutNameLabel, tried && layout.use && !layout.saved ? layoutErrors(layout).name : undefined, (p) => (
                  <Input {...p} readOnly={!!layout.saved} value={layout.name} onChange={(e) => editLayout({ name: e.target.value })} />
                ))}
                {field('layout-body', uk.protocolLayouts.body, tried && layout.use && !layout.saved ? layoutErrors(layout).body : undefined, (p) => (
                  <Textarea {...p} rows={16} readOnly={!!layout.saved} value={layout.body} onChange={(e) => editLayout({ body: e.target.value })} />
                ))}
                {check(layout.body)}
                {outcome(layout)}
              </fieldset>
            )}
          </fieldset>
          {facts.length > 0 && <FactsConfirm facts={facts} fields={fields} pending={busy} onConfirm={() => onSave(true)} />}
          {footer}
          <div className="flex flex-wrap gap-2">
            {!done && (
              <Button type="button" disabled={busy || ![...questions, ...(layout ? [layout] : [])].some((x) => x.use && !x.saved)} onClick={() => onSave(false)}>
                {t.save}
              </Button>
            )}
            {buttons}
          </div>
        </TabsContent>
        <TabsContent value="preview" forceMount className="min-w-0 space-y-2 max-lg:data-[state=inactive]:hidden lg:sticky lg:top-4">
          <Label htmlFor={`${id}-shown`}>{t.show}</Label>
          <select id={`${id}-shown`} className={selectClass} value={shown} onChange={(e) => setShown(e.target.value)}>
            {questions.map((q, i) => (
              <option key={q.key} value={String(i)}>
                {t.question(i + 1)}
              </option>
            ))}
            {layout && <option value="layout">{t.layout}</option>}
          </select>
          <MarksLegend marks={['unsure', 'fact']} />
          {preview.reasons.length > 0 && (
            <p role="status" className="text-[13px] break-words text-destructive">
              {uk.protocolLayouts.reasons} {preview.reasons.join('; ')}
            </p>
          )}
          {preview.shown && <PdfPages query={preview.query} label={uk.decisionTemplates.pages} className="lg:max-h-[calc(100svh-12rem)]" />}
        </TabsContent>
      </div>
    </Tabs>
  );
}
