import { createFileRoute, Outlet, retainSearchParams } from '@tanstack/react-router';

import { SettingsShell, validateFrom } from '@/features/identity/shell/settings-shell';

export const Route = createFileRoute('/applications')({
  validateSearch: validateFrom,
  search: { middlewares: [retainSearchParams(['from'])] },
  component: ApplicationsLayout,
});

function ApplicationsLayout() {
  const { from } = Route.useSearch();
  return (
    <SettingsShell associationId={from}>
      <Outlet />
    </SettingsShell>
  );
}
