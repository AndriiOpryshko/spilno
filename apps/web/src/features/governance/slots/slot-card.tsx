import { useQueryClient } from '@tanstack/react-query';
import { useId } from 'react';

import { getGetProtocolQueryKey, useConfirmDecisionSlot } from '@/api/gen/endpoints/governance/governance';
import type { BoardMember, CaseDocument, DecisionSlot, ProtocolState, SlotValue } from '@/api/gen/model';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { InlineAlert } from '@/features/governance/inline-alert';
import { isNoAccessProblem } from '@/features/identity/shell/entry';
import { RequestFallback } from '@/features/identity/shell/request-fallback';
import { formatDate, formatUah, uk } from '@/i18n/uk';

const t = uk.decisionSlot;

export interface SlotCardProps {
  associationId: string;
  protocolId: string;
  // The revision of the protocol the slot was read from.
  revision: number;
  state: ProtocolState;
  slot: DecisionSlot;
  // The protocol's documents and roster, to name what a value points at.
  documents: CaseDocument[];
  members: BoardMember[];
  // Extra controls of the parent (correct, add); shown only while the protocol is a чернетка.
  actions?: React.ReactNode;
}

// One слот рішення of a protocol: its current value, the other values and their confirmation.
export function SlotCard({ associationId, protocolId, revision, state, slot, documents, members, actions }: SlotCardProps) {
  const headingId = useId();
  const currentId = useId();
  const othersId = useId();
  const queryClient = useQueryClient();
  const reload = () => queryClient.invalidateQueries({ queryKey: getGetProtocolQueryKey(associationId, protocolId) });
  // The refetch is awaited, so the buttons stay disabled until the new revision is shown.
  const confirm = useConfirmDecisionSlot({ mutation: { onSuccess: reload } });
  const editable = state === 'draft';

  // The confirmed value stays current while a newer one waits beside it (AC-28b); values are newest first.
  const current = slot.values.find((v) => v.id === slot.confirmation?.slot_value_id) ?? slot.values[0];
  const others = slot.values.filter((v) => v !== current);

  const { status, info } = (confirm.error ?? {}) as { status?: number; info?: { code?: string; detail?: string } };
  // RequestFallback navigates to /sign-in or /no-access.
  if (status === 401 || isNoAccessProblem(confirm.error)) return <RequestFallback error={confirm.error} onRetry={confirm.reset} />;
  const conflict = status === 409 && info?.code === 'governance.draft_revision_conflict';

  const write = (v: SlotValue) => {
    if (v.amount_kopiyky !== null) return money(v.amount_kopiyky, v.currency ?? 'UAH');
    if (v.text_value !== null) return v.text_value;
    if (v.date_value !== null) {
      return v.date_end_value !== null ? t.term(formatDate(v.date_value), formatDate(v.date_end_value)) : formatDate(v.date_value);
    }
    if (v.person_member_id !== null) return members.find((m) => m.id === v.person_member_id)?.full_name ?? t.unknownPerson;
    return t.noValue;
  };

  const show = (v: SlotValue) => {
    const text = write(v);
    const document = documents.find((d) => d.id === v.source_document_id);
    const confirmed = slot.status === 'confirmed' && slot.confirmation?.slot_value_id === v.id;
    return (
      <div className="flex flex-wrap items-start gap-3">
        <div className="min-w-0 flex-1 space-y-1">
          <p className="text-[15px] leading-[22px] break-words">{text}</p>
          <p className="text-xs leading-4 text-muted-foreground">
            {t.origin[v.origin]}
            {document && ` · ${t.document(document.file.original_name)}`}
          </p>
          {v.source_fragment && <blockquote className="border-l-2 pl-3 text-[13px] text-muted-foreground">{v.source_fragment}</blockquote>}
        </div>
        {editable && !confirmed && (
          <Button
            size="sm"
            variant="outline"
            aria-label={t.confirmValue(text)}
            disabled={confirm.isPending}
            onClick={() => confirm.mutate({ associationId, protocolId, slotId: slot.id, data: { protocol_revision: revision, slot_value_id: v.id } })}
          >
            {t.confirm}
          </Button>
        )}
      </div>
    );
  };

  return (
    <section aria-labelledby={headingId} className="space-y-3 border-b px-4 py-4 last:border-b-0 md:px-6">
      <div className="flex flex-wrap items-center gap-2">
        <h3 id={headingId} className="text-sm font-semibold">
          {t.kind[slot.kind]}
        </h3>
        <Badge variant="outline">{t.status[slot.status]}</Badge>
        {editable && actions && <div className="ml-auto flex gap-2">{actions}</div>}
      </div>

      {confirm.isError &&
        (conflict ? (
          <InlineAlert
            title={t.conflict}
            action={
              <Button
                size="sm"
                variant="outline"
                onClick={() => {
                  void reload().then(() => confirm.reset());
                }}
              >
                {t.reload}
              </Button>
            }
          />
        ) : (
          // The reason of a вимкнене ОСББ is the only server text shown: otherwise the code picks the words.
          <InlineAlert title={info?.code === 'identity.association_disabled' ? uk.association.disabled(info.detail ?? '') : (t.refusal[info?.code ?? ''] ?? t.failed)} />
        ))}

      <div role="group" aria-labelledby={currentId}>
        <p id={currentId} className="sr-only">
          {t.current}
        </p>
        {current ? show(current) : <p className="text-[15px] text-muted-foreground">{t.noValue}</p>}
      </div>

      {others.length > 0 && (
        <div className="space-y-2">
          <p id={othersId} className="text-xs font-medium text-muted-foreground">
            {t.others}
          </p>
          <ul aria-labelledby={othersId} className="space-y-3">
            {others.map((v) => (
              <li key={v.id}>{show(v)}</li>
            ))}
          </ul>
        </div>
      )}
    </section>
  );
}

const money = (kopiyky: number, currency: NonNullable<SlotValue['currency']>) =>
  currency === 'UAH' ? formatUah(kopiyky / 100) : new Intl.NumberFormat('uk-UA', { style: 'currency', currency }).format(kopiyky / 100);
