import { useQueryClient } from '@tanstack/react-query';
import { useNavigate } from '@tanstack/react-router';

import { getListMembershipsQueryKey, useOpenAssociation } from '@/api/gen/endpoints/identity/identity';
import type { AssociationInput } from '@/api/gen/model';
import { InfoHint } from '@/components/ui/info-hint';
import { AssociationForm } from '@/features/identity/association/association-form';
import { uk } from '@/i18n/uk';

const t = uk.associationData;

// The first run: the admin of an empty installation opens its one association.
export function NotOpenedPage() {
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const open = useOpenAssociation();

  const send = async (data: AssociationInput) => {
    const memberships = { queryKey: getListMembershipsQueryKey() };
    try {
      const { data: opened } = await open.mutateAsync({ data });
      // Dropped, not only marked stale: the settings layout must not decide access from the empty list.
      void queryClient.resetQueries(memberships);
      await navigate({ to: '/o/$associationId/settings', params: { associationId: opened.id } });
    } catch (err) {
      const { status, info } = err as { status?: number; info?: { code?: string } };
      if (status !== 409 || info?.code !== 'identity.association_already_connected') throw err;
      // Somebody opened it meanwhile: the new list leads into the association.
      await queryClient.invalidateQueries(memberships);
    }
  };

  return (
    <div className="mx-auto max-w-md space-y-4 px-4 py-16">
      <div className="flex items-center gap-1">
        <h1 className="text-2xl font-semibold">{t.openTitle}</h1>
        <InfoHint>{t.openHint}</InfoHint>
      </div>
      <AssociationForm label={t.openTitle} submitLabel={t.open} failedText={t.openFailed} send={send} />
    </div>
  );
}
