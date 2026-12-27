import { useQueryClient } from '@tanstack/react-query';

import { getGetProtocolQueryKey, getListDocumentsQueryKey, getListProtocolsQueryKey, useDeleteProtocolDraft } from '@/api/gen/endpoints/governance/governance';
import type { ProtocolSummary } from '@/api/gen/model';
import { uk } from '@/i18n/uk';

import { ConfirmDelete } from '../confirm-delete';
import { underKeys } from '../documents/shared';

const t = uk.protocolPage.remove;
const refusals = { 'governance.protocol_not_deletable': t.blocked, 'governance.draft_revision_conflict': t.changed, failed: t.failed };

interface DeleteDraftProps {
  associationId: string;
  protocol: Pick<ProtocolSummary, 'id' | 'revision' | 'state' | 'number'>;
  /** Names the protocol where several are listed. */
  label?: string;
  onDeleted?: () => void;
}

// Deletes a чернетка for good after a confirmation (AC-44). Poll rounds are known to the server only, which refuses.
export function DeleteDraft({ associationId, protocol, label, onDeleted }: DeleteDraftProps) {
  const queryClient = useQueryClient();
  const remove = useDeleteProtocolDraft();
  const confirm = () =>
    remove.mutate(
      { associationId, protocolId: protocol.id, params: { protocol_revision: protocol.revision } },
      {
        onSuccess: () => {
          onDeleted?.();
          void queryClient.invalidateQueries({ queryKey: getListProtocolsQueryKey(associationId) });
          // The documents no longer say they are used in it.
          void queryClient.invalidateQueries({ predicate: underKeys(getListDocumentsQueryKey(associationId)) });
        },
        // Read the draft again, so that the next try carries its current revision.
        onError: () => {
          void queryClient.invalidateQueries({ queryKey: getListProtocolsQueryKey(associationId) });
          void queryClient.invalidateQueries({ queryKey: getGetProtocolQueryKey(associationId, protocol.id) });
        },
      },
    );

  return (
    <ConfirmDelete
      action={t.action}
      label={label}
      blocked={protocol.state !== 'draft' || protocol.number !== null ? t.blocked : undefined}
      title={t.title}
      text={t.text}
      pending={remove.isPending}
      error={remove.error}
      refusals={refusals}
      onConfirm={confirm}
      onClose={remove.reset}
    />
  );
}
