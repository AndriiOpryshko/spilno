import { Link, useRouterState } from '@tanstack/react-router';

import { useGetSession } from '@/api/gen/endpoints/identity/identity';
import { BrandMark } from '@/components/app-shell';
import { uk } from '@/i18n/uk';

import { SignOutButton } from './sign-out-button';

const linkClass = 'rounded-md px-3 py-2 hover:bg-accent';
const activeProps = { className: 'bg-accent font-medium' };

// The association pages have their own sidebar; the others are public or in the middle of a redirect.
export function hasSiteHeader(pathname: string): boolean {
  return !['/o', '/sign-in', '/status', '/storage'].some((p) => pathname === p || pathname.startsWith(`${p}/`));
}

// Where «Назад» leads: the list a record belongs to, not the browser history, so it also works on a pasted address.
export function parentOf(pathname: string): '/applications' | '/operator/applications' | undefined {
  if (/^\/applications\/[^/]+/.test(pathname)) return '/applications';
  if (/^\/operator\/applications\/[^/]+/.test(pathname)) return '/operator/applications';
  return undefined;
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
  const parent = parentOf(pathname);
  return (
    <header className="flex flex-wrap items-center gap-1 border-b bg-card px-4 py-2 text-sm">
      <BrandMark className="mr-2" />
      {/* The entry page is itself the list of these links. */}
      {pathname !== '/' && (
        <nav aria-label={uk.shell.siteNav} className="flex flex-wrap items-center gap-1">
          {parent && (
            <Link to={parent} className={linkClass}>
              <span aria-hidden>← </span>
              {uk.shell.back}
            </Link>
          )}
          <Link to="/" className={linkClass}>
            {uk.shell.home}
          </Link>
          <Link to="/applications" className={linkClass} activeProps={activeProps}>
            {uk.applications.filing.linkOpen}
          </Link>
          {session.data.data.is_operator && (
            <Link to="/operator" className={linkClass} activeProps={activeProps}>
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
