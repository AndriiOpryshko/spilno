import { useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';

import { getGetProtocolQueryKey, useAddDecisionSlot, useCorrectDecisionSlot } from '@/api/gen/endpoints/governance/governance';
import { type BoardMember, type CaseDocument, Currency, type DecisionSlot, SlotKind, type SlotValue, type SlotValueInput } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { DateField } from '@/components/ui/date-field';
import { Dialog, DialogContent, DialogDescription, DialogTitle } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import { InlineAlert } from '@/features/governance/inline-alert';
import { isNoAccessProblem } from '@/features/identity/shell/entry';
import { RequestFallback } from '@/features/identity/shell/request-fallback';
import { uk } from '@/i18n/uk';

const t = uk.decisionSlot;

export type SlotFormProps = {
  associationId: string;
  protocolId: string;
  // The revision of the protocol on screen.
  revision: number;
  documents: CaseDocument[];
  members: BoardMember[];
  onClose: () => void;
  // Called once the protocol has been read again after a conflict, so the parent can pass the new revision.
  onReload?: () => void;
} & ({ slot: DecisionSlot; agendaItemId?: never } | { agendaItemId: string; slot?: never });

interface Values {
  amount: string;
  currency: Currency;
  text_value: string;
  date_value: string;
  date_end_value: string;
  person_member_id: string;
  source_document_id: string;
}

// A correction starts from the current value; its document stays empty, the new value is the person's own.
const initialValues = (slot?: DecisionSlot): Values => {
  const current: SlotValue | undefined = slot?.values.find((v) => v.id === slot.confirmation?.slot_value_id) ?? slot?.values[0];
  return {
    amount: current?.amount_kopiyky != null ? (current.amount_kopiyky / 100).toFixed(2).replace('.', ',') : '',
    currency: current?.currency ?? Currency.UAH,
    text_value: current?.text_value ?? '',
    date_value: current?.date_value ?? '',
    date_end_value: current?.date_end_value ?? '',
    person_member_id: current?.person_member_id ?? '',
    source_document_id: '',
  };
};

// "184 500,5" -> 18450050; undefined when it is not an amount of money.
const toKopiyky = (input: string) => {
  const match = /^(\d+)(?:[.,](\d{1,2}))?$/.exec(input.replace(/\s/g, ''));
  if (!match) return undefined;
  const kopiyky = Number(match[1]) * 100 + Number((match[2] ?? '').padEnd(2, '0'));
  return Number.isSafeInteger(kopiyky) ? kopiyky : undefined;
};

// Only the fields of the kind are sent (SL-5); an empty one is left out and the server names it.
const valueInput = (kind: SlotKind, v: Values): SlotValueInput => {
  const source = v.source_document_id ? { source_document_id: v.source_document_id } : {};
  const date = v.date_value ? { date_value: v.date_value } : {};
  switch (kind) {
    case SlotKind.amount:
      return { ...(v.amount.trim() ? { amount_kopiyky: toKopiyky(v.amount) } : {}), currency: v.currency, ...source };
    case SlotKind.date:
      return { ...date, ...source };
    case SlotKind.term:
      return { ...date, ...(v.date_end_value ? { date_end_value: v.date_end_value } : {}), ...source };
    case SlotKind.person:
      return { ...(v.person_member_id ? { person_member_id: v.person_member_id } : {}), ...source };
    default:
      return { text_value: v.text_value, ...source };
  }
};

const selectClass =
  'h-9 w-full rounded-md border border-input bg-transparent px-3 text-sm shadow-xs outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 aria-invalid:border-destructive';

// Add a slot to an agenda item or correct one, in one dialog; mounted only while it is open.
export function SlotForm({ associationId, protocolId, revision, documents, members, onClose, onReload, slot, agendaItemId }: SlotFormProps) {
  const queryClient = useQueryClient();
  const reload = () => queryClient.invalidateQueries({ queryKey: getGetProtocolQueryKey(associationId, protocolId) });
  const onSuccess = async () => {
    await reload();
    onClose();
  };
  const add = useAddDecisionSlot({ mutation: { onSuccess } });
  const correct = useCorrectDecisionSlot({ mutation: { onSuccess } });
  const mutation = slot ? correct : add;

  const [newKind, setKind] = useState<SlotKind>(SlotKind.amount);
  const kind = slot?.kind ?? newKind;
  const [values, setValues] = useState(() => initialValues(slot));
  const [unreadAmount, setUnreadAmount] = useState(false);
  const set = (name: keyof Values) => (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement>) =>
    setValues((v) => ({ ...v, [name]: e.target.value }));

  const shown: string[] = [
    ...(slot ? [] : ['kind']),
    ...{
      amount: ['amount_kopiyky', 'currency'],
      date: ['date_value'],
      term: ['date_value', 'date_end_value'],
      person: ['person_member_id'],
      counterparty: ['text_value'],
      funding_source: ['text_value'],
      document_ref: ['text_value'],
      votes: ['text_value'],
      non_participation: ['text_value'],
    }[kind],
    'source_document_id',
  ];

  const { status, info } = (mutation.error ?? {}) as { status?: number; info?: { code?: string; detail?: string; errors?: { pointer: string }[] } };
  // RequestFallback navigates to /sign-in or /no-access.
  if (status === 401 || isNoAccessProblem(mutation.error)) return <RequestFallback error={mutation.error} onRetry={mutation.reset} />;
  const conflict = status === 409 && info?.code === 'governance.draft_revision_conflict';
  // Fields are marked by pointer whatever the code: the shared request validator sends none.
  const named = status === 422 ? (info?.errors ?? []).map((e) => e.pointer.replace(/^\/(value\/)?/, '')) : [];
  const invalid = new Set([...named, ...(unreadAmount ? ['amount_kopiyky'] : [])]);
  // The reason of a вимкнене ОСББ is the only server text shown: otherwise the code picks the words.
  const refusal =
    mutation.isError && !conflict && (named.length === 0 || named.some((name) => !shown.includes(name)))
      ? info?.code === 'identity.association_disabled'
        ? uk.association.disabled(info.detail ?? '')
        : (t.refusal[info?.code ?? ''] ?? t.form.failed)
      : undefined;

  const submit = (e: React.FormEvent) => {
    e.preventDefault();
    mutation.reset();
    const unread = kind === SlotKind.amount && values.amount.trim() !== '' && toKopiyky(values.amount) === undefined;
    setUnreadAmount(unread);
    if (unread) return;
    const value = valueInput(kind, values);
    if (slot) correct.mutate({ associationId, protocolId, slotId: slot.id, data: { protocol_revision: revision, value } });
    else add.mutate({ associationId, protocolId, agendaItemId: agendaItemId!, data: { protocol_revision: revision, kind, value } });
  };

  const field = (name: string, label: string, control: (p: object) => React.ReactNode) => {
    const id = `slot-${name}`;
    const error = invalid.has(name) ? t.form.fieldErrors[name] : undefined;
    return (
      <div className="grid gap-1.5">
        <Label htmlFor={id}>{label}</Label>
        {control({ id, 'aria-invalid': error ? true : undefined, 'aria-describedby': error ? `${id}-error` : undefined })}
        {error && (
          <p id={`${id}-error`} className="text-[13px] text-destructive">
            {error}
          </p>
        )}
      </div>
    );
  };

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="max-h-[90svh] overflow-y-auto">
        <DialogTitle>{slot ? t.form.correctTitle(t.kind[slot.kind]) : t.form.addTitle}</DialogTitle>
        <DialogDescription>{t.form.hint}</DialogDescription>
        <form noValidate onSubmit={submit} className="grid gap-4">
          {conflict && (
            <InlineAlert
              title={t.conflict}
              action={
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  onClick={() => {
                    void reload().then(() => {
                      mutation.reset();
                      onReload?.();
                    });
                  }}
                >
                  {t.reload}
                </Button>
              }
            />
          )}
          {refusal && <InlineAlert title={refusal} />}
          {!slot &&
            field('kind', t.form.kind, (p) => (
              <select
                {...p}
                className={selectClass}
                value={kind}
                onChange={(e) => {
                  setKind(e.target.value as SlotKind);
                  setUnreadAmount(false);
                  mutation.reset();
                }}
              >
                {Object.values(SlotKind).map((k) => (
                  <option key={k} value={k}>
                    {t.kind[k]}
                  </option>
                ))}
              </select>
            ))}
          {kind === SlotKind.amount && (
            <>
              {field('amount_kopiyky', t.form.amount, (p) => <Input {...p} inputMode="decimal" value={values.amount} onChange={set('amount')} />)}
              {field('currency', t.form.currency, (p) => (
                <select {...p} className={selectClass} value={values.currency} onChange={set('currency')}>
                  {Object.values(Currency).map((c) => (
                    <option key={c} value={c}>
                      {c}
                    </option>
                  ))}
                </select>
              ))}
            </>
          )}
          {shown.includes('text_value') &&
            field('text_value', t.form.text, (p) => <Textarea {...p} rows={2} value={values.text_value} onChange={set('text_value')} />)}
          {kind === SlotKind.date && field('date_value', t.form.date, (p) => <DateField {...p} value={values.date_value} onChange={set('date_value')} />)}
          {kind === SlotKind.term && (
            <>
              {field('date_value', t.form.termStart, (p) => <DateField {...p} value={values.date_value} onChange={set('date_value')} />)}
              {field('date_end_value', t.form.termEnd, (p) => <DateField {...p} value={values.date_end_value} onChange={set('date_end_value')} />)}
            </>
          )}
          {kind === SlotKind.person &&
            field('person_member_id', t.form.person, (p) => (
              <select {...p} className={selectClass} value={values.person_member_id} onChange={set('person_member_id')}>
                <option value="">{t.form.choosePerson}</option>
                {members.map((m) => (
                  <option key={m.id} value={m.id}>
                    {m.full_name}
                  </option>
                ))}
              </select>
            ))}
          {field('source_document_id', t.form.sourceDocument, (p) => (
            <select {...p} className={selectClass} value={values.source_document_id} onChange={set('source_document_id')}>
              <option value="">{t.form.noDocument}</option>
              {documents.map((d) => (
                <option key={d.id} value={d.id}>
                  {d.file.original_name}
                </option>
              ))}
            </select>
          ))}
          <Button type="submit" disabled={mutation.isPending}>
            {t.form.save}
          </Button>
        </form>
      </DialogContent>
    </Dialog>
  );
}
