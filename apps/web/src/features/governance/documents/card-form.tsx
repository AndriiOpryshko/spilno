import { useIsMutating, useQueryClient } from '@tanstack/react-query';
import { useId, useState } from 'react';

import { getUploadDocumentMutationKey, useConfirmDocumentAmount, getSplitDocumentMutationKey, type SplitDocumentMutationVariables, useListBoardMembers, useSaveDocumentCard, type UploadDocumentMutationVariables } from '@/api/gen/endpoints/governance/governance';
import { DocumentKind, type LibraryDocumentDetail } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { DateField } from '@/components/ui/date-field';
import { InfoHint } from '@/components/ui/info-hint';
import { Input } from '@/components/ui/input';
import { selectClass } from '@/components/ui/select-class';
import { Textarea } from '@/components/ui/textarea';
import { RequestFallback } from '@/features/identity/shell/request-fallback';
import { useRights } from '@/features/identity/shell/use-rights';
import { uk } from '@/i18n/uk';

import { InlineAlert } from '../inline-alert';
import { LeaveDialog, useLeaveBlocker } from '../leave-guard';
import type { ProblemError } from '../upload-refusal';
import { amounts, cardRefusal, codeError, type ControlProps, Field, fromCard, modelFields, readNothing, Sums, toInput, unreadFields, type Values } from './amounts';
import { DocumentUpload } from './document-upload';
import { changes, type Draft, useReading } from './reading';
import { storeDocument } from './shared';
import { SplitOffer } from './split';

const t = uk.documents;
// No maxLength here: it would cut pasted text silently; the server refuses and names the field (AC-48).
const texts = ['number', 'counterparty', 'counterparty_code', 'subject', 'due_text'] as const;

// A card inside the window after a split (AC-82): the window holds what is typed and saves and confirms all at once.
export type CardBatch = {
  draft?: Draft;
  setDraft: React.Dispatch<React.SetStateAction<Draft | undefined>>;
  unread: string[];
  error: unknown;
  busy: boolean;
  // Forgets the refusal and the unreadable fields of this card.
  reset: () => void;
};

// The card of one version (AC-47–AC-51): saved by hand, the amounts confirmed together.
export function CardForm({
  associationId,
  detail,
  protocol,
  batch,
  refetch,
  onUploaded,
}: {
  associationId: string;
  detail: LibraryDocumentDetail;
  protocol?: string;
  batch?: CardBatch;
  refetch: () => Promise<{ isError: boolean }>;
  // Without it there is no upload of a new version.
  onUploaded?: (document: LibraryDocumentDetail) => void;
}) {
  const id = useId();
  const queryClient = useQueryClient();
  const { canEdit } = useRights(associationId);
  // What the person types, and the card they started from. Until the first keystroke the form follows the server;
  // from then on a refetch changes neither, so typed values stay and the old revision is sent (AC-51).
  const own = useState<Draft>();
  const [draft, setDraft] = batch ? [batch.draft, batch.setDraft] : own;
  // In the window a model is asked only for a card that opened without its values.
  const [unreadAtOpening] = useState(() => !detail.reading || (detail.card.revision === 0 && readNothing(detail.reading)));
  const [unread, setUnread] = useState<string[]>([]);
  const base = draft?.base ?? detail.card;
  const saved = fromCard(base);
  const values = draft?.values ?? saved;
  const dirty = (Object.keys(saved) as (keyof Values)[]).some((name) => values[name] !== saved[name]);

  const blocker = useLeaveBlocker(() => !batch && dirty && (!draft?.auto || changes(draft.auto, values)));

  const onSuccess = (response: { data: LibraryDocumentDetail }) => {
    storeDocument(queryClient, associationId, response);
    setDraft(undefined);
  };
  const save = useSaveDocumentCard({ mutation: { onSuccess } });
  const confirm = useConfirmDocumentAmount({ mutation: { onSuccess } });
  // A new version of this card: its page opens when the upload ends, so nothing typed meanwhile would survive.
  const uploading = useIsMutating({
    mutationKey: getUploadDocumentMutationKey(),
    predicate: (m) => (m.state.variables as UploadDocumentMutationVariables | undefined)?.data.previous_version_id === detail.id,
  });
  const writing = save.isPending || confirm.isPending || uploading > 0;
  const splitting =
    useIsMutating({
      mutationKey: getSplitDocumentMutationKey(),
      predicate: (m) => (m.state.variables as SplitDocumentMutationVariables | undefined)?.documentId === detail.id,
    }) > 0;
  const replaced = detail.superseded;
  // The roster names who confirmed. shortcut: the first 100 entries; an unnamed one shows the date only.
  const anyConfirmed = amounts.some((name) => base[name].confirmed_at);
  const roster = useListBoardMembers(associationId, { limit: 100 }, { query: { retry: false, enabled: anyConfirmed } });

  const failed = (batch ? batch.error : (save.error ?? confirm.error)) as ProblemError | null;
  const reset = () => {
    batch?.reset();
    save.reset();
    confirm.reset();
  };
  const read = useReading({
    associationId,
    detail,
    form: { ...draft, base, values },
    busy: writing || splitting || !!batch?.busy,
    noOffer: !!batch,
    refetch,
    onStart: reset,
    onApply: (next) => {
      reset();
      setUnread([]);
      setDraft(next);
    },
    onLoadCurrent: () => void loadCurrent(),
  });
  const busy = writing || splitting || read.reading || !!batch?.busy;
  // A reader gets the same fields, all off; per control, not by a fieldset, so the hints still open.
  const off = !canEdit || replaced || busy;
  const fromModel = modelFields(values, [draft?.reading, detail.card_reading]);
  const { gone, code, named, refusal } = cardRefusal(failed);
  const errorOf = (field: string) => {
    if (field === 'counterparty_code') {
      // The server's refusal too is worded by what stands in the field.
      return (batch?.unread ?? unread).includes(field) || named.includes(field) ? (codeError(values.counterparty_code) ?? t.fieldErrors[field]) : undefined;
    }
    if ((batch?.unread ?? unread).includes(field)) return field === 'document_date' ? t.fieldErrors[field] : t.badAmount;
    return named.includes(field) ? t.fieldErrors[field] : undefined;
  };

  const loadCurrent = async () => {
    if ((await refetch()).isError) return;
    setDraft(undefined);
    setUnread([]);
    reset();
    read.reset();
  };

  const set = (name: keyof Values) => (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement>) => {
    const { value } = e.target;
    setDraft((d) => ({ ...d, base: d?.base ?? detail.card, values: { ...(d?.values ?? fromCard(detail.card)), [name]: value } }));
  };

  const submit = (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    reset();
    read.reset();
    const bad = unreadFields(values, e.currentTarget);
    setUnread(bad);
    if (bad.length === 0) save.mutate({ associationId, documentId: detail.id, data: toInput(base, values, draft?.reading?.id) });
  };

  const field = (name: keyof Values, label: string, control: (p: ControlProps) => React.ReactNode) => (
    <Field id={`${id}-${name}`} label={label} error={errorOf(name)} model={fromModel.has(name)}>
      {control}
    </Field>
  );

  return (
    <div className="min-w-0 space-y-4">
      {!batch && canEdit && !replaced && !!detail.reading?.parts.length && (
        <SplitOffer
          key={detail.reading.id}
          associationId={associationId}
          detail={detail}
          reading={detail.reading}
          protocol={protocol}
          typed={dirty}
          busy={busy}
          onStart={reset}
          onLoadCurrent={() => void loadCurrent()}
        />
      )}
      <form noValidate onSubmit={batch ? (e) => e.preventDefault() : submit} className="grid gap-4 rounded-lg border bg-card p-4">
        {canEdit && (!batch || unreadAtOpening) && read.panel}
        <div className="grid gap-4 sm:grid-cols-2">
          {field('kind', t.type, (p) => (
            <select {...p} className={selectClass} disabled={off} value={values.kind} onChange={set('kind')}>
              <option value="">{t.noKind}</option>
              {Object.values(DocumentKind).map((k) => (
                <option key={k} value={k}>
                  {t.kind[k]}
                </option>
              ))}
            </select>
          ))}
          {field('document_date', t.fields.document_date, (p) => (
            <DateField {...p} disabled={off} value={values.document_date} onChange={set('document_date')} />
          ))}
        </div>
        {texts.map((name) => (
          <div key={name}>
            {field(name, t.fields[name], (p) => (
              <Input {...p} inputMode={name === 'counterparty_code' ? 'numeric' : undefined} disabled={off} value={values[name]} onChange={set(name)} />
            ))}
          </div>
        ))}
        <fieldset className="grid gap-3">
          <legend className="float-left mb-2 flex w-full items-center gap-1 text-sm font-semibold">
            {t.sums}
            <InfoHint>{t.sumsHint}</InfoHint>
          </legend>
          {draft?.reading?.amounts_issue && <p className="rounded-md bg-warning-subtle px-3 py-2 text-[13px]">{t.amountsIssue[draft.reading.amounts_issue]}</p>}
          <Sums
            key={`${base.revision}:${draft?.reading?.id}`}
            id={id}
            base={base}
            values={values}
            dirty={dirty}
            replaced={replaced}
            busy={busy}
            readOnly={!canEdit}
            errorOf={errorOf}
            memberName={(memberId) => roster.data?.data.items.find((m) => m.id === memberId)?.full_name}
            fromModel={fromModel}
            onChange={(patch) => setDraft((d) => ({ ...d, base: d?.base ?? detail.card, values: { ...(d?.values ?? fromCard(detail.card)), ...patch } }))}
            onConfirm={
              batch
                ? undefined
                : () => {
                    reset();
                    confirm.mutate({ associationId, documentId: detail.id, data: { card_revision: base.revision, amount: 'all' } });
                  }
            }
          />
        </fieldset>
        {field('description', t.fields.description, (p) => (
          <Textarea {...p} rows={3} disabled={off} value={values.description} onChange={set('description')} />
        ))}
        {gone && <RequestFallback error={failed} onRetry={reset} />}
        {!gone && refusal && (
          <InlineAlert
            title={refusal}
            action={
              (code === 'governance.document_card_conflict' || code === 'governance.document_superseded') && (
                <Button type="button" size="sm" variant="outline" onClick={() => void loadCurrent()}>
                  {t.loadCurrent}
                </Button>
              )
            }
          />
        )}
        {canEdit && !batch && (
          <div className="flex items-center gap-1">
            <Button type="submit" disabled={replaced || busy} aria-describedby={replaced ? `${id}-save-why` : undefined}>
              {save.isPending ? t.saving : t.save}
            </Button>
            {replaced && <InfoHint id={`${id}-save-why`}>{t.replaced}</InfoHint>}
          </div>
        )}
      </form>
      {canEdit && onUploaded && (
        <DocumentUpload
          associationId={associationId}
          previousVersionId={detail.id}
          blocked={replaced ? t.replaced : splitting ? t.readBusy : read.reading ? t.waitReading : dirty ? t.saveBeforeVersion : undefined}
          onUploaded={onUploaded}
          onSuperseded={() => void refetch()}
        />
      )}
      {!batch && <LeaveDialog blocker={blocker} />}
    </div>
  );
}
