// The sums of a card: the card form and the window of a protocol's text share them.
import { useState } from 'react';

import type { DocumentAmountConfirmationAmount, DocumentCard, DocumentCardInput, DocumentKind } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { InfoHint } from '@/components/ui/info-hint';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { isNoAccessProblem } from '@/features/identity/shell/entry';
import { boardOnlyText } from '@/features/identity/shell/use-rights';
import { formatDateTime, formatUah, uk } from '@/i18n/uk';

import type { ProblemError } from '../upload-refusal';

const t = uk.documents;
// One amount of the card; the API also takes 'all'.
export type AmountName = Exclude<DocumentAmountConfirmationAmount, 'all'>;
export const amounts: AmountName[] = ['net', 'vat', 'total'];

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
    if (boardOnlyText(failed)) return boardOnlyText(failed);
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

// ПДВ 20% inside the total, half a kopiyka up.
const vatOf = (total: number) => Math.floor((total + 3) / 6);

const saysVat = (card: DocumentCard) => card.vat.amount_kopiyky !== null;
// Three fields for a stored card that one «Сума до сплати» cannot show: neither total only nor exactly 20% ПДВ.
const needsManual = ({ net, vat, total }: DocumentCard) => {
  if (net.amount_kopiyky === null && vat.amount_kopiyky === null) return false;
  if (total.amount_kopiyky === null) return true;
  const tax = vatOf(total.amount_kopiyky);
  return vat.amount_kopiyky !== tax || net.amount_kopiyky !== total.amount_kopiyky - tax;
};

const split = (total: string, withVat: boolean) => {
  const kopiyky = readAmount(total);
  if (!withVat || kopiyky == null) return { net: '', vat: '' };
  const vat = vatOf(kopiyky);
  return { net: writeAmount(kopiyky - vat), vat: writeAmount(vat) };
};

// The sums of a card with one confirmation for all of them (AC-49). Key it by the card revision: the mode follows
// the stored card until the person picks another.
export function Sums({
  id,
  base,
  values,
  dirty,
  replaced,
  busy,
  readOnly,
  errorOf,
  memberName,
  onChange,
  onConfirm,
}: {
  id: string;
  base: DocumentCard;
  values: Values;
  dirty: boolean;
  replaced: boolean;
  busy: boolean;
  // A reader sees the sums and the confirmation, and nothing to press.
  readOnly?: boolean;
  errorOf: (field: string) => string | undefined;
  memberName: (memberId: string | null) => string | undefined;
  onChange: (patch: Partial<Values>) => void;
  onConfirm: () => void;
}) {
  const [manual, setManual] = useState(() => needsManual(base));
  const [withVat, setWithVat] = useState(() => saysVat(base));
  const saved = fromCard(base);
  const present = amounts.map((name) => base[name]).filter((a) => a.amount_kopiyky !== null);
  const confirmed = present.length > 0 && present.every((a) => a.confirmed_at);
  const [net, vat, total] = amounts.map((name) => base[name].amount_kopiyky);
  const mismatch = net != null && vat != null && total != null && net + vat !== total;
  const why = replaced ? t.replaced : dirty ? t.saveFirst : present.length === 0 ? t.emptyAmount : mismatch ? sumLine(saved) : undefined;
  const last = present.reduce((a, b) => ((b.confirmed_at ?? '') > (a.confirmed_at ?? '') ? b : a), base.total);
  const who = memberName(last.confirmed_by_member_id);

  const off = readOnly || replaced || busy;

  const input = (name: AmountName) => (
    <Field key={name} id={`${id}-${name}_kopiyky`} label={t.amount[name]} error={errorOf(`${name}_kopiyky`)}>
      {(p) => (
        <Input
          {...p}
          inputMode="decimal"
          disabled={off}
          value={values[name]}
          onChange={(e) => onChange({ [name]: e.target.value, ...(!manual && split(e.target.value, withVat)) })}
        />
      )}
    </Field>
  );

  return (
    <div className="grid gap-3">
      {manual ? (
        amounts.map(input)
      ) : (
        <>
          {input('total')}
          <Label className="flex items-center gap-2">
            <input
              type="checkbox"
              className="size-4 accent-primary"
              disabled={off}
              checked={withVat}
              onChange={(e) => {
                setWithVat(e.target.checked);
                onChange(split(values.total, e.target.checked));
              }}
            />
            {t.withVat}
          </Label>
          {withVat && values.vat && <p className="text-[13px] text-muted-foreground">{t.split(values.net, values.vat)}</p>}
          {!readOnly && (
            <Button type="button" size="sm" variant="ghost" className="justify-self-start" disabled={off} onClick={() => setManual(true)}>
              {t.manual}
            </Button>
          )}
        </>
      )}
      {manual && (
        <p role="status" className="text-[13px] text-muted-foreground">
          {sumLine(values)}
        </p>
      )}
      {!readOnly && !confirmed && !replaced && !mismatch && present.length > 0 && <p className="rounded-md bg-warning-subtle px-3 py-2 text-[13px]">{t.confirmHint}</p>}
      {!readOnly && !confirmed && (
        <div className="flex items-center gap-1">
          <Button type="button" variant="outline" aria-describedby={why ? `${id}-confirm-why` : undefined} disabled={!!why || busy} onClick={onConfirm}>
            {t.confirm}
          </Button>
          {why && <InfoHint id={`${id}-confirm-why`}>{why}</InfoHint>}
        </div>
      )}
      {/* A confirmation belongs to the saved value: an edited one shows none. */}
      {confirmed && !dirty && last.confirmed_at && (
        <p className="text-xs text-success">
          {t.confirmed(formatDateTime(last.confirmed_at))}
          {who && ` · ${who}`}
        </p>
      )}
    </div>
  );
}
