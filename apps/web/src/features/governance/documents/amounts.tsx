// The sums of a card: the card form and the window of a protocol's text share them.
import type { DocumentAmountConfirmationAmount, DocumentCard, DocumentCardInput, DocumentKind } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { InfoHint } from '@/components/ui/info-hint';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { isNoAccessProblem } from '@/features/identity/shell/entry';
import { formatDateTime, formatUah, uk } from '@/i18n/uk';

import type { ProblemError } from '../upload-refusal';

const t = uk.documents;
export const amounts: DocumentAmountConfirmationAmount[] = ['net', 'vat', 'total'];

// Kopiyky as they are typed, without going through a float.
const writeAmount = (kopiyky: number | null) =>
  kopiyky === null ? '' : `${Math.trunc(kopiyky / 100).toLocaleString('uk-UA')},${String(kopiyky % 100).padStart(2, '0')}`;

export const fromCard = (card: DocumentCard) => ({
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
export type Values = ReturnType<typeof fromCard>;

// "184 500,5" -> 18450050; undefined when it is not an amount of money.
const toKopiyky = (input: string) => {
  const match = /^(\d+)(?:[.,](\d{1,2}))?$/.exec(input.replace(/\s/g, ''));
  if (!match) return undefined;
  const kopiyky = Number(match[1]) * 100 + Number((match[2] ?? '').padEnd(2, '0'));
  return Number.isSafeInteger(kopiyky) ? kopiyky : undefined;
};

// null for an empty field, undefined for text that is not an amount.
export const readAmount = (text: string) => (text.trim() ? toKopiyky(text) : null);

export const toInput = (revision: number, v: Values): DocumentCardInput => ({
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

export function sumLine(v: Values) {
  const [net, vat, total] = amounts.map((name) => readAmount(v[name]));
  if (net == null || vat == null || total == null) return t.missing;
  const difference = net + vat - total;
  return difference === 0 ? t.matches : t.differs(formatUah(Math.abs(difference) / 100));
}

// Words a refused save or confirmation. `gone` means the session or the access is, and RequestFallback navigates.
export function cardRefusal(error: unknown) {
  const failed = error as (ProblemError & { info?: { errors?: { pointer: string }[] } }) | null;
  const gone = failed?.status === 401 || isNoAccessProblem(failed);
  const code = failed?.info?.code ?? '';
  const named = failed?.status === 422 ? (failed.info?.errors ?? []).map((e) => e.pointer.replace(/^\//, '')) : [];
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
  return { gone, code, named, refusal };
}

export type ControlProps = { id: string; 'aria-invalid'?: true; 'aria-describedby'?: string };

export function Field({ id, label, error, children }: { id: string; label: string; error?: string; children: (p: ControlProps) => React.ReactNode }) {
  return (
    <div className="grid content-start gap-1.5">
      <Label htmlFor={id}>{label}</Label>
      {children({ id, 'aria-invalid': error ? true : undefined, 'aria-describedby': error ? `${id}-error` : undefined })}
      {error && (
        <p id={`${id}-error`} className="text-[13px] text-destructive">
          {error}
        </p>
      )}
    </div>
  );
}

// One sum with its own confirmation (AC-49).
export function AmountRow({
  id,
  name,
  value,
  saved,
  confirmedAt,
  confirmedBy,
  error,
  disabled,
  busy,
  why,
  onChange,
  onConfirm,
}: {
  id: string;
  name: DocumentAmountConfirmationAmount;
  value: string;
  saved: string;
  confirmedAt: string | null;
  confirmedBy?: string;
  error?: string;
  disabled: boolean;
  busy: boolean;
  // Why it cannot be confirmed now.
  why?: string;
  onChange: (e: React.ChangeEvent<HTMLInputElement>) => void;
  onConfirm: () => void;
}) {
  const whyId = `${id}-${name}-why`;
  return (
    <div className="space-y-1">
      <div className="flex flex-wrap items-end gap-2">
        <div className="min-w-40 flex-1">
          <Field id={`${id}-${name}_kopiyky`} label={t.amount[name]} error={error}>
            {(p) => <Input {...p} inputMode="decimal" disabled={disabled} value={value} onChange={onChange} />}
          </Field>
        </div>
        {/* A confirmation belongs to the saved value: an edited one shows none. */}
        {(!confirmedAt || value !== saved) && (
          <div className="flex items-center gap-1">
            <Button type="button" variant="outline" aria-label={t.confirmAmount(t.amount[name])} aria-describedby={why ? whyId : undefined} disabled={!!why || busy} onClick={onConfirm}>
              {t.confirm}
            </Button>
            {why && <InfoHint id={whyId}>{why}</InfoHint>}
          </div>
        )}
      </div>
      {confirmedAt && value === saved && (
        <p className="text-xs text-success">
          {t.confirmed(formatDateTime(confirmedAt))}
          {confirmedBy && ` · ${confirmedBy}`}
        </p>
      )}
    </div>
  );
}
