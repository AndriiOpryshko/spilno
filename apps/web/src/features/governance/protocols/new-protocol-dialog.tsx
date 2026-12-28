import { useQueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useState } from 'react';

import { getListProtocolsQueryKey, useCreateProtocol, useListBoardMembers, useListProtocols } from '@/api/gen/endpoints/governance/governance';
import { Button } from '@/components/ui/button';
import { DateField } from '@/components/ui/date-field';
import { Dialog, DialogContent, DialogFooter, DialogTitleWithHint } from '@/components/ui/dialog';
import { Label, RequiredNote } from '@/components/ui/label';
import { selectClass } from '@/components/ui/select-class';
import { isNoAccessProblem } from '@/features/identity/shell/entry';
import { RequestFallback } from '@/features/identity/shell/request-fallback';
import { boardOnlyText, useRights } from '@/features/identity/shell/use-rights';
import { uk } from '@/i18n/uk';

import { isDisabledProblem } from '../association';
import { InlineAlert } from '../inline-alert';
import { isOpen } from './is-open';

const t = uk.protocols.dialog;

type ProblemError = { status?: number; info?: { code?: string; detail?: string; errors?: { pointer: string }[] } } | null;

const pointerNames = (error: ProblemError) => (error?.info?.errors ?? []).map((e) => e.pointer.replace(/^\//, ''));
const refusalText = (error: ProblemError, fallback: string) =>
  isDisabledProblem(error) ? uk.association.disabled(error?.info?.detail ?? '') : (boardOnlyText(error) ?? fallback);
const gone = (error: ProblemError) => error?.status === 401 || isNoAccessProblem(error);

// A new protocol from a meeting date (AC-55). Mounted only while open, so typed values live as long as the window.
export function NewProtocolDialog({
  associationId,
  onCreated,
  onClose,
}: {
  associationId: string;
  onCreated: (protocolId: string) => void;
  onClose: () => void;
}) {
  const queryClient = useQueryClient();
  const { selfHosted } = useRights(associationId);
  const [date, setDate] = useState('');
  const [chair, setChair] = useState('');
  const [dateMissing, setDateMissing] = useState(false);
  const board = useListBoardMembers(associationId, { on: date, limit: 100 }, { query: { retry: false, enabled: date !== '' } });
  // Another open protocol on the date is told about, not refused. Read here, without the filters of the page.
  const onDate = useListProtocols(associationId, { date_from: date, date_to: date, limit: 100 }, { query: { retry: false, enabled: date !== '' } });
  // On the hook, not on mutate(): the list is read again even when the window was closed before the answer.
  const create = useCreateProtocol({
    mutation: { onSuccess: () => void queryClient.invalidateQueries({ queryKey: getListProtocolsQueryKey(associationId) }) },
  });

  const failed = create.error as ProblemError;
  const boardError = board.error as ProblemError;
  const onDateError = onDate.error as ProblemError;
  // RequestFallback navigates to /sign-in or /no-access.
  const lost = [failed, boardError, onDateError].find(gone);
  if (lost) return <RequestFallback error={lost} onRetry={create.reset} />;

  const named = failed?.status === 422 ? pointerNames(failed) : [];
  const errorOf = (field: string) => (named.includes(field) || (field === 'meeting_date' && dateMissing) ? t.fieldErrors[field] : undefined);
  const settingsMissing = failed?.info?.code === 'governance.settings_missing';
  const atTop = failed && !settingsMissing && !(named.length > 0 && named.every((name) => t.fieldErrors[name]));
  const sameDate = onDate.data?.data.items.find((p) => isOpen(p) && p.meeting_date === date);

  const submit = (e: React.FormEvent) => {
    e.preventDefault();
    create.reset();
    // An empty or partly typed date reads as ''.
    setDateMissing(!date);
    if (!date) return;
    create.mutate(
      { associationId, data: { meeting_date: date, chair_board_member_id: chair || null } },
      { onSuccess: (response) => onCreated(response.data.id) },
    );
  };

  const field = (name: string, label: string, control: (p: object) => React.ReactNode, required = false) => {
    const error = errorOf(name);
    const id = `new-protocol-${name}`;
    return (
      <div className="grid gap-1.5">
        <Label htmlFor={id} required={required}>{label}</Label>
        {control({ id, 'aria-required': required || undefined, 'aria-invalid': error ? true : undefined, 'aria-describedby': error ? `${id}-error` : undefined })}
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
        <DialogTitleWithHint hint={t.hint}>{uk.protocols.new}</DialogTitleWithHint>
        <form noValidate onSubmit={submit} className="grid gap-4">
          {settingsMissing && (
            <InlineAlert
              title={t.settingsMissing(
                pointerNames(failed)
                  .map((name) => t.settingNames[name] ?? name)
                  .join(', '),
              )}
              action={
                <Link className="text-sm underline" to="/o/$associationId/settings" params={{ associationId }} search={selfHosted ? { tab: 'protocols' } : {}}>
                  {t.settingsLink}
                </Link>
              }
            />
          )}
          {atTop && <InlineAlert title={refusalText(failed, t.failed)} />}
          <RequiredNote />
          {field('meeting_date', t.date, (p) => (
            <DateField
              {...p}
              value={date}
              onChange={(e) => {
                setDate(e.target.value);
                // Another date has another board in force, so the головуючий is asked again.
                setChair('');
                setDateMissing(false);
              }}
            />
          ), true)}
          {sameDate && (
            <p role="status" className="text-[13px]">
              <span>{t.sameDate}</span>{' '}
              <Link className="underline" to="/o/$associationId/protocols/$protocolId" params={{ associationId, protocolId: sameDate.id }}>
                {t.sameDateOpen}
              </Link>
            </p>
          )}
          {onDate.isError && (
            <InlineAlert
              title={refusalText(onDateError, t.sameDateFailed)}
              action={
                <Button type="button" variant="outline" onClick={() => void onDate.refetch()}>
                  {uk.association.retry}
                </Button>
              }
            />
          )}
          {board.isError && (
            <InlineAlert
              title={refusalText(boardError, t.boardFailed)}
              action={
                <Button type="button" variant="outline" onClick={() => void board.refetch()}>
                  {uk.association.retry}
                </Button>
              }
            />
          )}
          {field('chair_board_member_id', t.chair, (p) => (
            <select {...p} className={selectClass} value={chair} onChange={(e) => setChair(e.target.value)}>
              <option value="">{t.noChair}</option>
              {/* A ревізор presides over nothing. */}
              {(board.data?.data.items ?? []).filter((m) => m.position !== 'auditor').map((m) => (
                <option key={m.id} value={m.id}>
                  {m.full_name}
                </option>
              ))}
            </select>
          ))}
          <DialogFooter>
            <Button type="button" variant="outline" onClick={onClose}>
              {t.cancel}
            </Button>
            {/* Waits for the check of the date, so its warning is not missed. */}
            <Button type="submit" disabled={create.isPending || onDate.isLoading}>
              {create.isPending ? t.creating : t.submit}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
