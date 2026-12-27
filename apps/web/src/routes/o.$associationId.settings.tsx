import { createFileRoute } from '@tanstack/react-router';
import { useId } from 'react';

import { FundForm } from '@/features/finance/fund-form';
import { SettingsForm } from '@/features/governance/settings/settings-form';
import { AssociationDataForm } from '@/features/identity/association/association-data-form';
import { RequisitesForm } from '@/features/identity/association/requisites-form';
import { useRights } from '@/features/identity/shell/use-rights';
import { StorageLine } from '@/features/identity/storage/storage-line';
import { uk } from '@/i18n/uk';

export const Route = createFileRoute('/o/$associationId/settings')({
  component: SettingsPage,
});

function SettingsPage() {
  const { associationId } = Route.useParams();
  const { selfHosted } = useRights(associationId);
  const protocol = <SettingsForm key={associationId} associationId={associationId} />;

  if (!selfHosted) {
    return (
      <div className="space-y-6">
        <header className="space-y-1">
          <h1 className="text-2xl font-semibold">{uk.settings.title}</h1>
          <p className="text-sm text-muted-foreground">{uk.settings.intro}</p>
        </header>
        {protocol}
      </div>
    );
  }
  return (
    <div className="space-y-8">
      <h1 className="text-2xl font-semibold">{uk.nav.settings}</h1>
      <Section title={uk.associationData.title}>
        <AssociationDataForm key={associationId} associationId={associationId} />
      </Section>
      <Section title={uk.requisites.title}>
        <RequisitesForm key={associationId} associationId={associationId} />
      </Section>
      <Section title={uk.fund.title}>
        <FundForm key={associationId} associationId={associationId} />
      </Section>
      <Section title={uk.settings.title}>{protocol}</Section>
      <Section title={uk.storage.title}>
        <StorageLine associationId={associationId} />
      </Section>
    </div>
  );
}

function Section({ title, children }: { title: string; children: React.ReactNode }) {
  const id = useId();
  return (
    <section aria-labelledby={id} className="space-y-4">
      <h2 id={id} className="text-lg font-semibold">
        {title}
      </h2>
      {children}
    </section>
  );
}
