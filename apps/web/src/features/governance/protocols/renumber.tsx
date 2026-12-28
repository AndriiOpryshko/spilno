import { useQueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useId, useState } from 'react';

import { getGetProtocolRenumberingQueryKey, useGetProtocolRenumbering, useRenumberProtocols } from '@/api/gen/endpoints/governance/governance';
import type { ProtocolRenumberingItem } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogTitle } from '@/components/ui/dialog';
import { InfoHint } from '@/components/ui/info-hint';
import { useRights } from '@/features/identity/shell/use-rights';
import { formatDate, uk } from '@/i18n/uk';

import { InlineAlert } from '../inline-alert';
import { codeOf, FinalRefused, invalidateProtocols, isUnknownOutcome } from './writes';

const t = uk.protocolPage.renumber;

const useChanges = (associationId: string, enabled = true) => useGetProtocolRenumbering(associationId, { query: { retry: false, enabled } });

// The advice on the page of a protocol (AC-117).
export function OutOfOrder({ associationId }: { associationId: string }) {
  const changes = useChanges(associationId).data?.data;
  // A gap alone (a number set by hand) also lists changes, but the order is right then. A signed number may keep the
  // order wrong with nothing left to change.
  if (!changes?.out_of_order || changes.items.length === 0) return null;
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
  // `null`: the window is open, but the list that replaces the accepted one could not be read.
  const [shown, setShown] = useState<ProtocolRenumberingItem[] | null>();
  const reload = async () => {
    const fresh = await query.refetch();
    setShown((old) => (old === undefined ? old : fresh.isSuccess ? fresh.data.data.items : null));
  };
  const apply = useRenumberProtocols({
    mutation: {
      onSuccess: async () => {
        await invalidateProtocols(queryClient, associationId);
        setShown(undefined);
      },
      onError: async (error: unknown) => {
        const reread = codeOf(error) === 'governance.renumbering_changed' || isUnknownOutcome(error);
        // `reload` reads the renumbering itself: not twice.
        await invalidateProtocols(queryClient, associationId, reread ? getGetProtocolRenumberingQueryKey(associationId)[0] : undefined);
        if (reread) await reload();
      },
    },
  });
  if (!canEdit) return null;

  // A list that could not be read again is not offered.
  const changes = query.isError ? undefined : query.data?.data.items;
  const why = changes ? (changes.length === 0 ? t.nothing : undefined) : query.isError ? t.loadError : t.checking;
  const changed = codeOf(apply.error) === 'governance.renumbering_changed';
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
      <Dialog open={shown !== undefined} onOpenChange={(open) => !open && close()}>
        <DialogContent className="max-h-[90svh] overflow-y-auto">
          <DialogTitle>{t.title}</DialogTitle>
          <DialogDescription>{t.warning}</DialogDescription>
          {changed && shown?.length ? <InlineAlert title={t.changed} /> : null}
          {cut && shown && <InlineAlert title={t.cut} />}
          {shown === null && (
            <InlineAlert
              title={t.loadError}
              action={
                <Button variant="outline" size="sm" onClick={() => void reload()}>
                  {uk.association.retry}
                </Button>
              }
            />
          )}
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
            shown && (
              <p role="status" className="text-sm">
                {t.nothingLeft}
              </p>
            )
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
