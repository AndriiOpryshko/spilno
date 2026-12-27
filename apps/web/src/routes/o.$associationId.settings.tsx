import { createFileRoute } from '@tanstack/react-router';

import { SettingsForm } from '@/features/governance/settings/settings-form';
import { uk } from '@/i18n/uk';

export const Route = createFileRoute('/o/$associationId/settings')({
  component: SettingsPage,
});

function SettingsPage() {
  const { associationId } = Route.useParams();

  return (
    <div className="space-y-6">
      <header className="space-y-1">
        <h1 className="text-2xl font-semibold">{uk.settings.title}</h1>
        <p className="text-sm text-muted-foreground">{uk.settings.intro}</p>
      </header>
      <SettingsForm key={associationId} associationId={associationId} />
    </div>
  );
}
