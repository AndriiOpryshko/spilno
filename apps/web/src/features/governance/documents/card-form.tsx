import { useIsMutating, useQueryClient } from '@tanstack/react-query';
import { useId, useState } from 'react';

import { getUploadDocumentMutationKey, useConfirmDocumentAmount, useListBoardMembers, useSaveDocumentCard, type UploadDocumentMutationVariables } from '@/api/gen/endpoints/governance/governance';
import { DocumentKind, type DocumentCard, type LibraryDocumentDetail } from '@/api/gen/model';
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
import { amounts, cardRefusal, type ControlProps, Field, fromCard, readAmount, Sums, toInput, type Values } from './amounts';
import { DocumentUpload } from './document-upload';
import { storeDocument } from './shared';

const t = uk.documents;
// No maxLength here: it would cut pasted text silently; the server refuses and names the field (AC-48).
const texts = ['number', 'counterparty', 'subject', 'due_text'] as const;

// The card of one version (AC-47–AC-51): saved by hand, the amounts confirmed together.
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
  const { canEdit } = useRights(associationId);
  // What the person types, and the card they started from. Until the first keystroke the form follows the server;
  // from then on a refetch changes neither, so typed values stay and the old revision is sent (AC-51).
  const [draft, setDraft] = useState<{ base: DocumentCard; values: Values }>();
  const [unread, setUnread] = useState<string[]>([]);
  const base = draft?.base ?? detail.card;
  const saved = fromCard(base);
  const values = draft?.values ?? saved;
  const dirty = (Object.keys(saved) as (keyof Values)[]).some((name) => values[name] !== saved[name]);

  const blocker = useLeaveBlocker(() => dirty);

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

  return (
    <div className="min-w-0 space-y-4">
      <form noValidate onSubmit={submit} className="grid gap-4 rounded-lg border bg-card p-4">
        {/* A reader gets the same fields, all off. */}
        <fieldset disabled={!canEdit} className="contents">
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
            <Sums
              key={base.revision}
              id={id}
              base={base}
              values={values}
              dirty={dirty}
              replaced={replaced}
              busy={busy}
              readOnly={!canEdit}
              errorOf={errorOf}
              memberName={(memberId) => roster.data?.data.items.find((m) => m.id === memberId)?.full_name}
              onChange={(patch) => setDraft((d) => ({ base: d?.base ?? detail.card, values: { ...(d?.values ?? fromCard(detail.card)), ...patch } }))}
              onConfirm={() => {
                reset();
                confirm.mutate({ associationId, documentId: detail.id, data: { card_revision: base.revision, amount: 'all' } });
              }}
            />
          </fieldset>
          {field('description', t.fields.description, (p) => (
            <Textarea {...p} rows={3} disabled={replaced || busy} value={values.description} onChange={set('description')} />
          ))}
        </fieldset>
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
        {canEdit && (
          <div className="flex items-center gap-1">
            <Button type="submit" disabled={replaced || busy} aria-describedby={replaced ? `${id}-save-why` : undefined}>
              {save.isPending ? t.saving : t.save}
            </Button>
            {replaced && <InfoHint id={`${id}-save-why`}>{t.replaced}</InfoHint>}
          </div>
        )}
      </form>
      {canEdit && (
        <DocumentUpload
          associationId={associationId}
          previousVersionId={detail.id}
          blocked={replaced ? t.replaced : dirty ? t.saveBeforeVersion : undefined}
          onUploaded={onUploaded}
          onSuperseded={() => void refetch()}
        />
      )}
      <LeaveDialog blocker={blocker} />
    </div>
  );
}
