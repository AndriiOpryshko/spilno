import { createFileRoute, Link, Navigate, Outlet, retainSearchParams } from '@tanstack/react-router';

import { useGetSession, useListApplicationsForReview } from '@/api/gen/endpoints/identity/identity';
import { isNoAccessProblem } from '@/features/identity/shell/entry';
import { PageSkeleton, RequestFallback } from '@/features/identity/shell/request-fallback';
import { linkClass, SettingsShell, validateFrom } from '@/features/identity/shell/settings-shell';
import { uk } from '@/i18n/uk';

export const Route = createFileRoute('/operator')({
  validateSearch: validateFrom,
  search: { middlewares: [retainSearchParams(['from'])] },
  component: OperatorLayout,
});

const activeProps = { className: 'bg-accent font-medium' };

// The one guard for the оператор's section: it only routes. The server still refuses with
// `identity.not_operator`, and that answer sends even a session marked оператор to /no-access.
function OperatorLayout() {
  const { from } = Route.useSearch();
  const session = useGetSession({ query: { retry: false } });
  const isOperator = session.data?.data.hosted !== false && session.data?.data.is_operator === true;
  // The same read as the queue page, so the page shares the answer.
  const queue = useListApplicationsForReview(undefined, { query: { enabled: isOperator, retry: false } });

  if (session.isError) return <RequestFallback error={session.error} onRetry={() => void session.refetch()} />;
  if (!session.data) return null;
  if (!isOperator || isNoAccessProblem(queue.error)) return <Navigate to="/no-access" replace />;

  return (
    <SettingsShell associationId={from}>
      {queue.isPending ? (
        <PageSkeleton />
      ) : (
        <>
          <nav aria-label={uk.operator.sectionNav} className="mb-4 flex gap-1 text-sm">
            <Link to="/operator/applications" className={linkClass} activeProps={activeProps}>
              {uk.operator.navApplications}
            </Link>
            <Link to="/operator/associations" className={linkClass} activeProps={activeProps}>
              {uk.operator.navAssociations}
            </Link>
          </nav>
          <Outlet />
        </>
      )}
    </SettingsShell>
  );
}
