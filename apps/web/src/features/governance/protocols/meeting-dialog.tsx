import { useId, useState } from 'react';

import { useListBoardMembers, useUpdateProtocolMeeting } from '@/api/gen/endpoints/governance/governance';
import type { Protocol } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { DateField } from '@/components/ui/date-field';
import { Dialog, DialogContent, DialogFooter, DialogTitleWithHint } from '@/components/ui/dialog';
import { Label, RequiredNote } from '@/components/ui/label';
import { selectClass } from '@/components/ui/select-class';
import { formatDate, uk } from '@/i18n/uk';

import { InlineAlert } from '../inline-alert';
import { pointersOf, Refused, useProtocolWrites } from './writes';

const t = uk.protocolPage;

// «Змінити дату чи головуючого» (AC-56). Mounted only while open, so typed values live as long as the window.
export function MeetingDialog({ associationId, protocol, onClose }: { associationId: string; protocol: Protocol; onClose: () => void }) {
  const id = useId();
  const [date, setDate] = useState(protocol.meeting.meeting_date);
  const [chair, setChair] = useState(protocol.meeting.chair_board_member_id ?? '');
  // The revision the window was opened from: somebody else's later change must be seen before it is written over.
  const [revision, setRevision] = useState(protocol.revision);
  const [dateMissing, setDateMissing] = useState(false);
  const board = useListBoardMembers(associationId, { on: date, limit: 100 }, { query: { retry: false, enabled: date !== '' } });
  const writes = useProtocolWrites(associationId, protocol.id);
  const update = useUpdateProtocolMeeting({
    mutation: {
      ...writes.mutation,
      onError: async (error: unknown) => {
        if ((error as { info?: { code?: string } }).info?.code !== 'governance.draft_revision_conflict') return writes.mutation.onError(error);
        // The window shows what is saved now; the next try is made on top of it.
        await writes.reread();
        setRevision(writes.latestRevision(protocol.revision));
      },
    },
  });

  // A ревізор presides over nothing.
  const members = (board.data?.data.items ?? []).filter((m) => m.position !== 'auditor');
  const chosen = members.some((m) => m.id === chair) ? chair : '';
  const leftBoard = chair !== '' && chosen === '' && board.isSuccess;
  const named = pointersOf(update.error);
  const dateError = dateMissing || named.includes('meeting_date') ? t.meetingDateMissing : undefined;
  const chairError = named.includes('chair_board_member_id') ? t.chairRefused : leftBoard ? t.chairLeftBoard : undefined;
  const stale = (update.error as { info?: { code?: string } } | null)?.info?.code === 'governance.draft_revision_conflict';
  const savedChair = protocol.roster_in_force.find((m) => m.id === protocol.meeting.chair_board_member_id)?.full_name ?? uk.protocols.dialog.noChair;
  const unexplained = !stale && !!update.error && !(named.length > 0 && named.every((p) => p === 'meeting_date' || p === 'chair_board_member_id'));

  const submit = (e: React.FormEvent) => {
    e.preventDefault();
    update.reset();
    // An empty or partly typed date reads as ''.
    setDateMissing(!date);
    if (!date) return;
    update.mutate(
      { associationId, protocolId: protocol.id, data: { protocol_revision: revision, meeting_date: date, chair_board_member_id: chosen || null } },
      { onSuccess: onClose },
    );
  };

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="max-h-[90svh] overflow-y-auto">
        <DialogTitleWithHint hint={t.meetingHint}>{t.changeMeeting}</DialogTitleWithHint>
        <form noValidate onSubmit={submit} className="grid gap-4">
          {stale && <InlineAlert title={t.meetingStale(formatDate(protocol.meeting.meeting_date), savedChair)} />}
          {unexplained && <Refused error={update.error} onRetry={update.reset} />}
          <RequiredNote />
          <div className="grid gap-1.5">
            <Label htmlFor={`${id}-date`} required>{uk.protocols.dialog.date}</Label>
            <DateField
              id={`${id}-date`}
              aria-required
              aria-invalid={dateError ? true : undefined}
              aria-describedby={dateError ? `${id}-date-error` : undefined}
              value={date}
              onChange={(e) => {
                setDate(e.target.value);
                setDateMissing(false);
                update.reset();
              }}
            />
            {dateError && (
              <p id={`${id}-date-error`} className="text-[13px] text-destructive">
                {dateError}
              </p>
            )}
          </div>
          {board.isError && (
            <InlineAlert
              title={uk.protocols.dialog.boardFailed}
              action={
                <Button type="button" variant="outline" onClick={() => void board.refetch()}>
                  {uk.association.retry}
                </Button>
              }
            />
          )}
          <div className="grid gap-1.5">
            <Label htmlFor={`${id}-chair`}>{t.chair}</Label>
            <select
              id={`${id}-chair`}
              className={selectClass}
              aria-invalid={chairError ? true : undefined}
              aria-describedby={chairError ? `${id}-chair-error` : undefined}
              value={chosen}
              onChange={(e) => {
                setChair(e.target.value);
                update.reset();
              }}
            >
              <option value="">{uk.protocols.dialog.noChair}</option>
              {members.map((m) => (
                <option key={m.id} value={m.id}>
                  {m.full_name}
                </option>
              ))}
            </select>
            {chairError && (
              <p id={`${id}-chair-error`} className="text-[13px] text-destructive">
                {chairError}
              </p>
            )}
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={onClose}>
              {t.cancel}
            </Button>
            {/* Without the board of the date the chair would be sent empty. */}
            <Button type="submit" disabled={update.isPending || (date !== '' && !board.isSuccess)}>
              {update.isPending ? t.saving : t.save}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
