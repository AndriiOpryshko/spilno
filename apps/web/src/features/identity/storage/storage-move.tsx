// The move of the storage to another Google account (AC-60..AC-71, repo ADR 0011).
import { useQueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useEffect, useId, useRef } from 'react';

import { getListChangeHistoryQueryKey } from '@/api/gen/endpoints/governance/governance';
import { getGetStorageConnectionQueryKey, useCancelStorageMove, useCompleteStorageMove, useGetStorageConnection, useStartStorageMove } from '@/api/gen/endpoints/identity/identity';
import type { StorageConnection, StorageMove, UnreadableFile } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { ConfirmDelete } from '@/features/governance/confirm-delete';
import { InlineAlert } from '@/features/governance/inline-alert';
import { isNoAccessProblem } from '@/features/identity/shell/entry';
import { RequestFallback } from '@/features/identity/shell/request-fallback';
import { boardOnlyText, useRights } from '@/features/identity/shell/use-rights';
import { formatMegabytes, uk } from '@/i18n/uk';

const t = uk.storage.move;

type ProblemError = { status?: number; info?: { code?: string; detail?: string } };

// A refusal (a вимкнене ОСББ, no Google on the server) is not a move to show; a passing failure keeps the last answer.
export const refused = (error: unknown) => {
  const status = (error as ProblemError | null)?.status;
  return status !== undefined && (status < 500 || status === 501);
};

// The move while files are read-only; a proposal blocks nothing.
export const movingOf = (connection: StorageConnection | undefined) => (connection?.move && connection.move.state !== 'proposed' ? connection.move : undefined);

export function useStorageMoving(associationId: string) {
  const query = useGetStorageConnection(associationId);
  return refused(query.error) ? undefined : movingOf(query.data?.data);
}

// The notice for everybody in the association. It is the one that polls: the storage section reads the same query.
export function StorageMoveBanner({ associationId, className }: { associationId: string; className?: string }) {
  const queryClient = useQueryClient();
  const { selfHosted } = useRights(associationId);
  const query = useGetStorageConnection(associationId, {
    query: { refetchInterval: (q) => (q.state.data?.data.move?.state === 'running' && !refused(q.state.error) ? 3000 : false) },
  });
  const move = refused(query.error) ? undefined : movingOf(query.data?.data);

  // A move that ended has written to the history.
  const wasMoving = useRef(false);
  useEffect(() => {
    if (wasMoving.current && !move) void queryClient.invalidateQueries({ queryKey: getListChangeHistoryQueryKey(associationId) });
    wasMoving.current = !!move;
  }, [move, queryClient, associationId]);

  if (!move) return null;
  return (
    <div className={className}>
      <InlineAlert
        tone="neutral"
        title={(move.state === 'running' ? t.bannerRunning : t.bannerAttention)(move.files_copied, move.files_total)}
        action={
          // A hosted installation has no storage tab: the card shows the storage there.
          selfHosted ? (
            <Link className="underline" to="/o/$associationId/settings" params={{ associationId }} search={{ tab: 'storage' }}>
              {t.details}
            </Link>
          ) : (
            <Link className="underline" to="/o/$associationId/association" params={{ associationId }}>
              {t.details}
            </Link>
          )
        }
      >
        {t.viewOnly}
      </InlineAlert>
    </div>
  );
}

function FileList({ associationId, files, label }: { associationId: string; files: (UnreadableFile & { google_account_email?: string })[]; label: string }) {
  return (
    <ul aria-label={label} className="space-y-1 text-sm wrap-anywhere">
      {files.map((file) => (
        <li key={file.file_id} className="flex flex-wrap items-center gap-x-2">
          <span className="font-medium">{file.name}</span>
          <span className="text-muted-foreground">{[t.reason[file.reason], file.google_account_email].filter(Boolean).join(' · ')}</span>
          {file.document_id && (
            <Link className="underline" aria-label={t.openDocumentLabel(file.name)} to="/o/$associationId/documents/$documentId" params={{ associationId, documentId: file.document_id }}>
              {t.openDocument}
            </Link>
          )}
        </li>
      ))}
    </ul>
  );
}

// What the move is doing and what it left behind. The actions are for whoever may connect the storage (AC-69).
export function StorageMoveSection({
  associationId,
  connection,
  canManage,
  consent,
}: {
  associationId: string;
  connection: StorageConnection;
  canManage: boolean;
  // The link that starts the Google consent.
  consent: (label: string) => React.ReactNode;
}) {
  const id = useId();
  const queryClient = useQueryClient();
  const queryKey = getGetStorageConnectionQueryKey(associationId);
  const mutation = {
    onSuccess: async (response: { data: StorageConnection }) => {
      // A poll already on its way may be older than this answer.
      await queryClient.cancelQueries({ queryKey });
      queryClient.setQueryData(queryKey, response);
    },
    // A lost answer or a changed state: what is shown may be behind.
    onError: () => void queryClient.invalidateQueries({ queryKey }),
  };
  const start = useStartStorageMove({ mutation });
  const cancel = useCancelStorageMove({ mutation });
  const complete = useCompleteStorageMove({ mutation });
  const all = [start, cancel, complete];
  const reset = () => all.forEach((m) => m.reset());
  const busy = all.some((m) => m.isPending);

  const error = all.find((m) => m.error)?.error as ProblemError | undefined;
  const code = error?.info?.code;
  const changed = code === 'identity.storage_move_changed' || code === 'identity.storage_move_not_found';

  // The buttons without a window of their own.
  const inline = start.error ?? (connection.move?.state === 'proposed' ? cancel.error : null);
  const current = connection.google_account_email ?? '';
  const { move, left_files: left, moved_from_account_email: movedFrom } = connection;
  const leftThere = !!movedFrom && left.some((f) => f.google_account_email.toLowerCase() === movedFrom.toLowerCase());
  if (!move && !error && !movedFrom && left.length === 0) return null;

  const startMove = (m: StorageMove) => {
    reset();
    start.mutate({ associationId, data: { google_account_email: m.google_account_email } });
  };
  const cancelMove = () => {
    reset();
    cancel.mutate({ associationId });
  };
  const confirmCancel = (m: StorageMove) => (
    <ConfirmDelete
      action={t.cancel}
      title={t.cancelTitle}
      text={t.cancelText(current, m.google_account_email)}
      words={{ confirm: t.cancel, deleting: t.cancelling, cancel: t.keep }}
      pending={cancel.isPending}
      error={cancel.error}
      refusals={{ ...t.refusal, failed: t.failed }}
      onConfirm={cancelMove}
      onClose={reset}
    />
  );

  return (
    <div className="space-y-4">
      {changed && <InlineAlert title={t.changed} />}
      {!changed && error && (error.status === 401 || isNoAccessProblem(error)) && <RequestFallback error={error} onRetry={reset} />}
      {/* A refusal of a confirmed action is told inside its window. */}
      {!changed && inline && (
        <InlineAlert
          title={
            code === 'identity.association_disabled'
              ? uk.association.disabled(error?.info?.detail ?? '')
              : code === 'identity.storage_account_personal'
                ? uk.storage.personalAccount
                : (boardOnlyText(inline) ?? t.failed)
          }
        />
      )}

      {move && (
        <section aria-labelledby={id} className="space-y-3 rounded-lg border bg-card p-4">
          <h2 id={id} className="font-semibold">
            {move.state === 'proposed' ? t.proposedTitle : move.state === 'running' ? t.runningTitle : t.attentionTitle}
          </h2>
          <dl className="space-y-1 text-sm wrap-anywhere">
            {[
              [t.from, current],
              [t.to, move.google_account_email],
              ...(move.state === 'proposed' ? [[t.size, t.sizeOf(move.files_total, formatMegabytes(move.bytes_total))]] : []),
            ].map(([term, value]) => (
              <div key={term} className="flex flex-wrap gap-x-2">
                <dt className="text-muted-foreground">{term}</dt>
                <dd className="font-medium">{value}</dd>
              </div>
            ))}
          </dl>

          {move.state === 'proposed' ? (
            <p className="text-sm">{t.plan(current)}</p>
          ) : (
            <>
              <p id={`${id}-count`} className="text-sm font-medium">
                {t.progress(move.files_copied, move.files_total, formatMegabytes(move.bytes_copied), formatMegabytes(move.bytes_total))}
              </p>
              <progress
                className="block h-1.5 w-full appearance-none overflow-hidden rounded-full border-0 bg-muted [&::-moz-progress-bar]:rounded-full [&::-moz-progress-bar]:bg-primary [&::-webkit-progress-bar]:bg-muted [&::-webkit-progress-value]:rounded-full [&::-webkit-progress-value]:bg-primary" aria-label={t.progressLabel} aria-describedby={`${id}-count`} max={move.bytes_total || 1} value={move.bytes_copied} />
            </>
          )}

          {move.state === 'running' && (
            <>
              <p className="text-sm">{t.canClose}</p>
              {move.problem && (
                <InlineAlert
                  title={t.problem[move.problem](current, move.google_account_email)}
                  action={
                    canManage &&
                    (move.problem === 'source_access_lost' || move.problem === 'target_access_lost') &&
                    consent(t.reconnect(move.problem === 'source_access_lost' ? current : move.google_account_email))
                  }
                />
              )}
            </>
          )}

          {move.state === 'attention' && (
            <>
              <p className="text-sm">{t.unreadable}</p>
              <FileList associationId={associationId} files={move.unreadable_files} label={t.unreadableLabel} />
            </>
          )}

          {canManage && (
            <div className="flex flex-wrap items-center gap-2">
              {move.state === 'proposed' && (
                <>
                  <Button disabled={busy} onClick={() => startMove(move)}>
                    {start.isPending ? t.starting : t.start}
                  </Button>
                  <Button variant="outline" disabled={busy} onClick={cancelMove}>
                    {cancel.isPending ? t.cancelling : uk.confirmDelete.cancel}
                  </Button>
                  {consent(t.otherAccount)}
                </>
              )}
              {move.state === 'running' && confirmCancel(move)}
              {move.state === 'attention' && (
                <>
                  <Button disabled={busy} onClick={() => startMove(move)}>
                    {start.isPending ? t.starting : t.recheck}
                  </Button>
                  {/* Keyed by the account and the list: a window opened over others closes, so only what was seen is confirmed. */}
                  <ConfirmDelete
                    key={[move.google_account_email, ...move.unreadable_files.map((f) => f.file_id)].join()}
                    action={t.finish}
                    title={t.finishTitle}
                    text={t.finishText(move.unreadable_files.length, current, move.google_account_email)}
                    words={{ confirm: t.finish, deleting: t.finishing }}
                    pending={complete.isPending}
                    error={complete.error}
                    refusals={{ ...t.refusal, failed: t.failed }}
                    onConfirm={() =>
                      complete.mutate({ associationId, data: { google_account_email: move.google_account_email, file_ids: move.unreadable_files.map((f) => f.file_id) } })
                    }
                    onClose={reset}
                  />
                  {confirmCancel(move)}
                </>
              )}
            </div>
          )}
        </section>
      )}

      {/* Not during another move: it may go back to that account, and its folder would then hold the new copies. */}
      {movedFrom && !move && <p className="text-sm wrap-anywhere">{leftThere ? t.movedKeep(movedFrom) : t.moved(movedFrom)}</p>}
      {left.length > 0 && (
        <div className="space-y-2">
          <h2 className="font-semibold">{t.leftTitle}</h2>
          <p className="text-sm">{t.leftText}</p>
          <FileList associationId={associationId} files={left} label={t.leftTitle} />
        </div>
      )}
    </div>
  );
}
