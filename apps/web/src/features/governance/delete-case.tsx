import { useQueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';

import { getListCasesQueryKey, useDeleteCase } from '@/api/gen/endpoints/governance/governance';
import type { CaseDetail } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { uk } from '@/i18n/uk';

import { ConfirmDelete } from './confirm-delete';

const t = uk.cases.remove;

function refusalText(error: unknown) {
  const { status, info } = (error ?? {}) as { status?: number; info?: { code?: string; detail?: string } };
  if (info?.code === 'governance.case_in_use') return t.inUse;
  if (status === 403 && info?.code === 'identity.association_disabled') return uk.association.disabled(info.detail ?? '');
  return t.failed;
}

// Deletes the справа after a confirmation (AC-43), or says which protocol keeps it.
export function DeleteCase({ associationId, detail, onDeleted }: { associationId: string; detail: CaseDetail; onDeleted: () => void }) {
  const queryClient = useQueryClient();
  const remove = useDeleteCase();
  const protocolId = detail.protocol_ids[0];
  const confirm = () =>
    remove.mutate(
      { associationId, caseId: detail.id },
      {
        onSuccess: () => {
          void queryClient.invalidateQueries({ queryKey: getListCasesQueryKey(associationId), refetchType: 'none' });
          onDeleted();
        },
      },
    );

  return (
    <>
      <ConfirmDelete
        action={t.action}
        blocked={protocolId && t.inUse}
        title={t.title}
        text={t.text(detail.title)}
        pending={remove.isPending}
        refusal={remove.isError ? refusalText(remove.error) : undefined}
        onConfirm={confirm}
        onClose={remove.reset}
      />
      {protocolId && (
        <Button variant="link" asChild>
          <Link to="/o/$associationId/protocols/$protocolId" params={{ associationId, protocolId }}>
            {uk.cases.openProtocol}
          </Link>
        </Button>
      )}
    </>
  );
}
