import { useQueryClient } from '@tanstack/react-query';
import { createFileRoute, Navigate, Outlet, useMatch, useRouterState } from '@tanstack/react-router';
import { useEffect, useRef, useState } from 'react';

import { useListProtocols } from '@/api/gen/endpoints/governance/governance';
import { getGetStorageConnectionQueryKey, useGetAssociationCard, useGetSession } from '@/api/gen/endpoints/identity/identity';
import { AssociationShell } from '@/components/app-shell';
import { CommandSearch } from '@/features/governance/command-search';
import { SuspendedNotice } from '@/features/identity/association/suspended-notice';
import { isNoAccessProblem } from '@/features/identity/shell/entry';
import { PageSkeleton, RequestFallback } from '@/features/identity/shell/request-fallback';
import { SettingsShell } from '@/features/identity/shell/settings-shell';
import { SignOutButton } from '@/features/identity/shell/sign-out-button';
import { useAllMemberships } from '@/features/identity/shell/use-all-memberships';
import { ViewOnlyNote } from '@/features/identity/shell/view-only-note';
import { StorageMoveBanner } from '@/features/identity/storage/storage-move';

export const Route = createFileRoute('/o/$associationId')({
  component: AssociationLayout,
});

function AssociationLayout() {
  const { associationId } = Route.useParams();
  const inSettings = useMatch({ from: '/o/$associationId/settings', shouldThrow: false }) !== undefined;
  const [searching, setSearching] = useState(false);
  const session = useGetSession({ query: { retry: false } });
  const memberships = useAllMemberships({ enabled: session.isSuccess });
  // Asked for access only: a refusal here sends the person away from every page of the association.
  const protocols = useListProtocols(associationId, { limit: 1 }, { query: { enabled: session.isSuccess, retry: false } });

  // A вимкнене ОСББ refuses its scoped reads with the reason in the problem detail (ADR-0007);
  // the membership carries the state only, so the reason comes from the card read.
  const disabled = memberships.data?.data.items.find((m) => m.association_id === associationId)?.association_state === 'disabled';
  const card = useGetAssociationCard(associationId, { query: { enabled: disabled, retry: false } });
  const reason = (card.error as { info?: { detail?: string } } | null)?.info?.detail ?? '';

  // Every navigation inside the association re-reads the roster, so a person removed
  // by a decision made elsewhere is refused on the next action (AC-19).
  const pathname = useRouterState({ select: (state) => state.location.pathname });
  const lastPath = useRef(pathname);
  const refetchMemberships = memberships.refetch;
  const queryClient = useQueryClient();
  useEffect(() => {
    if (lastPath.current === pathname) return;
    lastPath.current = pathname;
    void refetchMemberships();
    // A move of the storage started by somebody else is noticed on the next page.
    void queryClient.invalidateQueries({ queryKey: getGetStorageConnectionQueryKey(associationId) });
  }, [pathname, refetchMemberships, queryClient, associationId]);

  if (isNoAccessProblem(memberships.error) || isNoAccessProblem(protocols.error)) return <Navigate to="/no-access" replace />;
  if (session.isError) return <RequestFallback error={session.error} onRetry={() => void session.refetch()} />;
  if (memberships.isError && !memberships.data) return <RequestFallback error={memberships.error} onRetry={() => void memberships.refetch()} />;
  if (!session.data || !memberships.data) return <PageSkeleton />;

  const membership = memberships.data.data.items.find((m) => m.association_id === associationId);
  // Not on this roster: the same page as for a missing association, nothing is read.
  // A cached list may be older than an approval, so its refresh is awaited first.
  if (!membership) return memberships.isFetching ? <PageSkeleton /> : <Navigate to="/no-access" replace />;

  const notice = disabled && !card.isPending && !card.isFetching ? <SuspendedNotice reason={reason} /> : undefined;

  if (inSettings) {
    return (
      <SettingsShell associationId={associationId}>
        {notice && <div className="mb-4">{notice}</div>}
        <StorageMoveBanner associationId={associationId} className="mb-4" />
        <Outlet />
      </SettingsShell>
    );
  }

  return (
    <AssociationShell associationId={associationId} associationName={membership.association_name} notice={notice} onSearch={() => setSearching(true)} account={
      <>
        <ViewOnlyNote associationId={associationId} className="px-3 py-1" />
        <SignOutButton className="w-full text-[13px] opacity-75 hover:bg-sidebar-accent" />
      </>
    }>
      <CommandSearch associationId={associationId} open={searching} onOpenChange={setSearching} />
      <StorageMoveBanner associationId={associationId} className="px-4 py-4 lg:px-8" />
      <Outlet />
    </AssociationShell>
  );
}
