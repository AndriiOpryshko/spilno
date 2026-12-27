import { createFileRoute, Navigate, useRouterState } from '@tanstack/react-router';

import { useGetSession } from '@/api/gen/endpoints/identity/identity';
import { AssociationPicker } from '@/features/identity/shell/association-picker';
import { resolveEntry } from '@/features/identity/shell/entry';
import { NotOpenedPage } from '@/features/identity/shell/not-opened-page';
import { PageSkeleton, RequestFallback } from '@/features/identity/shell/request-fallback';
import { useAllMemberships } from '@/features/identity/shell/use-all-memberships';

export const Route = createFileRoute('/')({
  // Set by the retired /cases addresses, which name no association: land on «Документи», not «Протоколи».
  validateSearch: (search: Record<string, unknown>): { to?: 'documents' } => ({ to: search.to === 'documents' ? 'documents' : undefined }),
  component: EntryRoute,
});

// The router keeps this page mounted while the next one loads. Unmounting it as soon as the address changes makes
// a return to `/` in that moment read and decide again, instead of staying on a page that has already redirected.
function EntryRoute() {
  const here = useRouterState({ select: (state) => state.location.pathname === '/' });
  return here ? <EntryPage /> : <PageSkeleton />;
}

function EntryPage() {
  const { to } = Route.useSearch();
  const session = useGetSession({ query: { retry: false } });
  const memberships = useAllMemberships({ enabled: session.isSuccess });

  if (session.isError) return <RequestFallback error={session.error} onRetry={() => void session.refetch()} />;
  if (memberships.isError) return <RequestFallback error={memberships.error} onRetry={() => void memberships.refetch()} />;
  if (!session.data || !memberships.data) return <PageSkeleton />;

  const principal = session.data.data;
  const items = memberships.data.data.items;
  const entry = resolveEntry({ session: principal, memberships: items });
  switch (entry.kind) {
    case 'sign-in':
      return <Navigate to="/sign-in" replace />;
    case 'applications':
      // An empty cached list may be older than an approval; leaving now would also cancel its refresh.
      if (memberships.isFetching) return <PageSkeleton />;
      return <Navigate to="/applications" replace />;
    case 'no-access':
      if (memberships.isFetching) return <PageSkeleton />;
      return <Navigate to="/no-access" replace />;
    case 'not-opened':
      return <NotOpenedPage />;
    case 'association':
      return <Navigate to={to ? '/o/$associationId/documents' : '/o/$associationId/protocols'} params={{ associationId: entry.associationId }} replace />;
    case 'picker':
      return <AssociationPicker to={to} memberships={items} isOperator={principal.is_operator} />;
  }
}
