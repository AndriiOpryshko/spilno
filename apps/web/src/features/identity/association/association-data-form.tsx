import { useQueryClient } from '@tanstack/react-query';

import { getGetAssociationCardQueryKey, getListMembershipsQueryKey, useGetAssociationCard, useUpdateAssociation } from '@/api/gen/endpoints/identity/identity';
import type { AssociationInput } from '@/api/gen/model';
import { useRights } from '@/features/identity/shell/use-rights';
import { uk } from '@/i18n/uk';

import { AssociationForm } from './association-form';
import { Loaded } from './record-form';

const t = uk.associationData;

export function AssociationDataForm({ associationId }: { associationId: string }) {
  const queryClient = useQueryClient();
  const card = useGetAssociationCard(associationId, { query: { retry: false } });
  const update = useUpdateAssociation();
  const { canManage } = useRights(associationId);

  const send = async (data: AssociationInput) => {
    const { data: saved } = await update.mutateAsync({ associationId, data });
    const key = getGetAssociationCardQueryKey(associationId);
    queryClient.setQueryData<typeof card.data>(key, (old) => old && { ...old, data: { ...old.data, name: saved.name, edrpou: saved.edrpou, address: saved.address } });
    void queryClient.invalidateQueries({ queryKey: key });
    // The name in the header and the sidebar comes from the memberships.
    void queryClient.invalidateQueries({ queryKey: getListMembershipsQueryKey() });
  };

  return (
    <Loaded query={card}>
      {({ name, edrpou, address }) => (
        <AssociationForm
          label={t.title}
          current={{ association_name: name, edrpou, association_address: address }}
          canWrite={canManage}
          submitLabel={t.save}
          failedText={t.failed}
          savedText={t.saved}
          send={send}
        />
      )}
    </Loaded>
  );
}
