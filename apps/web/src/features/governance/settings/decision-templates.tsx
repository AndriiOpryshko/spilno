import { useQueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useId, useState } from 'react';

import { getListDecisionTemplatesQueryKey, useDeleteDecisionTemplate, useListDecisionTemplates } from '@/api/gen/endpoints/governance/governance';
import type { DecisionTemplate } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogTitleWithHint } from '@/components/ui/dialog';
import { InfoHint } from '@/components/ui/info-hint';
import { AdminBoardHint } from '@/features/identity/shell/admin-board-hint';
import { isNoAccessProblem } from '@/features/identity/shell/entry';
import { PageSkeleton, RequestFallback } from '@/features/identity/shell/request-fallback';
import { useRights } from '@/features/identity/shell/use-rights';
import { uk } from '@/i18n/uk';

import { isDisabledProblem } from '../association';
import { ConfirmDelete } from '../confirm-delete';
import { documentTitle } from '../documents/shared';
import { hundredths, percentText } from '../protocols/computed';
import { FromExample } from './from-example';
import { OriginalFile } from './original-file';
import { TemplateForm, type Start } from './template-form';

const t = uk.decisionTemplates;
const most = 20;

// «Зразки» in «Налаштування» (AC-90).
export function DecisionTemplates({ associationId }: { associationId: string }) {
  const query = useListDecisionTemplates(associationId, { query: { retry: false } });
  const { canEdit } = useRights(associationId);
  const [picking, setPicking] = useState(false);
  const [editing, setEditing] = useState<Start | null>(null);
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
  const items = query.data.data.items;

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
      <TemplateForm
        associationId={associationId}
        start={editing}
        readOnly={!canEdit}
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

  const start = (next: Start) => {
    setPicking(false);
    setSaved(false);
    setEditing(next);
  };
  const full = items.length >= most;

  return (
    <div className="grid gap-4">
      <AdminBoardHint associationId={associationId} />
      {items.length === 0 ? (
        <div className="rounded-lg border bg-card px-4 py-3">
          <p className="font-semibold">{t.empty}</p>
          <p className="text-[13px] text-muted-foreground">{t.emptyHint}</p>
        </div>
      ) : (
        <ul aria-label={t.title} className="divide-y rounded-lg border bg-card">
          {items.map((item) => (
            <Row key={item.id} associationId={associationId} item={item} canEdit={canEdit} onEdit={() => start({ template: item })} />
          ))}
        </ul>
      )}
      {canEdit && (
        <div className="flex items-center gap-1">
          {/* aria-disabled, not disabled: it still takes the focus, and the (i) says why. */}
          <Button
            aria-disabled={full || undefined}
            aria-describedby={full ? limitId : undefined}
            className={full ? 'cursor-not-allowed opacity-50' : undefined}
            onClick={() => !full && setPicking(true)}
          >
            {t.add}
          </Button>
          {full && <InfoHint id={limitId}>{t.limit(most)}</InfoHint>}
        </div>
      )}
      <p role="status" className="text-sm font-semibold">
        {saved ? t.saved : null}
      </p>
      <Dialog open={picking} onOpenChange={setPicking}>
        <DialogContent>
          <DialogTitleWithHint hint={t.pickHint}>{t.pickTitle}</DialogTitleWithHint>
          <div className="grid gap-2">
            {t.beginnings.map((b) => (
              <Button key={b.label} variant="outline" onClick={() => start({ beginning: b })}>
                {b.label}
              </Button>
            ))}
            <Button variant="outline" onClick={() => start({})}>
              {t.fromEmpty}
            </Button>
            <Button
              variant="outline"
              onClick={() => {
                setPicking(false);
                setSaved(false);
                setExample(true);
              }}
            >
              {uk.fromExample.open}
            </Button>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}

function Row({ associationId, item, canEdit, onEdit }: { associationId: string; item: DecisionTemplate; canEdit: boolean; onEdit: () => void }) {
  const queryClient = useQueryClient();
  const refresh = () => queryClient.invalidateQueries({ queryKey: getListDecisionTemplatesQueryKey(associationId) });
  // On a refusal too: the list shows what somebody else did, and the next try carries the fresh revision.
  const remove = useDeleteDecisionTemplate({ mutation: { onSettled: refresh } });
  const { share_part: part, share_whole: whole, basis_document: basis } = item;

  if (remove.error && (remove.error.status === 401 || isNoAccessProblem(remove.error))) {
    return <RequestFallback error={remove.error} onRetry={remove.reset} />;
  }
  return (
    <li className="flex flex-wrap items-start justify-between gap-3 px-4 py-3">
      <div className="min-w-0 flex-1 basis-72 space-y-1 text-sm">
        <p className="font-semibold break-words">{item.name}</p>
        {item.context && <p className="break-words whitespace-pre-line text-muted-foreground">{item.context}</p>}
        {!item.report && !item.motion && !item.decision && <p className="text-muted-foreground">{t.noTexts}</p>}
        {part !== null && whole !== null && <p>{t.area(hundredths(part), hundredths(whole), percentText({ part, whole }))}</p>}
        {basis && (
          <p>
            {t.basisLink}:{' '}
            <Link className="underline break-words" to="/o/$associationId/documents/$documentId" params={{ associationId, documentId: basis.id }}>
              {documentTitle(basis)}
            </Link>
          </p>
        )}
        {item.example_file && <OriginalFile associationId={associationId} file={item.example_file} />}
      </div>
      <div className="flex gap-2">
        <Button variant="outline" aria-label={canEdit ? t.editLabel(item.name) : t.viewLabel(item.name)} onClick={onEdit}>
          {canEdit ? t.edit : t.view}
        </Button>
        {canEdit && (
          <ConfirmDelete
            action={t.delete}
            label={t.deleteLabel(item.name)}
            title={t.deleteTitle(item.name)}
            text={item.example_file ? `${t.deleteText} ${uk.fromExample.original.trash}` : t.deleteText}
            pending={remove.isPending}
            error={remove.error}
            refusals={t.deleteRefusal}
            onConfirm={() => remove.mutate({ associationId, templateId: item.id, params: { revision: item.revision } })}
            onClose={() => remove.reset()}
          />
        )}
      </div>
    </li>
  );
}
