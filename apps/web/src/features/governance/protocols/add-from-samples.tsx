// Several samples picked at once: one item for each, all or none (AC-134).
import { useQueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useState } from 'react';

import { getListDecisionTemplatesQueryKey, useAddAgendaItem, useListDecisionTemplates } from '@/api/gen/endpoints/governance/governance';
import type { Protocol } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogTitleWithHint } from '@/components/ui/dialog';
import { PageSkeleton, RequestFallback } from '@/features/identity/shell/request-fallback';
import { useRights } from '@/features/identity/shell/use-rights';
import { uk } from '@/i18n/uk';

import { InlineAlert } from '../inline-alert';
import { pointersOf, Refused, type useProtocolWrites } from './writes';

const t = uk.protocolPage.fromSamples;

type Props = { associationId: string; protocol: Protocol; writes: ReturnType<typeof useProtocolWrites> };

export function AddFromSamples(props: Props) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button variant="outline" onClick={() => setOpen(true)}>
        {t.open}
      </Button>
      {open && <Picker {...props} onClose={() => setOpen(false)} />}
    </>
  );
}

function Picker({ associationId, protocol, writes, onClose }: Props & { onClose: () => void }) {
  const queryClient = useQueryClient();
  const { selfHosted } = useRights(associationId);
  const list = useListDecisionTemplates(associationId, { query: { retry: false } });
  const add = useAddAgendaItem({ mutation: writes.mutation });
  // In the order of picking.
  const [picked, setPicked] = useState<string[]>([]);
  const items = list.data?.data.items;
  // A sample deleted meanwhile is gone from the choice too.
  const chosen = picked.filter((id) => items?.some((x) => x.id === id));
  const gone = pointersOf(add.error).some((p) => p.startsWith('template_ids'));

  const submit = () =>
    add.mutate(
      { associationId, protocolId: protocol.id, data: { protocol_revision: protocol.revision, template_ids: chosen } },
      {
        onSuccess: onClose,
        onError: (error: unknown) => {
          if (pointersOf(error).length > 0) void queryClient.invalidateQueries({ queryKey: getListDecisionTemplatesQueryKey(associationId) });
        },
      },
    );

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="max-h-[90svh] overflow-y-auto">
        <DialogTitleWithHint hint={t.hint}>{t.title}</DialogTitleWithHint>
        {list.isPending && <PageSkeleton />}
        {list.isError && <RequestFallback error={list.error} onRetry={() => void list.refetch()} />}
        {items?.length === 0 && (
          <div className="grid gap-1 text-sm">
            <p>{t.none}</p>
            <Link className="underline" to="/o/$associationId/settings" params={{ associationId }} search={selfHosted ? { tab: 'protocols' } : {}}>
              {t.settings}
            </Link>
          </div>
        )}
        {!!items?.length && (
          <ul aria-label={t.list} className="divide-y rounded-lg border">
            {items.map((x) => {
              const at = chosen.indexOf(x.id);
              return (
                <li key={x.id}>
                  <label className="flex min-h-11 items-center gap-2 px-3 py-2 text-sm">
                    <input
                      type="checkbox"
                      className="size-4 shrink-0 accent-primary"
                      checked={at >= 0}
                      disabled={add.isPending}
                      onChange={(e) => setPicked(e.target.checked ? [...chosen, x.id] : chosen.filter((id) => id !== x.id))}
                    />
                    <span className="min-w-0 flex-1 break-words">{x.name}</span>
                    {at >= 0 && <span className="shrink-0 font-semibold">{at + 1}</span>}
                  </label>
                </li>
              );
            })}
          </ul>
        )}
        {gone ? <InlineAlert title={t.gone} /> : <Refused error={add.error} onRetry={add.reset} />}
        {!!items?.length && (
          <Button type="button" disabled={chosen.length === 0 || add.isPending} onClick={submit}>
            {uk.protocolPage.addChosen(chosen.length)}
          </Button>
        )}
      </DialogContent>
    </Dialog>
  );
}
