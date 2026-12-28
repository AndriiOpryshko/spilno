import { Link, useRouterState } from '@tanstack/react-router';
import { cn } from 'cn';
import { Settings } from 'lucide-react';
import { useState } from 'react';

import { uk } from '@/i18n/uk';

const shortcut = /Mac|iPhone|iPad/.test(navigator.userAgent) ? '⌘K' : 'Ctrl K';

export function BrandMark({ className }: { className?: string }) {
  return (
    <span className={cn('inline-flex size-7 shrink-0 items-center justify-center rounded-md bg-linear-135 from-brand-from via-brand-via via-30% to-brand-to text-base font-bold text-white', className)}>
      с
    </span>
  );
}

interface NavProps {
  associationId: string;
  associationName: string;
  // The sign-out button; the shell itself makes no requests.
  account?: React.ReactNode;
  // Opens «Пошук і команди»; without it the shell offers no search.
  onSearch?: () => void;
}

const activeNav = 'bg-sidebar-accent font-medium !opacity-100';

function NavLinks({ associationId }: NavProps) {
  // A signed protocol keeps its own address, and belongs to «Протоколи».
  const signed = useRouterState({ select: (state) => state.location.pathname.startsWith(`/o/${associationId}/registry/`) });
  return (
    <>
      <Link to="/o/$associationId/protocols" params={{ associationId }} className={cn('flex items-center justify-between rounded-md px-3 py-2 opacity-75 hover:bg-sidebar-accent', signed && activeNav)} activeProps={{ className: activeNav }}>
        {uk.nav.protocols}
      </Link>
      <Link to="/o/$associationId/documents" params={{ associationId }} className="flex items-center justify-between rounded-md px-3 py-2 opacity-75 hover:bg-sidebar-accent" activeProps={{ className: 'bg-sidebar-accent font-medium !opacity-100' }}>
        {uk.nav.documents}
      </Link>
      <Link to="/o/$associationId/association" params={{ associationId }} className="flex items-center justify-between rounded-md px-3 py-2 opacity-75 hover:bg-sidebar-accent" activeProps={{ className: 'bg-sidebar-accent font-medium !opacity-100' }}>
        {uk.nav.association}
      </Link>
      <Link to="/o/$associationId/roster" params={{ associationId }} className="flex items-center justify-between rounded-md px-3 py-2 opacity-75 hover:bg-sidebar-accent" activeProps={{ className: 'bg-sidebar-accent font-medium !opacity-100' }}>
        {uk.nav.roster}
      </Link>
    </>
  );
}

// Everything that is not daily work sits behind this one link (the settings area).
function SettingsLink({ associationId }: NavProps) {
  return (
    <Link to="/o/$associationId/settings" params={{ associationId }} className="flex items-center gap-2 rounded-md px-3 py-2 opacity-75 hover:bg-sidebar-accent">
      <Settings aria-hidden className="size-4" />
      {uk.nav.settings}
    </Link>
  );
}

// Desktop navigation (Sidebar in Figma). Hidden below lg, where MobileMenu takes over.
export function Sidebar(props: NavProps) {
  return (
    <aside className="sticky top-0 hidden h-svh w-60 shrink-0 flex-col gap-1 overflow-y-auto bg-sidebar px-3 py-4 text-sidebar-foreground lg:flex">
      <Link to="/" title={uk.shell.home} className="flex items-center gap-3 rounded-md p-2 hover:bg-sidebar-accent">
        <BrandMark />
        <div className="min-w-0">
          <p className="text-sm font-semibold">{uk.app.name}</p>
          <p className="truncate text-[11px] opacity-65">{props.associationName}</p>
        </div>
      </Link>
      {props.onSearch && (
        <button type="button" onClick={props.onSearch} className="flex items-center justify-between rounded-md bg-sidebar-accent px-3 py-2 text-[13px] opacity-75 hover:opacity-100">
          <span>{uk.app.search}</span>
          <span aria-hidden className="text-[11px] font-medium">
            {shortcut}
          </span>
        </button>
      )}
      <nav className="mt-3 flex flex-col gap-1 text-[13px]">
        <NavLinks {...props} />
      </nav>
      <div className="mt-auto flex flex-col pt-3 text-[13px]">
        <SettingsLink {...props} />
        {props.account}
      </div>
    </aside>
  );
}

// The same links below lg. They are rendered only while the menu is open.
function MobileMenu(props: NavProps) {
  const [open, setOpen] = useState(false);
  return (
    <div className="bg-sidebar text-sidebar-foreground lg:hidden">
      <div className="flex justify-end gap-2 px-4 py-2">
        {props.onSearch && (
          <button type="button" onClick={props.onSearch} className="rounded-md bg-sidebar-accent px-3 py-2 text-[13px]">
            {uk.app.search}
          </button>
        )}
        <button type="button" aria-expanded={open} onClick={() => setOpen(!open)} className="rounded-md bg-sidebar-accent px-3 py-2 text-[13px]">
          {uk.shell.menu}
        </button>
      </div>
      {open && (
        <nav
          className="flex flex-col gap-1 px-3 text-[13px]"
          // A chosen link closes the menu.
          onClick={(event) => (event.target as Element).closest('a') && setOpen(false)}
        >
          <Link to="/" activeOptions={{ exact: true }} className="rounded-md px-3 py-2 opacity-75 hover:bg-sidebar-accent">
            {uk.shell.home}
          </Link>
          <NavLinks {...props} />
          <SettingsLink {...props} />
        </nav>
      )}
      {/* Closing the menu hides the button only: a failed sign-out still shows its alert. */}
      {props.account && <div className={cn('px-3 text-[13px]', open ? 'pb-3' : '[&>button]:hidden [&>[data-slot=view-only]]:hidden')}>{props.account}</div>}
    </div>
  );
}

// The association layout (T68): the sidebar, then the page under the notice of a вимкнене ОСББ, when there is one.
export function AssociationShell({ notice, children, ...sidebar }: React.ComponentProps<typeof Sidebar> & { notice?: React.ReactNode; children: React.ReactNode }) {
  return (
    <div className="flex min-h-svh">
      <Sidebar {...sidebar} />
      <main className="min-w-0 flex-1">
        <MobileMenu {...sidebar} />
        {notice && <div className="px-4 pt-4 lg:px-8">{notice}</div>}
        {children}
      </main>
    </div>
  );
}

export function TopBar({ crumbs, end, associationName }: { crumbs: { label: string; to?: string; search?: Record<string, string> }[]; end?: React.ReactNode; associationName?: string }) {
  return (
    <div className="flex items-center gap-2 border-b bg-card px-4 py-3 text-[13px] lg:px-8">
      <BrandMark className="lg:hidden" />
      <nav aria-label="Breadcrumbs" className="flex min-w-0 flex-1 items-center gap-2">
        {crumbs.map((c, i) => {
          const last = i === crumbs.length - 1;
          // Mobile keeps the first and the last crumb only.
          const middle = i > 0 && !last;
          return (
            <span key={c.label} className={cn('flex min-w-0 items-center gap-2', middle && 'max-lg:hidden')}>
              {i > 0 && <span className="text-muted-foreground">/</span>}
              {c.to && !last ? (
                <Link to={c.to} search={c.search} className="truncate text-muted-foreground hover:text-foreground">
                  {c.label}
                </Link>
              ) : (
                <span className={cn('truncate', last ? 'font-medium' : 'text-muted-foreground')}>{c.label}</span>
              )}
            </span>
          );
        })}
      </nav>
      {associationName && <span className="truncate text-[13px] text-muted-foreground lg:hidden">{associationName}</span>}
      {end}
    </div>
  );
}
