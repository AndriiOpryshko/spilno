import { useQueryClient } from '@tanstack/react-query';

import { getGetAssociationCardQueryKey, getListMembershipsQueryKey, useGetAssociationCard, useUpdateAssociation } from '@/api/gen/endpoints/identity/identity';
import type { AssociationInput } from '@/api/gen/model';
import { PageSkeleton, RequestFallback } from '@/features/identity/shell/request-fallback';
import { useRights } from '@/features/identity/shell/use-rights';
import { uk } from '@/i18n/uk';

import { AssociationForm } from './association-form';
import { AssociationProblemNotice } from './suspended-notice';

const t = uk.associationData;

export function AssociationDataForm({ associationId }: { associationId: string }) {
  const queryClient = useQueryClient();
  const card = useGetAssociationCard(associationId, { query: { retry: false } });
  const update = useUpdateAssociation();
  const { canManage } = useRights(associationId);

  const error = card.error as { status?: number; info?: { code?: string; detail?: string } } | null;
  // A failed re-read keeps the typed values on screen, unless the access itself is gone.
  if (error && (!card.data || error.status === 401 || error.status === 403)) {
    // The layout owns the suspended notice of a вимкнене ОСББ.
    if (error.status === 403 && error.info?.code === 'identity.association_disabled') return null;
    if (error.status === 409 && error.info?.code === 'governance.drive_not_connected') return <AssociationProblemNotice error={error} associationId={associationId} />;
    return <RequestFallback error={error} onRetry={() => void card.refetch()} />;
  }
  if (!card.data) return <PageSkeleton />;
  const { name, edrpou, address } = card.data.data;

  const send = async (data: AssociationInput) => {
    const { data: saved } = await update.mutateAsync({ associationId, data });
    const key = getGetAssociationCardQueryKey(associationId);
    queryClient.setQueryData<typeof card.data>(key, (old) => old && { ...old, data: { ...old.data, name: saved.name, edrpou: saved.edrpou, address: saved.address } });
    void queryClient.invalidateQueries({ queryKey: key });
    // The name in the header and the sidebar comes from the memberships.
    void queryClient.invalidateQueries({ queryKey: getListMembershipsQueryKey() });
  };

  return (
    <AssociationForm
      label={t.title}
      current={{ association_name: name, edrpou, association_address: address }}
      canWrite={canManage}
      submitLabel={t.save}
      failedText={t.failed}
      savedText={t.saved}
      send={send}
    />
  );
}
