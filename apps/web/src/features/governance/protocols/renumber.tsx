import { useQueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useId, useState } from 'react';

import { useGetProtocolRenumbering, useRenumberProtocols } from '@/api/gen/endpoints/governance/governance';
import type { ProtocolRenumberingItem } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogTitle } from '@/components/ui/dialog';
import { InfoHint } from '@/components/ui/info-hint';
import { useRights } from '@/features/identity/shell/use-rights';
import { formatDate, uk } from '@/i18n/uk';

import { InlineAlert } from '../inline-alert';
import { isUnknownOutcome } from '../readiness-card';
import { FinalRefused, invalidateProtocols } from './writes';

const t = uk.protocolPage.renumber;

const useChanges = (associationId: string, enabled = true) => useGetProtocolRenumbering(associationId, { query: { retry: false, enabled } });

// The advice on the page of a protocol (AC-117).
export function OutOfOrder({ associationId }: { associationId: string }) {
  // A gap alone (a number set by hand) also lists changes, but the order is right then.
  if (!useChanges(associationId).data?.data.out_of_order) return null;
  return (
    <InlineAlert
      tone="neutral"
      title={t.advice}
      action={
        <Link className="underline" to="/o/$associationId/protocols" params={{ associationId }}>
          {t.toList}
        </Link>
      }
    />
  );
}

// «Перенумерувати за датами» (AC-117, AC-118), for those who may edit.
export function Renumber({ associationId }: { associationId: string }) {
  const id = useId();
  const { canEdit } = useRights(associationId);
  const queryClient = useQueryClient();
  const query = useChanges(associationId, canEdit);
  // The list on the screen, which is what gets accepted: a read in the background does not change it.
  const [shown, setShown] = useState<ProtocolRenumberingItem[]>();
  const apply = useRenumberProtocols({
    mutation: {
      onSuccess: async () => {
        await invalidateProtocols(queryClient, associationId);
        setShown(undefined);
      },
      onError: async (error: unknown) => {
        await invalidateProtocols(queryClient, associationId);
        const changed = (error as { info?: { code?: string } }).info?.code === 'governance.renumbering_changed';
        if (!changed && !isUnknownOutcome(error)) return;
        const fresh = await query.refetch();
        if (fresh.isSuccess) setShown(fresh.data.data.items);
      },
    },
  });
  if (!canEdit) return null;

  const changes = query.data?.data.items;
  const why = changes ? (changes.length === 0 ? t.nothing : undefined) : query.isError ? t.loadError : t.checking;
  const changed = (apply.error as { info?: { code?: string } } | null)?.info?.code === 'governance.renumbering_changed';
  const cut = isUnknownOutcome(apply.error);
  const close = () => {
    if (apply.isPending) return;
    setShown(undefined);
    apply.reset();
  };

  return (
    <div className="flex flex-wrap items-center gap-1">
      <Button
        variant="outline"
        disabled={!!why}
        aria-describedby={why ? `${id}-why` : undefined}
        onClick={() => {
          apply.reset();
          setShown(changes);
        }}
      >
        {t.action}
      </Button>
      {why && <InfoHint id={`${id}-why`}>{why}</InfoHint>}
      {query.isError && !changes && (
        <Button variant="outline" size="sm" onClick={() => void query.refetch()}>
          {uk.association.retry}
        </Button>
      )}
      <Dialog open={!!shown} onOpenChange={(open) => !open && close()}>
        <DialogContent className="max-h-[90svh] overflow-y-auto">
          <DialogTitle>{t.title}</DialogTitle>
          <DialogDescription>{t.warning}</DialogDescription>
          {changed && shown?.length ? <InlineAlert title={t.changed} /> : null}
          {cut && <InlineAlert title={t.cut} />}
          {!changed && !cut && <FinalRefused associationId={associationId} error={apply.error} onRetry={apply.reset} words={t.refusal} />}
          {shown?.length ? (
            <ul aria-label={t.list} className="space-y-1 text-sm">
              {shown.map((c) => (
                <li key={c.protocol_id} className="flex flex-wrap gap-x-3">
                  <span className="font-medium">{t.row(c.old_number, c.new_number)}</span>
                  <span className="text-muted-foreground">{uk.protocols.meeting(formatDate(c.meeting_date))}</span>
                </li>
              ))}
            </ul>
          ) : (
            <p role="status" className="text-sm">
              {t.nothingLeft}
            </p>
          )}
          <DialogFooter>
            <Button variant="outline" disabled={apply.isPending} onClick={close}>
              {shown?.length ? uk.protocolPage.cancel : t.close}
            </Button>
            {!!shown?.length && (
              <Button
                disabled={apply.isPending}
                aria-busy={apply.isPending || undefined}
                onClick={() =>
                  apply.mutate({
                    associationId,
                    data: { items: shown.map(({ protocol_id, protocol_revision, new_number }) => ({ protocol_id, protocol_revision, new_number })) },
                  })
                }
              >
                {apply.isPending ? t.pending : t.confirm}
              </Button>
            )}
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}
