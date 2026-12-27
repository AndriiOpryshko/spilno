import { createFileRoute, Navigate, Outlet, retainSearchParams, useRouterState } from '@tanstack/react-router';

import { useGetSession } from '@/api/gen/endpoints/identity/identity';
import { PageSkeleton } from '@/features/identity/shell/request-fallback';
import { SettingsShell, validateFrom } from '@/features/identity/shell/settings-shell';

export const Route = createFileRoute('/applications')({
  validateSearch: validateFrom,
  search: { middlewares: [retainSearchParams(['from'])] },
  component: ApplicationsLayout,
});

function ApplicationsLayout() {
  const { from } = Route.useSearch();
  const session = useGetSession({ query: { retry: false } });
  const pathname = useRouterState({ select: (state) => state.location.pathname });
  // The pages below read the API of the заявки, which an installation of one association does not have. The form
  // reads nothing when it opens, so it need not wait for the session and keeps what was typed.
  if (session.isPending && pathname !== '/applications/new') return <PageSkeleton />;
  if (session.data?.data.hosted === false) return <Navigate to="/no-access" replace />;
  return (
    <SettingsShell associationId={from}>
      <Outlet />
    </SettingsShell>
  );
}
