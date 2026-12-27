import { useQueryClient } from '@tanstack/react-query';

import { getGetProtocolQueryKey, getListProtocolsQueryKey, useDeleteProtocolDraft } from '@/api/gen/endpoints/governance/governance';
import type { ProtocolSummary } from '@/api/gen/model';
import { uk } from '@/i18n/uk';

import { ConfirmDelete } from '../confirm-delete';

const t = uk.draft.remove;

function refusalText(error: unknown) {
  const { status, info } = (error ?? {}) as { status?: number; info?: { code?: string; detail?: string } };
  if (info?.code === 'governance.protocol_not_deletable') return t.blocked;
  if (info?.code === 'governance.draft_revision_conflict') return t.changed;
  if (status === 403 && info?.code === 'identity.association_disabled') return uk.association.disabled(info.detail ?? '');
  return t.failed;
}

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
      refusal={remove.isError ? refusalText(remove.error) : undefined}
      onConfirm={confirm}
      onClose={remove.reset}
    />
  );
}
