// «Вигляд протоколу» in «Налаштування» (AC-127, AC-129).
import { useId, useState } from 'react';

import { useDeleteProtocolLayout, useListProtocolLayouts, useSaveProtocolLayout } from '@/api/gen/endpoints/governance/governance';
import type { ProtocolLayout } from '@/api/gen/model';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { InfoHint } from '@/components/ui/info-hint';
import { isNoAccessProblem } from '@/features/identity/shell/entry';
import { PageSkeleton, RequestFallback } from '@/features/identity/shell/request-fallback';
import { useRights } from '@/features/identity/shell/use-rights';
import { uk } from '@/i18n/uk';

import { isDisabledProblem } from '../association';
import { ConfirmDelete } from '../confirm-delete';
import { Refused } from '../protocols/writes';
import { FromExample } from './from-example';
import { LayoutForm, type LayoutStart } from './layout-form';
import { useRefreshLayouts } from './layout-writes';
import { OriginalFile } from './original-file';

const t = uk.protocolLayouts;
const most = 10;

export function ProtocolLayouts({ associationId }: { associationId: string }) {
  const query = useListProtocolLayouts(associationId, { query: { retry: false } });
  const { canEdit } = useRights(associationId);
  const refresh = useRefreshLayouts(associationId);
  // The default is changed by a save of the text as it is.
  const save = useSaveProtocolLayout({ mutation: { onSettled: refresh } });
  const [editing, setEditing] = useState<(LayoutStart & { readOnly?: boolean }) | null>(null);
  const [saved, setSaved] = useState(false);
  const [example, setExample] = useState(false);
  const limitId = useId();

  if (query.isPending) return <PageSkeleton />;
  // The notice of a вимкнене ОСББ is already on the page.
  if (isDisabledProblem(query.error)) return null;
  // A failed re-read keeps what is on screen, and so what is being typed.
  if (!query.data || query.error?.status === 401 || isNoAccessProblem(query.error)) {
    return <RequestFallback error={query.error} onRetry={() => void query.refetch()} />;
  }
  const { items, standard_body: standard } = query.data.data;

  if (example) {
    return (
      <FromExample
        associationId={associationId}
        onClose={(done) => {
          setSaved(done);
          setExample(false);
        }}
      />
    );
  }

  if (editing) {
    return (
      <LayoutForm
        associationId={associationId}
        start={editing}
        readOnly={!canEdit || !!editing.readOnly}
        reload={async () => {
          const result = await query.refetch();
          return result.isError ? undefined : result.data?.data.items;
        }}
        onClose={(done) => {
          setSaved(done);
          setEditing(null);
        }}
      />
    );
  }

  const open = (next: LayoutStart & { readOnly?: boolean }) => {
    setSaved(false);
    save.reset();
    setEditing(next);
  };
  const full = items.length >= most;
  const current = items.find((l) => l.is_default);
  const setDefault = (l: ProtocolLayout, is_default: boolean) =>
    save.mutate({ associationId, layoutId: l.id, params: { revision: l.revision }, data: { name: l.name, body: l.body, is_default, facts_confirmed: false, remove_example_file: false } });
  const badge = <Badge variant="secondary">{t.default}</Badge>;
  const copy = () => open({ name: '', body: standard });

  return (
    <div className="grid min-w-0 gap-4">
      <Refused error={save.error} onRetry={save.reset} words={t.refusal} />
      <ul aria-label={t.title} className="divide-y rounded-lg border bg-card">
        <li className="flex flex-wrap items-center justify-between gap-3 px-4 py-3">
          <p className="flex flex-wrap items-center gap-2 text-sm font-semibold">
            {t.standard}
            {!current && badge}
          </p>
          <div className="flex flex-wrap gap-2">
            <Button variant="outline" aria-label={t.viewLabel(t.standard)} onClick={() => open({ name: t.standard, body: standard, readOnly: true })}>
              {t.view}
            </Button>
            {canEdit && (
              <>
                <Button variant="outline" aria-label={t.copyLabel(t.standard)} disabled={full} onClick={copy}>
                  {t.copy}
                </Button>
                {current && (
                  <Button variant="outline" aria-label={t.makeDefaultLabel(t.standard)} disabled={save.isPending} onClick={() => setDefault(current, false)}>
                    {t.makeDefault}
                  </Button>
                )}
              </>
            )}
          </div>
        </li>
        {items.map((l) => (
          <li key={l.id} className="flex flex-wrap items-center justify-between gap-3 px-4 py-3">
            <p className="flex min-w-0 flex-wrap items-center gap-2 text-sm font-semibold break-words">
              {l.name}
              {l.is_default && badge}
            </p>
            {l.example_file && (
              <div className="order-last w-full">
                <OriginalFile associationId={associationId} file={l.example_file} />
              </div>
            )}
            <div className="flex flex-wrap gap-2">
              <Button variant="outline" aria-label={canEdit ? t.editLabel(l.name) : t.viewLabel(l.name)} onClick={() => open({ layout: l, name: l.name, body: l.body })}>
                {canEdit ? t.edit : t.view}
              </Button>
              {canEdit && (
                <>
                  {!l.is_default && (
                    <Button variant="outline" aria-label={t.makeDefaultLabel(l.name)} disabled={save.isPending} onClick={() => setDefault(l, true)}>
                      {t.makeDefault}
                    </Button>
                  )}
                  <Delete associationId={associationId} layout={l} />
                </>
              )}
            </div>
          </li>
        ))}
      </ul>
      {canEdit && (
        <div className="flex flex-wrap items-center gap-1">
          {/* aria-disabled, not disabled: it still takes the focus, and the (i) says why. */}
          <Button
            aria-disabled={full || undefined}
            aria-describedby={full ? limitId : undefined}
            className={full ? 'cursor-not-allowed opacity-50' : undefined}
            onClick={() => !full && copy()}
          >
            {t.add}
          </Button>
          {full && <InfoHint id={limitId}>{t.limit(most)}</InfoHint>}
          <Button
            variant="outline"
            className="ml-2"
            onClick={() => {
              setSaved(false);
              setExample(true);
            }}
          >
            {uk.fromExample.open}
          </Button>
        </div>
      )}
      <p role="status" className="text-sm font-semibold">
        {saved ? t.saved : null}
      </p>
    </div>
  );
}

function Delete({ associationId, layout }: { associationId: string; layout: ProtocolLayout }) {
  const refresh = useRefreshLayouts(associationId);
  // On a refusal too: the list shows what somebody else did, and the next try carries the fresh revision.
  const remove = useDeleteProtocolLayout({ mutation: { onSettled: refresh } });

  if (remove.error && (remove.error.status === 401 || isNoAccessProblem(remove.error))) {
    return <RequestFallback error={remove.error} onRetry={remove.reset} />;
  }
  return (
    <ConfirmDelete
      action={t.delete}
      label={t.deleteLabel(layout.name)}
      title={t.deleteTitle(layout.name)}
      text={[t.deleteText(layout.used_by_drafts, layout.is_default), layout.example_file && uk.fromExample.original.trash].filter(Boolean).join(' ')}
      pending={remove.isPending}
      error={remove.error}
      refusals={t.refusal}
      onConfirm={() => remove.mutate({ associationId, layoutId: layout.id, params: { revision: layout.revision } })}
      onClose={() => remove.reset()}
    />
  );
}
