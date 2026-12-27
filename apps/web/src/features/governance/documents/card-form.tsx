import { useIsMutating, useQueryClient } from '@tanstack/react-query';
import { useId, useState } from 'react';

import { getUploadDocumentMutationKey, useConfirmDocumentAmount, useListBoardMembers, useSaveDocumentCard, type UploadDocumentMutationVariables } from '@/api/gen/endpoints/governance/governance';
import { DocumentKind, type DocumentAmountConfirmationAmount, type DocumentCard, type DocumentCardInput, type LibraryDocumentDetail } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { DateField } from '@/components/ui/date-field';
import { InfoHint } from '@/components/ui/info-hint';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { selectClass } from '@/components/ui/select-class';
import { Textarea } from '@/components/ui/textarea';
import { isNoAccessProblem } from '@/features/identity/shell/entry';
import { RequestFallback } from '@/features/identity/shell/request-fallback';
import { formatDateTime, formatUah, uk } from '@/i18n/uk';

import { InlineAlert } from '../inline-alert';
import type { ProblemError } from '../upload-refusal';
import { DocumentUpload } from './document-upload';
import { storeDocument } from './shared';

const t = uk.documents;
const amounts: DocumentAmountConfirmationAmount[] = ['net', 'vat', 'total'];
// No maxLength here: it would cut pasted text silently; the server refuses and names the field (AC-48).
const texts = ['number', 'counterparty', 'subject', 'due_text'] as const;

// Kopiyky as they are typed, without going through a float.
const writeAmount = (kopiyky: number | null) =>
  kopiyky === null ? '' : `${Math.trunc(kopiyky / 100).toLocaleString('uk-UA')},${String(kopiyky % 100).padStart(2, '0')}`;

const fromCard = (card: DocumentCard) => ({
  kind: card.kind ?? '',
  number: card.number ?? '',
  document_date: card.document_date ?? '',
  counterparty: card.counterparty ?? '',
  subject: card.subject ?? '',
  due_text: card.due_text ?? '',
  description: card.description ?? '',
  net: writeAmount(card.net.amount_kopiyky),
  vat: writeAmount(card.vat.amount_kopiyky),
  total: writeAmount(card.total.amount_kopiyky),
});
type Values = ReturnType<typeof fromCard>;

// "184 500,5" -> 18450050; undefined when it is not an amount of money.
const toKopiyky = (input: string) => {
  const match = /^(\d+)(?:[.,](\d{1,2}))?$/.exec(input.replace(/\s/g, ''));
  if (!match) return undefined;
  const kopiyky = Number(match[1]) * 100 + Number((match[2] ?? '').padEnd(2, '0'));
  return Number.isSafeInteger(kopiyky) ? kopiyky : undefined;
};

// null for an empty field, undefined for text that is not an amount.
const readAmount = (text: string) => (text.trim() ? toKopiyky(text) : null);

const toInput = (revision: number, v: Values): DocumentCardInput => ({
  card_revision: revision,
  kind: (v.kind || null) as DocumentKind | null,
  number: v.number || null,
  document_date: v.document_date || null,
  counterparty: v.counterparty || null,
  subject: v.subject || null,
  due_text: v.due_text || null,
  description: v.description || null,
  net_kopiyky: readAmount(v.net) ?? null,
  vat_kopiyky: readAmount(v.vat) ?? null,
  total_kopiyky: readAmount(v.total) ?? null,
});

function sumLine(v: Values) {
  const [net, vat, total] = amounts.map((name) => readAmount(v[name]));
  if (net == null || vat == null || total == null) return t.missing;
  const difference = net + vat - total;
  return difference === 0 ? t.matches : t.differs(formatUah(Math.abs(difference) / 100));
}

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

  // The roster names who confirmed. shortcut: the first 100 entries; an unnamed one shows the date only.
  const anyConfirmed = amounts.some((name) => base[name].confirmed_at);
  const roster = useListBoardMembers(associationId, { limit: 100 }, { query: { retry: false, enabled: anyConfirmed } });

  const failed = (save.error ?? confirm.error) as ProblemError & { info?: { errors?: { pointer: string }[] } } | null;
  const reset = () => {
    save.reset();
    confirm.reset();
  };
  // RequestFallback navigates to /sign-in or /no-access.
  const gone = failed?.status === 401 || isNoAccessProblem(failed);
  const code = failed?.info?.code ?? '';
  const named = failed?.status === 422 ? (failed.info?.errors ?? []).map((e) => e.pointer.replace(/^\//, '')) : [];
  const errorOf = (field: string) => {
    if (unread.includes(field)) return field === 'document_date' ? t.fieldErrors[field] : t.badAmount;
    return named.includes(field) ? t.fieldErrors[field] : undefined;
  };
  const refusal = (() => {
    if (!failed) return undefined;
    if (code === 'identity.association_disabled') return uk.association.disabled(failed.info?.detail ?? '');
    if (t.refusal[code]) return t.refusal[code];
    if (failed.status === 404) return t.notFound;
    if (failed.status !== 422) return t.failed;
    if (named.includes('amount')) return t.cannotConfirm;
    // Every named field shows its own text.
    return named.length > 0 && named.every((field) => t.fieldErrors[field]) ? undefined : t.invalid;
  })();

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

  const field = (name: string, label: string, control: (p: { id: string; 'aria-invalid'?: true; 'aria-describedby'?: string }) => React.ReactNode) => {
    const fieldId = `${id}-${name}`;
    const error = errorOf(name);
    return (
      <div className="grid content-start gap-1.5">
        <Label htmlFor={fieldId}>{label}</Label>
        {control({ id: fieldId, 'aria-invalid': error ? true : undefined, 'aria-describedby': error ? `${fieldId}-error` : undefined })}
        {error && (
          <p id={`${fieldId}-error`} className="text-[13px] text-destructive">
            {error}
          </p>
        )}
      </div>
    );
  };

  const amountRow = (name: DocumentAmountConfirmationAmount) => {
    const { confirmed_at, confirmed_by_member_id } = base[name];
    const member = roster.data?.data.items.find((m) => m.id === confirmed_by_member_id)?.full_name;
    const why = replaced ? t.replaced : !values[name].trim() ? t.emptyAmount : dirty ? t.saveFirst : undefined;
    const whyId = `${id}-${name}-why`;
    return (
      <div key={name} className="space-y-1">
        <div className="flex flex-wrap items-end gap-2">
          <div className="min-w-40 flex-1">
            {field(`${name}_kopiyky`, t.amount[name], (p) => (
              <Input {...p} inputMode="decimal" disabled={replaced || busy} value={values[name]} onChange={set(name)} />
            ))}
          </div>
          {/* A confirmation belongs to the saved value: an edited one shows none. */}
          {(!confirmed_at || values[name] !== saved[name]) && (
            <div className="flex items-center gap-1">
              <Button
                type="button"
                variant="outline"
                aria-label={t.confirmAmount(t.amount[name])}
                aria-describedby={why ? whyId : undefined}
                disabled={!!why || busy}
                onClick={() => {
                  reset();
                  confirm.mutate({ associationId, documentId: detail.id, data: { card_revision: base.revision, amount: name } });
                }}
              >
                {t.confirm}
              </Button>
              {why && <InfoHint id={whyId}>{why}</InfoHint>}
            </div>
          )}
        </div>
        {confirmed_at && values[name] === saved[name] && (
          <p className="text-xs text-success">
            {t.confirmed(formatDateTime(confirmed_at))}
            {member && ` · ${member}`}
          </p>
        )}
      </div>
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
          <p role="status" className="text-[13px] text-muted-foreground">
            {sumLine(values)}
          </p>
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
