// The layout of a чернетка (AC-129): a choice for a член правління, the name for the ревізор.
import { useQueryClient } from '@tanstack/react-query';
import { useId } from 'react';

import { getListProtocolLayoutsQueryKey, useListProtocolLayouts, useSetProtocolLayout } from '@/api/gen/endpoints/governance/governance';
import type { Protocol } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { Label } from '@/components/ui/label';
import { selectClass } from '@/components/ui/select-class';
import { uk } from '@/i18n/uk';

import { InlineAlert } from '../inline-alert';
import { Refused, type useProtocolWrites } from './writes';

const t = uk.protocolLayouts.choice;

export function LayoutChoice({
  associationId,
  protocol,
  editable,
  writes,
}: {
  associationId: string;
  protocol: Protocol;
  editable: boolean;
  writes: ReturnType<typeof useProtocolWrites>;
}) {
  const id = useId();
  const queryClient = useQueryClient();
  const query = useListProtocolLayouts(associationId, { query: { retry: false } });
  const set = useSetProtocolLayout({
    mutation: {
      ...writes.mutation,
      onError: (error: unknown) => {
        writes.mutation.onError(error);
        // A picked layout may be gone.
        void queryClient.invalidateQueries({ queryKey: getListProtocolLayoutsQueryKey(associationId) });
      },
    },
  });

  if (!query.data) {
    return query.isError ? (
      <InlineAlert
        title={t.loadFailed}
        action={
          <Button type="button" variant="outline" onClick={() => void query.refetch()}>
            {uk.association.retry}
          </Button>
        }
      />
    ) : null;
  }
  const { items } = query.data.data;
  const defaultName = items.find((l) => l.is_default)?.name ?? uk.protocolLayouts.standard;
  const picked = items.find((l) => l.id === protocol.layout_id);

  if (!editable) {
    return (
      <p className="text-sm break-words">
        {t.label}: {picked?.name ?? t.default(defaultName)}
      </p>
    );
  }
  return (
    <div className="grid gap-1.5">
      <Refused error={set.error} onRetry={set.reset} words={(set.error as { status?: number } | null)?.status === 422 ? { '': t.gone } : undefined} />
      <Label htmlFor={id}>{t.label}</Label>
      <select
        id={id}
        className={selectClass}
        disabled={set.isPending}
        value={picked?.id ?? ''}
        onChange={(e) => set.mutate({ associationId, protocolId: protocol.id, data: { protocol_revision: protocol.revision, layout_id: e.target.value || null } })}
      >
        <option value="">{t.default(defaultName)}</option>
        {items.map((l) => (
          <option key={l.id} value={l.id}>
            {l.name}
          </option>
        ))}
      </select>
    </div>
  );
}
