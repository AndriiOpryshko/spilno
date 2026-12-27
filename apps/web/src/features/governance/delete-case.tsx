import { useQueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useState } from 'react';

import { getListCasesQueryKey, useDeleteCase } from '@/api/gen/endpoints/governance/governance';
import type { CaseDetail } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogTitle } from '@/components/ui/dialog';
import { InfoHint } from '@/components/ui/info-hint';
import { uk } from '@/i18n/uk';

import { InlineAlert } from './inline-alert';

const t = uk.cases.remove;

function refusalText(error: unknown) {
  const { status, info } = (error ?? {}) as { status?: number; info?: { code?: string; detail?: string } };
  if (info?.code === 'governance.case_in_use') return t.inUse;
  if (status === 403 && info?.code === 'identity.association_disabled') return uk.association.disabled(info.detail ?? '');
  return t.failed;
}

// Deletes the справа after a confirmation (AC-43). While a protocol rests on it the button stays in sight, off, with
// the reason on hover: aria-disabled and not disabled, so that it still takes the pointer and the focus.
export function DeleteCase({ associationId, detail, onDeleted }: { associationId: string; detail: CaseDetail; onDeleted: () => void }) {
  const queryClient = useQueryClient();
  const [asking, setAsking] = useState(false);
  const remove = useDeleteCase();
  const protocolId = detail.protocol_ids[0];

  if (protocolId) {
    return (
      <>
        <span className="flex items-center gap-1">
          <Button variant="outline" aria-disabled title={t.inUse} aria-describedby="delete-case-why" className="cursor-not-allowed opacity-50">
            {t.action}
          </Button>
          <InfoHint id="delete-case-why">{t.inUse}</InfoHint>
        </span>
        <Button variant="link" asChild>
          <Link to="/o/$associationId/protocols/$protocolId" params={{ associationId, protocolId }}>
            {uk.cases.openProtocol}
          </Link>
        </Button>
      </>
    );
  }

  const close = () => {
    setAsking(false);
    remove.reset();
  };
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
      <Button variant="outline" onClick={() => setAsking(true)}>
        {t.action}
      </Button>
      <Dialog open={asking} onOpenChange={(open) => !open && close()}>
        <DialogContent>
          <DialogTitle>{t.title}</DialogTitle>
          <DialogDescription>{t.text(detail.title)}</DialogDescription>
          {remove.isError && <InlineAlert title={refusalText(remove.error)} />}
          <DialogFooter>
            <Button variant="outline" onClick={close}>
              {t.cancel}
            </Button>
            <Button variant="destructive" disabled={remove.isPending} onClick={confirm}>
              {remove.isPending ? t.deleting : t.confirm}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  );
}
