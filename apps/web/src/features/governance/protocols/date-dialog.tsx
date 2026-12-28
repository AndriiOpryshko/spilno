import { useId, useState } from 'react';

import { useGetProtocolDateChange, useSetProtocolDate } from '@/api/gen/endpoints/governance/governance';
import type { Protocol } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { DateField } from '@/components/ui/date-field';
import { Dialog, DialogContent, DialogFooter, DialogTitleWithHint } from '@/components/ui/dialog';
import { InfoHint } from '@/components/ui/info-hint';
import { Label, RequiredNote } from '@/components/ui/label';
import { formatDate, uk } from '@/i18n/uk';

import { InlineAlert } from '../inline-alert';
import { isUnknownOutcome } from '../readiness-card';
import { FinalRefused, pointersOf, Refused, useProtocolWrites } from './writes';

const t = uk.protocolPage;

// «Змінити дату» of a protocol готовий до підпису (AC-116). Mounted only while open.
export function DateDialog({ associationId, protocol, onClose }: { associationId: string; protocol: Protocol; onClose: () => void }) {
  const id = useId();
  const saved = protocol.meeting.meeting_date;
  const [date, setDate] = useState(saved);
  // The revision the window was opened from: somebody else's later change must be seen before it is written over.
  const [revision, setRevision] = useState(protocol.revision);
  const [missing, setMissing] = useState(false);
  const writes = useProtocolWrites(associationId, protocol.id);
  const chosen = date !== '' && date !== saved;
  const check = useGetProtocolDateChange(associationId, protocol.id, { meeting_date: date }, { query: { retry: false, enabled: chosen, gcTime: 0 } });
  const update = useSetProtocolDate({
    mutation: {
      ...writes.mutation,
      onError: async (error: unknown) => {
        const conflict = (error as { info?: { code?: string } }).info?.code === 'governance.draft_revision_conflict';
        if (!conflict && !isUnknownOutcome(error)) return writes.mutation.onError(error);
        await writes.reread();
        setRevision(writes.latestRevision(protocol.revision));
        // What the date means may have changed with the protocol.
        void check.refetch();
      },
    },
  });

  const stale = (update.error as { info?: { code?: string } } | null)?.info?.code === 'governance.draft_revision_conflict';
  const cut = isUnknownOutcome(update.error);
  const refused = pointersOf(update.error).includes('meeting_date');
  const fieldError = missing || refused ? t.meetingDateMissing : undefined;
  const answer = chosen && check.isSuccess && !check.isFetching ? check.data.data : undefined;
  const warnings = answer
    ? [answer.board_differs && t.date.board, answer.date_in_texts && t.date.inText, answer.typed_date_in_texts && t.date.typed].filter((w): w is string => !!w)
    : [];
  // An empty date is not a reason: pressing says it at the field.
  const why = date === saved ? t.date.same : chosen && !answer ? (check.isError ? t.date.checkFailed : t.date.checking) : undefined;

  const submit = (e: React.FormEvent) => {
    e.preventDefault();
    update.reset();
    setMissing(!date);
    if (!date || why) return;
    update.mutate({ associationId, protocolId: protocol.id, data: { protocol_revision: revision, meeting_date: date } }, { onSuccess: onClose });
  };

  return (
    <Dialog open onOpenChange={(open) => !open && !update.isPending && onClose()}>
      <DialogContent className="max-h-[90svh] overflow-y-auto">
        <DialogTitleWithHint hint={t.date.hint}>{t.date.title}</DialogTitleWithHint>
        <form noValidate onSubmit={submit} className="grid gap-4">
          <p className="text-sm">{t.newPdf}</p>
          {stale && <InlineAlert title={t.date.stale(formatDate(saved))} />}
          {cut && <InlineAlert title={t.date.cut(formatDate(saved))} />}
          {!stale && !cut && !refused && <FinalRefused associationId={associationId} error={update.error} onRetry={update.reset} words={t.date.refusal} />}
          <RequiredNote />
          <div className="grid gap-1.5">
            <Label htmlFor={id} required>
              {uk.protocols.dialog.date}
            </Label>
            <DateField
              id={id}
              aria-required
              aria-invalid={fieldError ? true : undefined}
              aria-describedby={fieldError ? `${id}-error` : undefined}
              value={date}
              onChange={(e) => {
                setDate(e.target.value);
                setMissing(false);
                update.reset();
              }}
            />
            {fieldError && (
              <p id={`${id}-error`} className="text-[13px] text-destructive">
                {fieldError}
              </p>
            )}
          </div>
          {chosen && check.isError && (
            <>
              <Refused error={check.error} onRetry={() => void check.refetch()} words={{ ...t.date.refusal, failed: t.date.checkFailed }} />
              <Button type="button" variant="outline" className="justify-self-start" onClick={() => void check.refetch()}>
                {uk.association.retry}
              </Button>
            </>
          )}
          <div role="status" className="grid gap-2 text-sm font-medium empty:hidden">
            {warnings.map((w) => (
              <p key={w}>{w}</p>
            ))}
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" disabled={update.isPending} onClick={onClose}>
              {t.cancel}
            </Button>
            <span className="flex items-center justify-end gap-1">
              <Button type="submit" disabled={!!why || update.isPending} aria-describedby={why ? `${id}-why` : undefined}>
                {update.isPending ? t.saving : t.save}
              </Button>
              {why && <InfoHint id={`${id}-why`}>{why}</InfoHint>}
            </span>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
