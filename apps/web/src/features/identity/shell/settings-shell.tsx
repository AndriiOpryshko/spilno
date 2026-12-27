import { Link, useRouterState } from '@tanstack/react-router';
import { cn } from 'cn';

import { useGetSession } from '@/api/gen/endpoints/identity/identity';
import { BrandMark } from '@/components/app-shell';
import { uk } from '@/i18n/uk';

import { SignOutButton } from './sign-out-button';
import { ViewOnlyNote } from './view-only-note';
import { useAllMemberships } from './use-all-memberships';

// `from` is the association the person came from: it lives in the address, not the session (AC-04d).
// The key is left out when absent: an `undefined` one would stop `retainSearchParams` from copying it.
export function validateFrom(search: Record<string, unknown>): { from?: string } {
  return typeof search.from === 'string' ? { from: search.from } : {};
}

export const linkClass = 'rounded-md px-3 py-2 hover:bg-accent';

const tab = (current: boolean) => ({
  className: cn(linkClass, current && 'bg-accent font-medium'),
  'aria-current': current ? ('page' as const) : undefined,
});

export function BackLink({ to }: { to: '/applications' | '/operator/applications' }) {
  return (
    <Link to={to} activeOptions={{ exact: true }} className={cn(linkClass, 'mb-4 -ml-3 inline-block text-sm')}>
      <span aria-hidden>← </span>
      {uk.shell.back}
    </Link>
  );
}

// The frame of the settings area. Its own reads only add links: a failed or pending one blocks nothing.
// `children` keeps its place in the tree, so what was typed survives the session arriving.
export function SettingsShell({ associationId, children }: { associationId?: string; children: React.ReactNode }) {
  // The layouts have just read the session: a second read that failed would replace the page.
  const session = useGetSession({ query: { retry: false, refetchOnMount: false } });
  const memberships = useAllMemberships({ enabled: session.isSuccess });
  const { pathname, search } = useRouterState({ select: (state) => state.location });

  const items = memberships.data?.data.items ?? [];
  const mine = items.find((m) => m.association_id === associationId);
  const settingsId = mine?.association_id ?? (items.length === 1 ? items[0]?.association_id : undefined);

  const connection = pathname === '/applications/new' && (search as { kind?: string }).kind !== 'transfer';
  const applications = /^\/applications(\/|$)/.test(pathname) && !connection;

  return (
    <>
      {session.data && (
        <>
          <header className="flex flex-wrap items-center gap-x-2 gap-y-1 border-b bg-card px-4 py-2 text-sm">
            <BrandMark />
            {mine ? (
              <Link to="/o/$associationId/protocols" params={{ associationId: mine.association_id }} className={linkClass}>
                <span aria-hidden>← </span>
                {uk.shell.toProtocols}
              </Link>
            ) : (
              <Link to="/" className={linkClass}>
                <span aria-hidden>← </span>
                {uk.shell.home}
              </Link>
            )}
            <p className="font-semibold">{uk.nav.settings}</p>
            {mine && <p className="min-w-0 truncate text-muted-foreground">{mine.association_name}</p>}
            <div className="ml-auto flex items-center gap-2">
              {mine && <ViewOnlyNote associationId={mine.association_id} />}
              <SignOutButton className="hover:bg-accent" />
            </div>
          </header>
          <nav aria-label={uk.shell.settingsTabs} className="mx-auto flex w-full max-w-2xl flex-wrap gap-1 px-4 pt-4 text-sm">
            {settingsId && (
              <Link to="/o/$associationId/settings" params={{ associationId: settingsId }} {...tab(pathname.startsWith('/o/'))}>
                {session.data.data.hosted === false ? uk.nav.settings : uk.settings.title}
              </Link>
            )}
            {session.data.data.hosted !== false && (
              <>
                <Link to="/applications" search={{ from: associationId }} activeOptions={{ exact: true }} {...tab(applications)}>
                  {uk.applications.filing.linkOpen}
                </Link>
                <Link to="/applications/new" search={{ kind: 'connection', from: associationId }} {...tab(connection)}>
                  {uk.applications.filing.connectionTitle}
                </Link>
              </>
            )}
            {session.data.data.hosted !== false && session.data.data.is_operator && (
              <Link to="/operator" search={{ from: associationId }} {...tab(/^\/operator(\/|$)/.test(pathname))}>
                {uk.operator.entry}
              </Link>
            )}
          </nav>
        </>
      )}
      <main className="mx-auto w-full max-w-2xl px-4 py-8 [&_h1]:text-2xl [&>form]:m-0 [&>form]:max-w-none [&>form]:p-0 [&>section]:m-0 [&>section]:max-w-none">{children}</main>
    </>
  );
}
