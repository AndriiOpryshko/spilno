import { Link, useRouterState } from '@tanstack/react-router';

import { useGetSession } from '@/api/gen/endpoints/identity/identity';
import { BrandMark } from '@/components/app-shell';
import { uk } from '@/i18n/uk';

import { linkClass } from './settings-shell';
import { SignOutButton } from './sign-out-button';

// These have the sidebar or the settings frame, or are public or in the middle of a redirect.
export function hasSiteHeader(pathname: string): boolean {
  return !['/o', '/applications', '/operator', '/sign-in', '/status', '/storage'].some((p) => pathname === p || pathname.startsWith(`${p}/`));
}

// The navigation of a signed-in person outside an association.
export function SiteHeader() {
  const pathname = useRouterState({ select: (state) => state.location.pathname });
  if (!hasSiteHeader(pathname)) return null;
  return <Header pathname={pathname} />;
}

function Header({ pathname }: { pathname: string }) {
  const session = useGetSession({ query: { retry: false } });
  if (!session.data) return null;
  return (
    <header className="flex flex-wrap items-center gap-1 border-b bg-card px-4 py-2 text-sm">
      <BrandMark className="mr-2" />
      {/* The entry page is itself the list of these links. */}
      {pathname !== '/' && (
        <nav aria-label={uk.shell.siteNav} className="flex flex-wrap items-center gap-1">
          <Link to="/" className={linkClass}>
            {uk.shell.home}
          </Link>
          {session.data.data.hosted !== false && (
            <Link to="/applications" className={linkClass}>
              {uk.applications.filing.linkOpen}
            </Link>
          )}
          {session.data.data.hosted !== false && session.data.data.is_operator && (
            <Link to="/operator" className={linkClass}>
              {uk.operator.entry}
            </Link>
          )}
        </nav>
      )}
      <div className="ml-auto">
        <SignOutButton className="hover:bg-accent" />
      </div>
    </header>
  );
}
