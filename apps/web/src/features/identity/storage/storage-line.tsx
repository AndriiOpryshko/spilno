import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate } from '@tanstack/react-router';
import { useEffect, useRef } from 'react';

import { completeStorageConnection, getGetSessionQueryOptions, getGetStorageConnectionQueryKey, getStartStorageConnectionUrl, useGetStorageConnection } from '@/api/gen/endpoints/identity/identity';
import { InfoHint } from '@/components/ui/info-hint';
import { Skeleton } from '@/components/ui/skeleton';
import { InlineAlert } from '@/features/governance/inline-alert';
import { isNoAccessProblem } from '@/features/identity/shell/entry';
import { useAllMemberships } from '@/features/identity/shell/use-all-memberships';
import { boardOnlyText, useRights } from '@/features/identity/shell/use-rights';
import { RequestFallback } from '@/features/identity/shell/request-fallback';
import { uk } from '@/i18n/uk';

import { movingOf, refused, StorageMoveSection } from './storage-move';

export const storageFlowKey = 'storage-flow-association-id';
// Set when the consent was started on the settings page; without it the way back is the card.
const storageFromSettingsKey = 'storage-flow-from-settings';
const startedOnSettings = () => sessionStorage.getItem(storageFromSettingsKey) !== null;

const storageTab = (associationId: string) => ({ to: '/o/$associationId/settings', params: { associationId }, search: { tab: 'storage' } }) as const;

const wayBack = (associationId: string) =>
  startedOnSettings()
    ? storageTab(associationId)
    : ({ to: '/o/$associationId/association', params: { associationId } } as const);

function BackToStart({ associationId, label }: { associationId: string; label?: string }) {
  return (
    <Link className="underline" {...wayBack(associationId)}>
      {label ?? (startedOnSettings() ? uk.storage.callbackToSettings : uk.storage.callbackToCard)}
    </Link>
  );
}

export function StorageLine({ associationId, fromSettings }: { associationId: string; fromSettings?: boolean }) {
  const connection = useGetStorageConnection(associationId);
  const { canManage, selfHosted } = useRights(associationId);
  // A passing failure of a poll keeps the section and its open window on the last answer.
  if (connection.isError && (!connection.data || refused(connection.error))) {
    const { status, info } = connection.error as { status?: number; info?: { code?: string } };
    // The layout owns the suspended notice of a вимкнене ОСББ.
    if (status === 403 && info?.code === 'identity.association_disabled') return null;
    // No Google on this server: reading again cannot help.
    if (status === 501) return <p>{uk.storage.unavailable}</p>;
    return <RequestFallback error={connection.error} onRetry={() => void connection.refetch()} />;
  }
  if (!connection.data) return <Skeleton className="h-5 w-48" />;
  const { connected, google_account_email: email, move, left_files: left, moved_from_account_email: movedFrom } = connection.data.data;
  // A hosted installation has no storage tab, so its card shows everything.
  const full = fromSettings || !selfHosted;
  const remember = () => {
    sessionStorage.setItem(storageFlowKey, associationId);
    if (fromSettings) sessionStorage.setItem(storageFromSettingsKey, '1');
    else sessionStorage.removeItem(storageFromSettingsKey);
  };
  const start = (label: string) => (
    <a className="underline" href={getStartStorageConnectionUrl(associationId)} onClick={remember}>
      {label}
    </a>
  );
  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center gap-x-2">
        {connected ? (
          <>
            <p>{uk.storage.line(email ?? '')}</p>
            {/* While a move is proposed or runs, its own links say which account to consent. */}
            {selfHosted && canManage && !move && start(uk.storage.reconnectOrChange)}
          </>
        ) : (
          <>
            <p>{uk.storage.lineNotConnected}</p>
            {canManage && start(uk.storage.connect)}
          </>
        )}
        <InfoHint>{selfHosted ? uk.storage.reconnectHint : uk.storage.hint}</InfoHint>
      </div>
      {full ? (
        <StorageMoveSection associationId={associationId} connection={connection.data.data} canManage={canManage} consent={start} />
      ) : (
        (move || movedFrom || left?.length > 0) && (
          <Link className="underline" to="/o/$associationId/settings" params={{ associationId }} search={{ tab: 'storage' }}>
            {movingOf(connection.data.data) ? uk.storage.move.details : move ? uk.storage.move.proposedLink(move.google_account_email) : uk.storage.move.historyLink}
          </Link>
        )
      )}
    </div>
  );
}

export function StorageCallback({ associationId, code, state }: { associationId: string; code: string; state: string }) {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const sent = useRef(false);
  const complete = useMutation({
    mutationFn: () => completeStorageConnection(associationId, { code, state }),
    onSuccess: async (response) => {
      await queryClient.invalidateQueries({ queryKey: getGetStorageConnectionQueryKey(associationId) });
      // A proposal waits for a decision in the settings, wherever the consent started (AC-60).
      const session = response.data.move?.state === 'proposed' ? await queryClient.ensureQueryData(getGetSessionQueryOptions()).catch(() => undefined) : undefined;
      await navigate(session?.data.hosted === false ? storageTab(associationId) : wayBack(associationId));
    },
  });
  const { mutate } = complete;
  useEffect(() => {
    if (sent.current) return;
    sent.current = true;
    mutate();
  }, [mutate]);

  if (!complete.isError) return <Skeleton className="m-8 h-24 max-w-md" />;
  const { status, info } = complete.error as { status?: number; info?: { code?: string } };
  const boardOnly = boardOnlyText(complete.error);
  if (boardOnly) return <InlineAlert title={boardOnly} />;
  if (info?.code === 'identity.storage_move_running') {
    return (
      <div className="mx-auto max-w-2xl px-4 py-8">
        <InlineAlert title={uk.storage.move.running} action={<BackToStart associationId={associationId} />} />
      </div>
    );
  }
  if (info?.code !== 'identity.storage_account_personal') {
    // A refusal of the request itself (a bad or replayed state, a refused code, a вимкнене ОСББ): the code is
    // single-use, so reading it again cannot help; the way out is to start over from the card.
    const refused = status !== undefined && status >= 400 && status < 500 && status !== 401 && !isNoAccessProblem(complete.error);
    if (!refused) return <RequestFallback error={complete.error} onRetry={() => mutate()} />;
    return (
      <div className="mx-auto max-w-2xl px-4 py-8">
        <InlineAlert
          title={startedOnSettings() ? uk.storage.callbackNotCompletedSettings : uk.storage.callbackNotCompleted}
          action={<BackToStart associationId={associationId} />}
        />
      </div>
    );
  }
  return (
    <div className="mx-auto max-w-2xl space-y-4 px-4 py-8">
      <InlineAlert title={uk.storage.personalAccount} />
      <StorageLine associationId={associationId} fromSettings={startedOnSettings()} />
      {startedOnSettings() && <BackToStart associationId={associationId} />}
    </div>
  );
}

// The consent page was opened without what it needs to finish: say so and point the way back.
export function StorageCallbackLost({ associationId }: { associationId: string | null }) {
  return (
    <div className="mx-auto max-w-2xl px-4 py-8">
      <InlineAlert
        title={uk.storage.callbackLost}
        action={
          associationId ? (
            <BackToStart associationId={associationId} label={uk.storage.callbackBack} />
          ) : (
            <CardLinks />
          )
        }
      />
    </div>
  );
}

// Without the association id, the way back is the card of each association the person belongs to.
function CardLinks() {
  const memberships = useAllMemberships();
  if (memberships.isPending) return null;
  const items = memberships.data?.data.items ?? [];
  if (items.length === 0) {
    return (
      <Link className="underline" to="/">
        {uk.storage.callbackBack}
      </Link>
    );
  }
  return (
    <span className="flex flex-col gap-1">
      <span>{uk.storage.callbackPickCard}</span>
      {items.map((m) => (
        <Link key={m.association_id} className="underline" to="/o/$associationId/association" params={{ associationId: m.association_id }}>
          {m.association_name}
        </Link>
      ))}
    </span>
  );
}
