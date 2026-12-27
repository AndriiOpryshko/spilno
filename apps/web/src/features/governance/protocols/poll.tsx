import { useQueryClient } from '@tanstack/react-query';
import { useId } from 'react';

import { getDownloadFileUrl, getGetProtocolQueryKey, useReturnProtocolToDraft, type useCastPollVote } from '@/api/gen/endpoints/governance/governance';
import { PollChoice, type PollRound, type Protocol } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { InfoHint } from '@/components/ui/info-hint';
import { useAllMemberships } from '@/features/identity/shell/use-all-memberships';
import { useRights } from '@/features/identity/shell/use-rights';
import { formatDateTime, uk } from '@/i18n/uk';

import { ConfirmDelete } from '../confirm-delete';
import { DocumentPreview } from '../documents/document-preview';
import { Refused, useProtocolWrites } from './writes';

const t = uk.protocolPage;
const card = 'rounded-lg border bg-card px-4 py-4 md:px-6';

// The PDF the board votes on beside the vote itself (AC-30..AC-32, AC-41, AC-102). No verdict is ever shown.
export function Voting({ associationId, protocol, vote }: { associationId: string; protocol: Protocol; vote: ReturnType<typeof useCastPollVote> }) {
  const copy = protocol.print_copies.find((c) => !c.voided_at);
  const round = protocol.poll_rounds.find((r) => !r.closed_at);

  return (
    <div className="grid items-start gap-6 lg:grid-cols-2">
      {copy && <DocumentPreview associationId={associationId} file={copy.file} label={t.poll.pdf} />}
      {round && <Round associationId={associationId} protocol={protocol} round={round} vote={vote} />}
    </div>
  );
}

function Round({ associationId, protocol, round, vote }: { associationId: string; protocol: Protocol; round: PollRound; vote: ReturnType<typeof useCastPollVote> }) {
  const id = useId();
  const queryClient = useQueryClient();
  const memberships = useAllMemberships({ refetchOnMount: false }).data?.data.items;
  const me = memberships?.find((m) => m.association_id === associationId)?.board_member_id;
  // The ревізор and the admin off the board look on (AC-106).
  const votes = useRights(associationId).canEdit && !!me;
  const items = [...protocol.agenda_items].sort((a, b) => a.position - b.position);
  const nameOf = (memberId: string) => protocol.roster_in_force.find((m) => m.id === memberId)?.full_name ?? t.poll.other;

  const cast = (agenda_item_id: string, choice: PollChoice) => {
    if (vote.isPending) return;
    vote.mutate(
      { associationId, protocolId: protocol.id, roundNumber: round.round_number, data: { agenda_item_id, board_member_id: me!, choice } },
      {
        onSuccess: async ({ data }) => {
          const queryKey = getGetProtocolQueryKey(associationId, protocol.id);
          // A read already on its way may be older than this answer.
          await queryClient.cancelQueries({ queryKey, exact: true });
          queryClient.setQueryData<{ data: Protocol }>(queryKey, (old) =>
            old && { ...old, data: { ...old.data, poll_rounds: old.data.poll_rounds.map((r) => (r.id === data.id ? data : r)) } },
          );
        },
      },
    );
  };

  return (
    <section aria-labelledby={id} className="min-w-0 space-y-4">
      <div className="space-y-1">
        <h2 id={id} className="text-base font-semibold">
          {t.poll.title}
        </h2>
        <p className="text-sm text-muted-foreground">{round.label}</p>
        {memberships && !votes && (
          <p className="flex items-center gap-1 text-sm">
            {t.poll.readOnly}
            <InfoHint>{t.poll.readOnlyHint}</InfoHint>
          </p>
        )}
      </div>
      <Refused error={vote.error} onRetry={vote.reset} />
      {items.map((item, index) => {
        const result = round.items.find((i) => i.agenda_item_id === item.id);
        const own = result?.votes.find((v) => v.board_member_id === me)?.choice;
        const tally = result?.tally ?? { for: 0, against: 0, abstain: 0 };
        return (
          <article key={item.id} aria-labelledby={`${id}-${item.id}`} className={`space-y-3 ${card}`}>
            <h3 id={`${id}-${item.id}`} className="text-sm font-semibold break-words">
              {t.item(index + 1)} · {item.subject || t.noSubject}
            </h3>
            {votes && (
              <div role="group" aria-label={t.poll.yourVote(index + 1)} className="flex flex-wrap gap-2">
                {Object.values(PollChoice).map((choice) => (
                  // aria-disabled, not disabled: the pressed button keeps the focus while the vote is sent.
                  <Button
                    key={choice}
                    variant={own === choice ? 'default' : 'outline'}
                    aria-pressed={own === choice}
                    aria-disabled={vote.isPending || undefined}
                    onClick={() => cast(item.id, choice)}
                  >
                    {t.poll.choice[choice]}
                  </Button>
                ))}
              </div>
            )}
            <p className="text-sm font-medium" aria-live="polite">
              {t.poll.tally(tally.for, tally.against, tally.abstain)}
            </p>
            {!!result?.votes.length && (
              <ul aria-label={t.poll.voters(index + 1)} className="space-y-0.5 text-[13px] text-muted-foreground">
                {result.votes.map((v) => (
                  <li key={v.board_member_id} className="break-words">
                    {nameOf(v.board_member_id)}: {t.poll.choice[v.choice]}
                  </li>
                ))}
              </ul>
            )}
          </article>
        );
      })}
    </section>
  );
}

// «Повернути до формування» (AC-103).
export function ReturnToDraft({ associationId, protocol, onReturned }: { associationId: string; protocol: Protocol; onReturned: () => void }) {
  const writes = useProtocolWrites(associationId, protocol.id);
  const back = useReturnProtocolToDraft({
    mutation: {
      onSuccess: async (response: { data: Protocol }) => {
        onReturned();
        await writes.mutation.onSuccess(response);
      },
      // Whatever happened, the next try needs the revision the server has now.
      onError: () => void writes.reread(),
    },
  });

  return (
    <ConfirmDelete
      action={t.toDraft.action}
      title={t.toDraft.title}
      text={t.toDraft.text}
      words={{ confirm: t.toDraft.confirm, deleting: t.toDraft.pending }}
      pending={back.isPending}
      error={back.error}
      refusals={{
        'governance.draft_revision_conflict': t.toDraft.changed,
        'governance.protocol_locked': t.refusal['governance.protocol_locked']!,
        failed: t.toDraft.failed,
      }}
      onConfirm={() => back.mutate({ associationId, protocolId: protocol.id, data: { protocol_revision: protocol.revision } })}
      onClose={back.reset}
    />
  );
}

// PDFs voided by a return to forming, and the rounds whose votes no longer count (AC-05d, AC-103).
export function EarlierPdfs({ associationId, protocol }: { associationId: string; protocol: Protocol }) {
  const id = useId();
  const voided = protocol.print_copies.filter((c) => c.voided_at);
  const closed = protocol.poll_rounds.filter((r) => r.closed_at);
  if (voided.length === 0 && closed.length === 0) return null;

  return (
    <div className="max-w-3xl space-y-3">
      {voided.length > 0 && (
        <section aria-labelledby={id} className="space-y-2">
          <h2 id={id} className="text-sm font-semibold">
            {t.earlier.title}
          </h2>
          <ul aria-labelledby={id} className="space-y-1 text-sm">
            {voided.map((c) => (
              <li key={c.id} className="flex flex-wrap items-center gap-x-3">
                <span>{t.earlier.row(c.number, formatDateTime(c.created_at))}</span>
                <span className="font-medium text-destructive">{t.earlier.voided}</span>
                <a className="underline" aria-label={t.earlier.downloadLabel(c.number, formatDateTime(c.created_at))} href={getDownloadFileUrl(associationId, c.file.id)}>
                  {t.earlier.download}
                </a>
              </li>
            ))}
          </ul>
        </section>
      )}
      {closed.length > 0 && (
        <details className="text-sm">
          <summary className="cursor-pointer font-medium">{t.earlier.rounds}</summary>
          <ul className="mt-2 space-y-1 text-muted-foreground">
            {closed.map((r) => (
              <li key={r.id}>{t.earlier.round(r.round_number)}</li>
            ))}
          </ul>
        </details>
      )}
    </div>
  );
}
