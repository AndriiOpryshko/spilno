// The sums of a card: the card form and the window of a protocol's text share them.
import { useState } from 'react';

import type { DocumentAmountConfirmationAmount, DocumentCard, DocumentCardInput, DocumentKind, DocumentReading } from '@/api/gen/model';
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

// Kopiyky as they are typed, without going through a float. Areas in hundredths of a square metre are typed alike.
export const writeAmount = (kopiyky: number | null) =>
  kopiyky === null ? '' : `${Math.trunc(kopiyky / 100).toLocaleString('uk-UA')},${String(kopiyky % 100).padStart(2, '0')}`;

export const fromCard = (card: DocumentCard) => ({
  kind: card.kind ?? '',
  number: card.number ?? '',
  document_date: card.document_date ?? '',
  counterparty: card.counterparty ?? '',
  counterparty_code: card.counterparty_code ?? '',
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

// «ЄДРПОУ контрагента» is eight digits or nothing (AC-96). Ten are a person's tax number, which is not entered.
export function codeError(code: string) {
  const digits = code.trim();
  if (!digits || /^\d{8}$/.test(digits)) return undefined;
  return /^\d{10}$/.test(digits) ? t.taxNumber : t.fieldErrors.counterparty_code;
}

// The fields that cannot be read in the card form inside `form`: an amount that is not money, a ЄДРПОУ of another
// form, and a partly typed date, which reads as '' (and fires no change) and must not be saved as «no date».
export function unreadFields(values: Values, form: ParentNode | null) {
  const fields: string[] = amounts.filter((name) => readAmount(values[name]) === undefined).map((name) => `${name}_kopiyky`);
  if (codeError(values.counterparty_code)) fields.push('counterparty_code');
  if (form?.querySelector<HTMLInputElement>('input[type="date"]')?.validity.badInput) fields.push('document_date');
  return fields;
}

// `readingId` is the reading applied to the values; without one the card keeps its own (AC-72).
export const toInput = (base: DocumentCard, v: Values, readingId = base.reading_id): DocumentCardInput => ({
  card_revision: base.revision,
  reading_id: readingId,
  kind: (v.kind || null) as DocumentKind | null,
  number: v.number || null,
  document_date: v.document_date || null,
  counterparty: v.counterparty || null,
  counterparty_code: v.counterparty_code.trim() || null,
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

// Words a refused save, confirmation or reading. `gone` means the session or the access is, and RequestFallback navigates.
export function cardRefusal(error: unknown, otherwise = t.failed) {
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
    if (failed.status !== 422) return otherwise;
    if (named.includes('amount')) return t.cannotConfirm;
    // Every named field shows its own text.
    return named.length > 0 && named.every((field) => t.fieldErrors[field]) ? undefined : t.invalid;
  })();
  return { gone, code, named, refusal };
}

export type ControlProps = { id: string; 'aria-required'?: true; 'aria-invalid'?: true; 'aria-describedby'?: string };

export function Field({
  id,
  label,
  error,
  model,
  required,
  children,
}: {
  id: string;
  label: string;
  error?: string;
  // The server refuses the field when empty.
  required?: boolean;
  // The value is the one the model gave (AC-72).
  model?: boolean;
  children: (p: ControlProps) => React.ReactNode;
}) {
  const described = [error && `${id}-error`, model && `${id}-model`].filter(Boolean).join(' ');
  return (
    <div className="grid content-start gap-1.5">
      <Label htmlFor={id} required={required}>{label}</Label>
      {children({ id, 'aria-required': required || undefined, 'aria-invalid': error ? true : undefined, 'aria-describedby': described || undefined })}
      {model && (
        <p id={`${id}-model`} className="text-xs text-muted-foreground">
          {t.fromModel}
        </p>
      )}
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

// Three fields for sums that one «Сума до сплати» cannot show: neither total only nor exactly 20% ПДВ.
const needsManual = (v: Values) => {
  const [net, vat, total] = amounts.map((name) => readAmount(v[name]));
  if (net === null && vat === null) return false;
  if (total == null) return true;
  const tax = vatOf(total);
  return vat !== tax || net !== total - tax;
};

// The model's sums as the form writes them, the three together; none when it says why it could not read them.
// A printed ПДВ that is exactly the 20% of the total gives «Без ПДВ»: the card opens as one sum (AC-73).
const readSums = (r: DocumentReading) => {
  const { vat_kopiyky: vat, total_kopiyky: total } = r;
  let net = r.net_kopiyky;
  if (r.amounts_issue || (net === null && vat === null && total === null)) return undefined;
  if (net === null && vat !== null && total !== null && vat === vatOf(total)) net = total - vat;
  return { net: writeAmount(net), vat: writeAmount(vat), total: writeAmount(total) };
};

const readTexts = ['kind', 'number', 'document_date', 'counterparty', 'counterparty_code', 'subject', 'due_text'] as const;

// «Замінити всі» ('all') takes what the reading has; «Лише порожні» ('empty') fills empty fields only (AC-71).
// «Ваш опис» is never touched.
export function applyReading(values: Values, reading: DocumentReading, mode: 'all' | 'empty'): Values {
  const next = { ...values };
  for (const name of readTexts) {
    const read = reading[name];
    if (read && (mode === 'all' || !values[name].trim())) next[name] = read;
  }
  const sums = readSums(reading);
  return sums && (mode === 'all' || amounts.every((name) => !values[name].trim())) ? { ...next, ...sums } : next;
}

// Amounts are the same when their kopiyky are, however they are typed.
export const sameValue = (name: keyof Values, a: string, b: string) =>
  (amounts as string[]).includes(name) ? readAmount(a) === readAmount(b) : a === b;

// A reading that found a document and none of its values.
export const readNothing = (reading: DocumentReading) => !reading.amounts_issue && readTexts.every((name) => !reading[name]) && !readSums(reading);

// The fields whose value is what the model gave (AC-72). A computed «Без ПДВ» is not the model's.
export function modelFields(values: Values, readings: (DocumentReading | null | undefined)[]) {
  const given = (r: DocumentReading, name: keyof Values) => {
    if (name === 'description') return false;
    if (name === 'net' || name === 'vat' || name === 'total') {
      const kopiyky = r[`${name}_kopiyky`];
      return kopiyky !== null && readAmount(values[name]) === kopiyky;
    }
    return !!r[name] && values[name] === r[name];
  };
  return new Set((Object.keys(values) as (keyof Values)[]).filter((name) => readings.some((r) => r && given(r, name))));
}

const split = (total: string, withVat: boolean) => {
  const kopiyky = readAmount(total);
  if (!withVat || kopiyky == null) return { net: '', vat: '' };
  const vat = vatOf(kopiyky);
  return { net: writeAmount(kopiyky - vat), vat: writeAmount(vat) };
};

// The sums of a card with one confirmation for all of them (AC-49). Key it by the card revision and the applied
// reading: the mode follows the values it starts with until the person picks another.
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
  fromModel,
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
  fromModel?: ReadonlySet<keyof Values>;
  onChange: (patch: Partial<Values>) => void;
  // Without it the sums are confirmed elsewhere: the window after a split confirms all cards at once.
  onConfirm?: () => void;
}) {
  const [manual, setManual] = useState(() => needsManual(values));
  const [withVat, setWithVat] = useState(() => readAmount(values.vat) !== null);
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
    <Field key={name} id={`${id}-${name}_kopiyky`} label={t.amount[name]} error={errorOf(`${name}_kopiyky`)} model={fromModel?.has(name)}>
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
      {onConfirm && !readOnly && !confirmed && !replaced && !mismatch && present.length > 0 && <p className="rounded-md bg-warning-subtle px-3 py-2 text-[13px]">{t.confirmHint}</p>}
      {onConfirm && !readOnly && !confirmed && (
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
