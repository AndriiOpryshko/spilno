import { useIsMutating, useQueryClient } from '@tanstack/react-query';
import { useId, useState } from 'react';

import { getUploadDocumentMutationKey, useConfirmDocumentAmount, useListBoardMembers, useSaveDocumentCard, type UploadDocumentMutationVariables } from '@/api/gen/endpoints/governance/governance';
import { DocumentKind, type DocumentAmountConfirmationAmount, type DocumentCard, type LibraryDocumentDetail } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { DateField } from '@/components/ui/date-field';
import { InfoHint } from '@/components/ui/info-hint';
import { Input } from '@/components/ui/input';
import { selectClass } from '@/components/ui/select-class';
import { Textarea } from '@/components/ui/textarea';
import { RequestFallback } from '@/features/identity/shell/request-fallback';
import { uk } from '@/i18n/uk';

import { InlineAlert } from '../inline-alert';
import type { ProblemError } from '../upload-refusal';
import { AmountRow, amounts, cardRefusal, type ControlProps, Field, fromCard, readAmount, sumLine, toInput, type Values } from './amounts';
import { DocumentUpload } from './document-upload';
import { storeDocument } from './shared';

const t = uk.documents;
// No maxLength here: it would cut pasted text silently; the server refuses and names the field (AC-48).
const texts = ['number', 'counterparty', 'subject', 'due_text'] as const;

// The card of one version (AC-47–AC-51): saved by hand, each amount confirmed on its own.
export function CardForm({
  associationId,
  detail,
  refetch,
  onUploaded,
}: {
  associationId: string;
  detail: LibraryDocumentDetail;
  refetch: () => Promise<{ isError: boolean }>;
  onUploaded: (document: LibraryDocumentDetail) => void;
}) {
  const id = useId();
  const queryClient = useQueryClient();
  // What the person types, and the card they started from. Until the first keystroke the form follows the server;
  // from then on a refetch changes neither, so typed values stay and the old revision is sent (AC-51).
  const [draft, setDraft] = useState<{ base: DocumentCard; values: Values }>();
  const [unread, setUnread] = useState<string[]>([]);
  const base = draft?.base ?? detail.card;
  const saved = fromCard(base);
  const values = draft?.values ?? saved;
  const dirty = (Object.keys(saved) as (keyof Values)[]).some((name) => values[name] !== saved[name]);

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
  const busy = save.isPending || confirm.isPending || uploading > 0;
  const replaced = detail.superseded;
  // Why the saved card is still not confirmed (AC-50). Single sums can be confirmed while they do not add up.
  const [net, vat, total] = amounts.map((name) => base[name].amount_kopiyky);
  const unconfirmed =
    !dirty && !replaced && base.amounts_state === 'needs_review'
      ? [
          net != null && vat != null && total != null && net + vat !== total && t.differsBlocks,
          amounts.some((name) => base[name].amount_kopiyky !== null && !base[name].confirmed_at) && t.savedNotConfirmed,
          t.notInProtocol,
        ]
          .filter(Boolean)
          .join(' ')
      : undefined;

  // The roster names who confirmed. shortcut: the first 100 entries; an unnamed one shows the date only.
  const anyConfirmed = amounts.some((name) => base[name].confirmed_at);
  const roster = useListBoardMembers(associationId, { limit: 100 }, { query: { retry: false, enabled: anyConfirmed } });

  const failed = (save.error ?? confirm.error) as ProblemError | null;
  const reset = () => {
    save.reset();
    confirm.reset();
  };
  const { gone, code, named, refusal } = cardRefusal(failed);
  const errorOf = (field: string) => {
    if (unread.includes(field)) return field === 'document_date' ? t.fieldErrors[field] : t.badAmount;
    return named.includes(field) ? t.fieldErrors[field] : undefined;
  };

  const loadCurrent = async () => {
    if ((await refetch()).isError) return;
    setDraft(undefined);
    setUnread([]);
    reset();
  };

  const set = (name: keyof Values) => (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement>) => {
    const { value } = e.target;
    setDraft((d) => ({ base: d?.base ?? detail.card, values: { ...(d?.values ?? fromCard(detail.card)), [name]: value } }));
  };

  const submit = (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    reset();
    const bad: string[] = amounts.filter((name) => readAmount(values[name]) === undefined).map((name) => `${name}_kopiyky`);
    // A partly typed date reads as '' (and fires no change): it must not be saved as «no date».
    if (e.currentTarget.querySelector<HTMLInputElement>('input[type="date"]')?.validity.badInput) bad.push('document_date');
    setUnread(bad);
    if (bad.length === 0) save.mutate({ associationId, documentId: detail.id, data: toInput(base.revision, values) });
  };

  const field = (name: string, label: string, control: (p: ControlProps) => React.ReactNode) => (
    <Field id={`${id}-${name}`} label={label} error={errorOf(name)}>
      {control}
    </Field>
  );

  const amountRow = (name: DocumentAmountConfirmationAmount) => {
    const { confirmed_at, confirmed_by_member_id } = base[name];
    return (
      <AmountRow
        key={name}
        id={id}
        name={name}
        value={values[name]}
        saved={saved[name]}
        confirmedAt={confirmed_at}
        confirmedBy={roster.data?.data.items.find((m) => m.id === confirmed_by_member_id)?.full_name}
        error={errorOf(`${name}_kopiyky`)}
        disabled={replaced || busy}
        busy={busy}
        why={replaced ? t.replaced : !values[name].trim() ? t.emptyAmount : dirty ? t.saveFirst : undefined}
        onChange={set(name)}
        onConfirm={() => {
          reset();
          confirm.mutate({ associationId, documentId: detail.id, data: { card_revision: base.revision, amount: name } });
        }}
      />
    );
  };

  return (
    <div className="min-w-0 space-y-4">
      <form noValidate onSubmit={submit} className="grid gap-4 rounded-lg border bg-card p-4">
        <div className="grid gap-4 sm:grid-cols-2">
          {field('kind', t.type, (p) => (
            <select {...p} className={selectClass} disabled={replaced || busy} value={values.kind} onChange={set('kind')}>
              <option value="">{t.noKind}</option>
              {Object.values(DocumentKind).map((k) => (
                <option key={k} value={k}>
                  {t.kind[k]}
                </option>
              ))}
            </select>
          ))}
          {field('document_date', t.fields.document_date, (p) => (
            <DateField {...p} disabled={replaced || busy} value={values.document_date} onChange={set('document_date')} />
          ))}
        </div>
        {texts.map((name) => (
          <div key={name}>
            {field(name, t.fields[name], (p) => (
              <Input {...p} disabled={replaced || busy} value={values[name]} onChange={set(name)} />
            ))}
          </div>
        ))}
        <fieldset className="grid gap-3">
          <legend className="float-left mb-2 flex w-full items-center gap-1 text-sm font-semibold">
            {t.sums}
            <InfoHint>{t.sumsHint}</InfoHint>
          </legend>
          {amounts.map(amountRow)}
          <div className={unconfirmed ? 'space-y-1 rounded-md bg-warning-subtle px-3 py-2 text-[13px]' : 'text-[13px] text-muted-foreground'}>
            <p role="status">{sumLine(values)}</p>
            {unconfirmed && <p role="note">{unconfirmed}</p>}
          </div>
        </fieldset>
        {field('description', t.fields.description, (p) => (
          <Textarea {...p} rows={3} disabled={replaced || busy} value={values.description} onChange={set('description')} />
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
        <div className="flex items-center gap-1">
          <Button type="submit" disabled={replaced || busy} aria-describedby={replaced ? `${id}-save-why` : undefined}>
            {save.isPending ? t.saving : t.save}
          </Button>
          {replaced && <InfoHint id={`${id}-save-why`}>{t.replaced}</InfoHint>}
        </div>
      </form>
      <DocumentUpload
        associationId={associationId}
        previousVersionId={detail.id}
        blocked={replaced ? t.replaced : dirty ? t.saveBeforeVersion : undefined}
        onUploaded={onUploaded}
        onSuperseded={() => void refetch()}
      />
    </div>
  );
}
