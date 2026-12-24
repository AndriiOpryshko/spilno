import { createFileRoute } from '@tanstack/react-router';

import { TopBar } from '@/components/app-shell';
import { SettingsForm } from '@/features/governance/settings/settings-form';
import { useAllMemberships } from '@/features/identity/shell/use-all-memberships';
import { uk } from '@/i18n/uk';

export const Route = createFileRoute('/o/$associationId/settings')({
  component: SettingsPage,
});

function SettingsPage() {
  const { associationId } = Route.useParams();
  // The layout already loaded the roster; this reads the same cache entry.
  const { data: memberships } = useAllMemberships({ refetchOnMount: false });
  const associationName = memberships?.data.items.find((m) => m.association_id === associationId)?.association_name;

  return (
    <>
      <TopBar crumbs={[{ label: uk.nav.settings }]} associationName={associationName} />
      <div className="max-w-2xl space-y-6 px-4 py-6 lg:px-8 lg:py-8">
        <header className="space-y-1">
          <h1 className="text-[26px] font-semibold lg:text-[28px]">{uk.settings.title}</h1>
          <p className="text-sm text-muted-foreground">{uk.settings.intro}</p>
        </header>
        <SettingsForm key={associationId} associationId={associationId} />
      </div>
    </>
  );
}
