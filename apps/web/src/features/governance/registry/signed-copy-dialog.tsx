import { useQueryClient } from '@tanstack/react-query';
import { useNavigate } from '@tanstack/react-router';
import { useEffect, useId, useRef, useState, type RefObject } from 'react';

import { getDownloadFileUrl, getGetSignedProtocolQueryKey, useCorrectSignedCopy, useLockProtocolWithSignedCopy } from '@/api/gen/endpoints/governance/governance';
import type { MeetingFacts, MeetingFactsInput, Protocol, SignedProtocol } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogFooter, DialogTitleWithHint } from '@/components/ui/dialog';
import { FileField } from '@/components/ui/file-field';
import { InfoHint } from '@/components/ui/info-hint';
import { Input } from '@/components/ui/input';
import { Label, RequiredMark, RequiredNote } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import { formatDateTime, uk } from '@/i18n/uk';

import { InlineAlert } from '../inline-alert';
import { LeaveDialog, useLeaveBlocker } from '../leave-guard';
import { codeOf, FinalRefused, isUnknownOutcome, pointersOf, storeSigned, useProtocolWrites } from '../protocols/writes';
import { allowedTypes, checkFile, type ProblemError } from '../upload-refusal';
import { ScanCheckStatus, useScanCheck } from './scan-check';
import { useMemberName } from './use-member-name';

const t = uk.signedCopy;

type Member = { id: string; full_name: string };
type Item = { id: string; number: number; subject: string | null };
type Submission = { file: File | undefined; facts: MeetingFactsInput; reason: string };

const fileWords = { invalid: uk.documents.fileInvalid, empty: uk.documents.fileEmpty, name: uk.documents.fileNameInvalid };

// The server's pointers on the fields of the form. The request validator names an item by its place in the sent list.
function fieldOf(pointer: string, items: Item[]) {
  if (pointer === 'meeting_facts/present_member_ids') return 'present';
  if (pointer === 'meeting_facts/corrections_note') return 'note';
  if (pointer === 'reason') return 'reason';
  if (pointer === 'scan') return 'file';
  const item = /^meeting_facts\/item_votes\/([^/]+)/.exec(pointer)?.[1];
  const id = items.find((it, i) => it.id === item || String(i) === item)?.id;
  return id ? `votes/${id}` : undefined;
}

const serverWords = (field: string) =>
  field.startsWith('votes/')
    ? t.votesMissing
    : { present: t.presentMissing, note: t.noteMissing, reason: t.reasonMissing, file: t.refusal['governance.file_invalid']! }[field]!;

const isCount = (value: string) => /^\d{1,6}$/.test(value);

// The one form of signing and correcting: the scan and the facts written on the paper (AC-14, AC-136). Nothing comes
// from the vote in spilno.
function CopyDialog({
  associationId,
  protocolId,
  title,
  hint,
  board,
  items,
  current,
  dirtyRef,
  pending,
  blocked,
  error,
  banner,
  onEdit,
  onSubmit,
  onClose,
}: {
  associationId: string;
  protocolId: string;
  title: string;
  hint: string;
  board: Member[];
  items: Item[];
  // The current version's facts when correcting (the fields start from them once); absent when signing.
  current?: MeetingFacts;
  // Set while there are typed values that leaving would lose; the caller clears it once they are saved.
  dirtyRef: RefObject<boolean>;
  pending: boolean;
  blocked?: boolean;
  error: unknown;
  banner: React.ReactNode;
  onEdit: () => void;
  // `done` is called when the request has answered.
  onSubmit: (submission: Submission, done: () => void) => void;
  onClose: () => void;
}) {
  const id = useId();
  const form = useRef<HTMLFormElement>(null);
  const [file, setFile] = useState<File>();
  const [present, setPresent] = useState<string[]>(current?.present_member_ids ?? []);
  const [votes, setVotes] = useState<Record<string, string[]>>(() =>
    Object.fromEntries(current?.item_votes.map((v) => [v.agenda_item_id, [v.votes_for, v.votes_against, v.votes_abstained].map(String)]) ?? []),
  );
  const [corrected, setCorrected] = useState(current?.has_handwritten_corrections ?? false);
  const [note, setNote] = useState(current?.corrections_note ?? '');
  const [reason, setReason] = useState('');
  const [confirmed, setConfirmed] = useState(false);
  const [tried, setTried] = useState(0);
  const [asking, setAsking] = useState(false);
  // `pending` comes a tick after the press; a double press must send once.
  const sent = useRef(false);
  const check = useScanCheck(associationId, protocolId);
  const blocker = useLeaveBlocker(() => dirtyRef.current);

  const edit = () => {
    dirtyRef.current = true;
    // What the server said about a field is about the value before this change.
    if (pointersOf(error).length) onEdit();
  };

  const bad = file && checkFile(file);
  const missing: Record<string, string> = {};
  if (bad) missing.file = fileWords[bad];
  else if (!file && !current) missing.file = t.fileMissing;
  if (present.length === 0) missing.present = t.presentMissing;
  for (const item of items) if (![0, 1, 2].every((i) => isCount(votes[item.id]?.[i] ?? ''))) missing[`votes/${item.id}`] = t.votesMissing;
  if (corrected && !note.trim()) missing.note = t.noteMissing;
  if (current && !reason.trim()) missing.reason = t.reasonMissing;
  if (check.differs && !confirmed) missing.confirm = t.confirmMissing;

  const served = pointersOf(error)
    .map((pointer) => fieldOf(pointer, items))
    // The note has no field while «є виправлення» is off: the banner tells it then.
    .filter((f): f is string => !!f && (f !== 'note' || corrected) && (f !== 'reason' || !!current));
  // A file that cannot be sent is told at once; the rest after a press.
  const errors: Record<string, string> = {
    ...Object.fromEntries(served.map((f) => [f, serverWords(f)])),
    ...(tried ? missing : bad ? { file: missing.file! } : {}),
  };

  const focusFirst = () => form.current?.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus();
  useEffect(() => {
    if (tried) focusFirst();
  }, [tried]);
  useEffect(() => {
    if (error) focusFirst();
  }, [error]);

  const submit = (e: React.FormEvent) => {
    e.preventDefault();
    if (sent.current || pending || blocked || check.checking) return;
    if (Object.keys(missing).length) return setTried((n) => n + 1);
    sent.current = true;
    const done = () => {
      sent.current = false;
    };
    onSubmit({
      file,
      reason: reason.trim(),
      facts: {
        present_member_ids: board.filter((m) => present.includes(m.id)).map((m) => m.id),
        item_votes: items.map((item) => {
          const [votes_for, votes_against, votes_abstained] = votes[item.id]!.map(Number) as [number, number, number];
          return { agenda_item_id: item.id, votes_for, votes_against, votes_abstained };
        }),
        has_handwritten_corrections: corrected,
        corrections_note: corrected ? note.trim() : null,
      },
    }, done);
  };

  const close = () => {
    if (pending) return;
    if (dirtyRef.current) setAsking(true);
    else onClose();
  };
  const invalid = (field: string, also?: string) => ({
    'aria-invalid': errors[field] ? true : undefined,
    'aria-describedby': [errors[field] && `${id}-${field}-error`, also].filter(Boolean).join(' ') || undefined,
  });
  const fieldError = (field: string) =>
    errors[field] && (
      <p id={`${id}-${field}-error`} className="text-[13px] text-destructive">
        {errors[field]}
      </p>
    );

  return (
    <>
      <Dialog open onOpenChange={(open) => !open && close()}>
        <DialogContent className="max-h-[90svh] max-w-lg overflow-y-auto">
          <DialogTitleWithHint hint={hint}>{title}</DialogTitleWithHint>
          <form ref={form} noValidate onSubmit={submit} className="grid min-w-0 gap-4">
            <RequiredNote />
            <div className="grid gap-1.5">
              <Label htmlFor={`${id}-file`} required={!current}>
                {current ? t.newFile : t.file}
              </Label>
              <p id={`${id}-about`} className="text-[13px] text-muted-foreground">
                {t.fileNote} {t.gemini} {current && t.keepScan(current.signed_scan.original_name)}
              </p>
              <FileField
                id={`${id}-file`}
                aria-required={!current || undefined}
                {...invalid('file', `${id}-about`)}
                accept={allowedTypes.join(',')}
                disabled={pending}
                onChange={(e) => {
                  const chosen = e.target.files?.[0];
                  setFile(chosen);
                  setConfirmed(false);
                  check.start(chosen && !checkFile(chosen) ? chosen : undefined);
                  edit();
                }}
              />
              {fieldError('file')}
            </div>
            <ScanCheckStatus checking={check.checking} outcome={check.outcome} />
            {check.differs && (
              <div className="grid gap-1.5">
                <label className="flex items-start gap-2 text-sm font-medium">
                  <input
                    type="checkbox"
                    className="mt-0.5 size-4"
                    {...invalid('confirm')}
                    checked={confirmed}
                    onChange={(e) => {
                      setConfirmed(e.target.checked);
                      edit();
                    }}
                  />
                  {t.confirm}
                </label>
                {fieldError('confirm')}
              </div>
            )}

            <fieldset className="grid min-w-0 gap-1.5" aria-describedby={errors.present ? `${id}-present-error` : undefined}>
              <legend className="mb-1.5 text-sm font-medium">
                {t.present} <RequiredMark />
              </legend>
              {board.map((m) => (
                <label key={m.id} className="flex items-start gap-2 text-sm break-words">
                  <input
                    type="checkbox"
                    className="mt-0.5 size-4"
                    {...invalid('present')}
                    checked={present.includes(m.id)}
                    onChange={(e) => {
                      setPresent((old) => (e.target.checked ? [...old, m.id] : old.filter((p) => p !== m.id)));
                      edit();
                    }}
                  />
                  {m.full_name}
                </label>
              ))}
              {fieldError('present')}
            </fieldset>

            <p className="text-[13px] text-muted-foreground">{t.fromPaper}</p>
            {items.map((item) => {
              const field = `votes/${item.id}`;
              return (
                <fieldset key={item.id} className="grid min-w-0 gap-1.5">
                  <legend className="mb-1.5 text-sm font-medium break-words">
                    {t.votes(item.number, item.subject)} <RequiredMark />
                  </legend>
                  <div className="grid grid-cols-3 gap-2">
                    {[t.for, t.against, t.abstain].map((name, i) => (
                      <label key={name} className="grid gap-1 text-[13px]">
                        {name}
                        <Input
                          type="number"
                          min={0}
                          step={1}
                          inputMode="numeric"
                          aria-required
                          aria-invalid={errors[field] && (!isCount(votes[item.id]?.[i] ?? '') || served.includes(field)) ? true : undefined}
                          aria-describedby={errors[field] ? `${id}-${field}-error` : undefined}
                          value={votes[item.id]?.[i] ?? ''}
                          onChange={(e) => {
                            setVotes((old) => {
                              const next = [...(old[item.id] ?? ['', '', ''])];
                              next[i] = e.target.value;
                              return { ...old, [item.id]: next };
                            });
                            edit();
                          }}
                        />
                      </label>
                    ))}
                  </div>
                  {fieldError(field)}
                </fieldset>
              );
            })}

            <label className="flex items-start gap-2 text-sm">
              <input
                type="checkbox"
                className="mt-0.5 size-4"
                checked={corrected}
                onChange={(e) => {
                  setCorrected(e.target.checked);
                  edit();
                }}
              />
              {t.corrected}
            </label>
            {corrected && (
              <div className="grid gap-1.5">
                <Label htmlFor={`${id}-note`} required>
                  {t.note}
                </Label>
                <Textarea
                  id={`${id}-note`}
                  aria-required
                  {...invalid('note')}
                  value={note}
                  onChange={(e) => {
                    setNote(e.target.value);
                    edit();
                  }}
                />
                {fieldError('note')}
              </div>
            )}
            {current && (
              <div className="grid gap-1.5">
                <Label htmlFor={`${id}-reason`} required>
                  {t.reason}
                </Label>
                <Textarea
                  id={`${id}-reason`}
                  aria-required
                  maxLength={1000}
                  {...invalid('reason')}
                  value={reason}
                  onChange={(e) => {
                    setReason(e.target.value);
                    edit();
                  }}
                />
                {fieldError('reason')}
              </div>
            )}

            {/* The fields tell what the server named; anything else is told here. */}
            {served.length === 0 && banner}
            <DialogFooter>
              <Button type="button" variant="outline" disabled={pending} onClick={close}>
                {uk.protocolPage.cancel}
              </Button>
              <span className="flex items-center justify-end gap-1">
                <Button type="submit" disabled={pending || blocked || check.checking} aria-describedby={check.checking ? `${id}-wait` : undefined}>
                  {pending ? t.sending : current ? t.save : t.submit}
                </Button>
                {check.checking && <InfoHint id={`${id}-wait`}>{t.wait}</InfoHint>}
              </span>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>
      <LeaveDialog blocker={blocker} words={t.leave} />
      <LeaveDialog blocker={{ status: asking ? 'blocked' : 'idle', reset: () => setAsking(false), proceed: onClose }} words={t.leave} />
    </>
  );
}

// «Завантажити підписаний скан» of a protocol готовий до підпису (AC-14). Mounted only while open.
export function SignDialog({ associationId, protocol, onClose }: { associationId: string; protocol: Protocol; onClose: () => void }) {
  // What was printed when the window was opened: that is the paper being scanned.
  const [opened] = useState(() => ({
    copy: protocol.print_copies.find((c) => !c.voided_at)?.id ?? '',
    board: protocol.roster_in_force,
    items: [...protocol.agenda_items].sort((a, b) => a.position - b.position).map((item, i) => ({ id: item.id, number: i + 1, subject: item.subject })),
  }));
  const dirtyRef = useRef(false);
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const writes = useProtocolWrites(associationId, protocol.id);
  const save = useLockProtocolWithSignedCopy({
    mutation: {
      onSuccess: (response) => storeSigned(queryClient, associationId, response),
      onError: async (error: unknown) => {
        if (!pointersOf(error).length) await writes.reread();
      },
    },
  });
  const open = () => {
    dirtyRef.current = false;
    void navigate({ to: '/o/$associationId/registry/$protocolId', params: { associationId, protocolId: protocol.id } });
  };
  // Signed meanwhile, or the answer of this window's own request was lost.
  const signed = protocol.state === 'signed' && !save.isSuccess;

  return (
    <CopyDialog
      associationId={associationId}
      protocolId={protocol.id}
      title={t.upload}
      hint={t.hint}
      board={opened.board}
      items={opened.items}
      dirtyRef={dirtyRef}
      pending={save.isPending}
      blocked={signed || save.isSuccess}
      error={save.error}
      onEdit={save.reset}
      onClose={onClose}
      onSubmit={({ file, facts }, done) =>
        save.mutate({ associationId, protocolId: protocol.id, data: { print_copy_id: opened.copy, scan: file!, meeting_facts: facts } }, { onSuccess: open, onSettled: done })
      }
      banner={
        signed && !save.isPending ? (
          <InlineAlert
            title={t.signedAlready}
            action={
              <Button type="button" variant="outline" onClick={open}>
                {t.openSigned}
              </Button>
            }
          />
        ) : isUnknownOutcome(save.error) ? (
          <InlineAlert title={t.cut} />
        ) : (
          <FinalRefused associationId={associationId} error={coded(save.error)} onRetry={save.reset} words={t.refusal} />
        )
      }
    />
  );
}

// Two refusals come without a code: 413 is the size, a 422 is the request validator's.
function coded(error: unknown) {
  const { status, info } = (error ?? {}) as ProblemError;
  if (status === 413) return { status: 422, info: { code: 'governance.file_invalid' } };
  return status === 422 && !info?.code ? { status, info: { code: 'invalid' } } : error;
}

// «Виправити скан чи дані» of a signed protocol (AC-136). Mounted only while open.
export function CorrectDialog({ associationId, protocol, onClose }: { associationId: string; protocol: SignedProtocol; onClose: () => void }) {
  const latest = protocol.versions[0]!;
  // The version this one replaces. It moves on only after the person was told that somebody else corrected.
  const [versionId, setVersionId] = useState(latest.id);
  const dirtyRef = useRef(false);
  const queryClient = useQueryClient();
  const nameOf = useMemberName(associationId, protocol.board);
  const queryKey = getGetSignedProtocolQueryKey(associationId, protocol.protocol_id);
  const save = useCorrectSignedCopy({
    mutation: {
      onSuccess: (response) => storeSigned(queryClient, associationId, response),
      onError: async (error: unknown) => {
        const changed = codeOf(error) === 'governance.signed_copy_changed';
        if (!changed && !isUnknownOutcome(error)) return;
        await queryClient.invalidateQueries({ queryKey, exact: true });
        const fresh = queryClient.getQueryData<{ data: SignedProtocol }>(queryKey)?.data.versions[0];
        if (changed && fresh) setVersionId(fresh.id);
      },
    },
  });
  const changed = codeOf(save.error) === 'governance.signed_copy_changed';

  return (
    <CopyDialog
      associationId={associationId}
      protocolId={protocol.protocol_id}
      title={t.correct}
      hint={t.correctHint}
      board={protocol.board}
      items={protocol.items.map((i) => ({ id: i.id, number: i.position, subject: i.subject }))}
      current={latest.meeting_facts}
      dirtyRef={dirtyRef}
      pending={save.isPending}
      error={save.error}
      onEdit={save.reset}
      onClose={onClose}
      onSubmit={({ file, facts, reason }, done) =>
        save.mutate(
          { associationId, protocolId: protocol.protocol_id, data: { version_id: versionId, reason, meeting_facts: facts, ...(file && { scan: file }) } },
          {
            onSuccess: () => {
              dirtyRef.current = false;
              onClose();
            },
            onSettled: done,
          },
        )
      }
      banner={
        changed ? (
          <InlineAlert title={t.changed}>
            {t.changedBy(nameOf(latest.meeting_facts.entered_by_member_id), formatDateTime(latest.meeting_facts.entered_at), latest.reason ?? '')}{' '}
            <a className="underline" href={getDownloadFileUrl(associationId, latest.meeting_facts.signed_scan.id)}>
              {t.changedScan}
            </a>
          </InlineAlert>
        ) : isUnknownOutcome(save.error) ? (
          <InlineAlert title={latest.id === versionId ? t.cutUnchanged : t.cutCorrected} />
        ) : (
          <FinalRefused associationId={associationId} error={coded(save.error)} onRetry={save.reset} words={t.refusal} />
        )
      }
    />
  );
}
