import { createFileRoute, useNavigate } from '@tanstack/react-router';
import { useId } from 'react';

import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { FundForm } from '@/features/finance/fund-form';
import { ChangeHistory } from '@/features/governance/history/change-history';
import { DecisionTemplates } from '@/features/governance/settings/decision-templates';
import { ProtocolLayouts } from '@/features/governance/settings/protocol-layouts';
import { SettingsForm } from '@/features/governance/settings/settings-form';
import { AssociationDataForm } from '@/features/identity/association/association-data-form';
import { RequisitesForm } from '@/features/identity/association/requisites-form';
import { useRights } from '@/features/identity/shell/use-rights';
import { StorageLine } from '@/features/identity/storage/storage-line';
import { uk } from '@/i18n/uk';

// The first tab is the address without a `tab`.
const tabs = ['association', 'company', 'protocols', 'storage', 'history'] as const;
type Tab = (typeof tabs)[number];

export const Route = createFileRoute('/o/$associationId/settings')({
  validateSearch: (s: Record<string, unknown>): { tab?: Tab } => {
    // Always the key: left out, the raw value of the address would come through.
    return { tab: tabs.slice(1).find((name) => name === s.tab) };
  },
  component: SettingsPage,
});

function SettingsPage() {
  const { associationId } = Route.useParams();
  const { tab = tabs[0] } = Route.useSearch();
  const navigate = useNavigate({ from: Route.fullPath });
  const { selfHosted } = useRights(associationId);
  const protocol = <SettingsForm key={associationId} associationId={associationId} />;
  const templates = (
    <Section title={uk.decisionTemplates.title}>
      <DecisionTemplates key={associationId} associationId={associationId} />
    </Section>
  );
  const layouts = (
    <Section title={uk.protocolLayouts.title}>
      <ProtocolLayouts key={associationId} associationId={associationId} />
    </Section>
  );

  if (!selfHosted) {
    return (
      <div className="space-y-6">
        <header className="space-y-1">
          <h1 className="text-2xl font-semibold">{uk.settings.title}</h1>
          <p className="text-sm text-muted-foreground">{uk.settings.intro}</p>
        </header>
        {protocol}
        {templates}
        {layouts}
      </div>
    );
  }
  const content: Record<Tab, React.ReactNode> = {
    association: (
      <div className="space-y-8">
        <Section title={uk.associationData.title}>
          <AssociationDataForm key={associationId} associationId={associationId} />
        </Section>
        <Section title={uk.requisites.title}>
          <RequisitesForm key={associationId} associationId={associationId} />
        </Section>
      </div>
    ),
    company: <FundForm key={associationId} associationId={associationId} />,
    protocols: (
      <div className="space-y-8">
        {protocol}
        {templates}
        {layouts}
      </div>
    ),
    storage: <StorageLine associationId={associationId} fromSettings />,
    // Mounted only while open: it reads on the open and holds nothing typed.
    history: tab === 'history' && <ChangeHistory key={associationId} associationId={associationId} />,
  };
  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-semibold">{uk.nav.settings}</h1>
      {/* Manual: focus alone, as on a return to the window after Back, must not navigate. */}
      <Tabs activationMode="manual" value={tab} onValueChange={(next) => next !== tab && void navigate({ search: next === tabs[0] ? {} : { tab: next as Tab } })}>
        <TabsList aria-label={uk.shell.settingsTabs}>
          {tabs.map((name) => (
            <TabsTrigger key={name} value={name}>
              {uk.settingsTabs[name]}
            </TabsTrigger>
          ))}
        </TabsList>
        {/* Every panel stays mounted, so typed and unsaved values survive a switch. */}
        {tabs.map((name) => (
          <TabsContent key={name} value={name} forceMount hidden={name !== tab} className="mt-6">
            {content[name]}
          </TabsContent>
        ))}
      </Tabs>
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
