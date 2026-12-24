import { useQueryClient } from '@tanstack/react-query';
import { Link, Navigate } from '@tanstack/react-router';
import { useState } from 'react';

import {
  getGetProtocolQueryKey,
  getListMeetingsQueryKey,
  useAddAgendaItemFromCase,
  useCreateMeeting,
  useListBoardMembers,
  useListMeetings,
} from '@/api/gen/endpoints/governance/governance';
import type { Meeting } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogDescription, DialogTitle } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { isNoAccessProblem } from '@/features/identity/shell/entry';
import { InlineAlert } from '@/features/governance/inline-alert';
import { formatDate, uk } from '@/i18n/uk';

interface Problem {
  code?: string;
  detail?: string;
  errors?: { pointer: string }[];
}
type ApiError = { status?: number; info?: Problem } | null | undefined;

const t = uk.openDraft;
const NEW = 'new';
const selectClass =
  'h-9 w-full rounded-md border border-input bg-transparent px-3 text-sm shadow-xs outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 aria-invalid:border-destructive';

const kyivClock = new Intl.DateTimeFormat('en-US', {
  timeZone: 'Europe/Kyiv',
  hourCycle: 'h23',
  year: 'numeric',
  month: '2-digit',
  day: '2-digit',
  hour: '2-digit',
  minute: '2-digit',
});

const kyivOffset = (instant: number) => {
  const parts = Object.fromEntries(kyivClock.formatToParts(instant).map((p) => [p.type, Number(p.value)]));
  return Date.UTC(parts.year!, parts.month! - 1, parts.day, parts.hour, parts.minute) - instant;
};

// A datetime-local value is a Kyiv wall time, whatever zone the browser is in. The second pass settles
// the offset when the first guess fell on the other side of a summer/winter change.
function kyivToIso(local: string): string | undefined {
  const wall = Date.parse(`${local}Z`);
  if (Number.isNaN(wall)) return undefined;
  return new Date(wall - kyivOffset(wall - kyivOffset(wall))).toISOString();
}

// What one refusal says (B5). The reason of a вимкнене ОСББ is the only server text shown.
function refusalText(error: ApiError, fallback: string): string {
  const { status, info } = error ?? {};
  if (status === 404) return t.notFound;
  if (status === 403 && info?.code === 'identity.association_disabled') return uk.association.disabled(info.detail ?? '');
  return t.refusal[info?.code ?? ''] ?? fallback;
}

const pointerNames = (error: ApiError) => (error?.info?.errors ?? []).map((x) => x.pointer.replace(/^\//, ''));

interface Props {
  associationId: string;
  caseId: string;
  onOpened: (protocolId: string) => void;
  onClose: () => void;
}

// B3, B4: a справа goes to the draft of an existing meeting or of a new one. Mounted only while open,
// so a closed dialog remembers nothing.
export function OpenDraftDialog({ associationId, caseId, onOpened, onClose }: Props) {
  const queryClient = useQueryClient();
  const [choice, setChoice] = useState<string | undefined>();
  const [created, setCreated] = useState<Meeting | undefined>();
  const [values, setValues] = useState({ title: '', held_at: '', chair_board_member_id: '' });
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [failure, setFailure] = useState<{ error: ApiError; fallback: string } | undefined>();

  const meetings = useListMeetings(associationId, undefined, { query: { retry: false } });
  const listed = meetings.data?.data.items ?? [];
  const options = created && !listed.some((m) => m.id === created.id) ? [created, ...listed] : listed;
  // Fixed at the first answer: a later re-read must not move the choice or hide what was typed.
  if (choice === undefined && (meetings.data || meetings.isError)) setChoice(options[0]?.id ?? NEW);
  const selected = choice ?? NEW;
  const isNew = choice === NEW;
  const date = values.held_at.split('T')[0]!;
  const board = useListBoardMembers(associationId, { on: date, limit: 100 }, { query: { retry: false, enabled: isNew && date !== '' } });

  const createMeeting = useCreateMeeting();
  const addCase = useAddAgendaItemFromCase();
  const pending = choice === undefined || createMeeting.isPending || addCase.isPending;

  const errors = [meetings.error, isNew ? board.error : null, failure?.error] as ApiError[];
  if (errors.some((e) => e?.status === 401)) return <Navigate to="/sign-in" replace />;
  if (errors.some(isNoAccessProblem)) return <Navigate to="/no-access" replace />;

  const set = (name: keyof typeof values) => (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) => {
    const { value } = e.target;
    // Another date has another board in force, so the chosen головуючий is asked again.
    setValues((v) => {
      const newDate = name === 'held_at' && value.split('T')[0] !== v.held_at.split('T')[0];
      return { ...v, [name]: value, ...(newDate ? { chair_board_member_id: '' } : {}) };
    });
  };

  // Field errors go next to their inputs; the rest, and fields not on screen, to the top.
  const fail = (err: unknown, fallback: string) => {
    const error = err as ApiError;
    const names = error?.status === 422 ? pointerNames(error) : [];
    if (names.length === 0) return setFailure({ error, fallback });
    const onScreen = (name: string) => selected === NEW && name in values;
    setFieldErrors(Object.fromEntries(names.filter(onScreen).map((name) => [name, t.fieldErrors[name] ?? fallback])));
    const hidden = names.filter((name) => !onScreen(name));
    if (hidden.length === 0) return;
    const known = hidden.map((name) => t.fieldNames[name]).filter(Boolean);
    setFailure({ error, fallback: known.length === hidden.length ? t.refusedFields(known.join(', ')) : fallback });
  };

  const openDraft = (meetingId: string) =>
    addCase.mutate(
      { associationId, meetingId, data: { case_id: caseId } },
      {
        onSuccess: (res) => {
          void queryClient.invalidateQueries({ queryKey: getGetProtocolQueryKey(associationId, res.data.id) });
          onOpened(res.data.id);
        },
        onError: (err) => fail(err, t.failed),
      },
    );

  const submit = (e: React.FormEvent) => {
    e.preventDefault();
    setFieldErrors({});
    setFailure(undefined);
    if (selected !== NEW) return openDraft(selected);
    const heldAt = kyivToIso(values.held_at);
    if (!heldAt) return setFieldErrors({ held_at: t.fieldErrors.held_at! });
    createMeeting.mutate(
      { associationId, data: { title: values.title, held_at: heldAt, chair_board_member_id: values.chair_board_member_id || null } },
      {
        onSuccess: (res) => {
          // B4: from here on a retry goes to this meeting.
          setCreated(res.data);
          setChoice(res.data.id);
          void queryClient.invalidateQueries({ queryKey: getListMeetingsQueryKey(associationId) });
          openDraft(res.data.id);
        },
        onError: (err) => fail(err, t.meetingFailed),
      },
    );
  };

  const field = (name: keyof typeof values, label: string, control: (p: object) => React.ReactNode) => {
    const error = fieldErrors[name];
    const id = `open-draft-${name}`;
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

  const readFailure = (query: { error: unknown; refetch: () => unknown }, fallback: string) => (
    <InlineAlert
      title={refusalText(query.error as ApiError, fallback)}
      action={
        <Button type="button" variant="outline" onClick={() => void query.refetch()}>
          {uk.association.retry}
        </Button>
      }
    />
  );

  const settingsMissing = failure?.error?.info?.code === 'governance.settings_missing';

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="max-h-[90svh] overflow-y-auto">
        <DialogTitle>{t.title}</DialogTitle>
        <DialogDescription>{t.hint}</DialogDescription>
        <form noValidate onSubmit={submit} className="grid gap-4">
          {failure &&
            (settingsMissing ? (
              <InlineAlert
                title={t.settingsMissing(
                  pointerNames(failure.error)
                    .map((name) => t.settingNames[name] ?? name)
                    .join(', '),
                )}
                action={
                  <Link className="text-sm underline" to="/o/$associationId/settings" params={{ associationId }}>
                    {t.settingsLink}
                  </Link>
                }
              />
            ) : (
              <InlineAlert title={refusalText(failure.error, failure.fallback)} />
            ))}
          {failure && created?.id === selected && <p className="text-[13px] text-muted-foreground">{t.meetingCreated}</p>}
          {meetings.isError && readFailure(meetings, t.meetingsFailed)}
          {choice === undefined ? (
            <p className="text-sm text-muted-foreground" aria-busy>
              {t.loading}
            </p>
          ) : (
            <div className="grid gap-1.5">
              <Label htmlFor="open-draft-meeting">{t.meeting}</Label>
              <select
                id="open-draft-meeting"
                className={selectClass}
                value={selected}
                disabled={createMeeting.isPending || addCase.isPending}
                onChange={(e) => {
                  setChoice(e.target.value);
                  setFieldErrors({});
                  setFailure(undefined);
                }}
              >
                {options.map((m) => (
                  <option key={m.id} value={m.id}>
                    {t.meetingOption(m.title, formatDate(m.held_at))}
                  </option>
                ))}
                <option value={NEW}>{t.newMeeting}</option>
              </select>
            </div>
          )}
          {isNew && (
            <>
              {field('title', t.meetingTitle, (p) => <Input {...p} value={values.title} onChange={set('title')} />)}
              {field('held_at', t.heldAt, (p) => <Input {...p} type="datetime-local" value={values.held_at} onChange={set('held_at')} />)}
              {board.isError && readFailure(board, t.boardFailed)}
              {field('chair_board_member_id', t.chair, (p) => (
                <select {...p} className={selectClass} value={values.chair_board_member_id} onChange={set('chair_board_member_id')}>
                  <option value="">{t.noChair}</option>
                  {(board.data?.data.items ?? []).map((m) => (
                    <option key={m.id} value={m.id}>
                      {m.full_name}
                    </option>
                  ))}
                </select>
              ))}
            </>
          )}
          <Button type="submit" disabled={pending}>
            {t.submit}
          </Button>
        </form>
      </DialogContent>
    </Dialog>
  );
}
