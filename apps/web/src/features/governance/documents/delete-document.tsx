import { useQueryClient } from '@tanstack/react-query';

import { useDeleteDocument } from '@/api/gen/endpoints/governance/governance';
import type { DocumentUse } from '@/api/gen/model';
import { useRights } from '@/features/identity/shell/use-rights';
import { useStorageMoving } from '@/features/identity/storage/storage-move';
import { formatDate, uk } from '@/i18n/uk';

import { ConfirmDelete } from '../confirm-delete';
import { forgetDocument, refreshDocuments } from './shared';

const t = uk.documents;

export function DeleteDocument({
  associationId,
  documentId,
  title,
  usedIn,
  label,
  onDeleted,
}: {
  associationId: string;
  documentId: string;
  title: string;
  usedIn: DocumentUse[];
  label?: string;
  // Leaves the document's page before its cache entry is dropped.
  onDeleted?: () => Promise<void>;
}) {
  const queryClient = useQueryClient();
  const { selfHosted } = useRights(associationId);
  const moving = useStorageMoving(associationId);
  const gone = async () => {
    await onDeleted?.();
    await forgetDocument(queryClient, associationId, documentId);
  };
  const remove = useDeleteDocument({
    mutation: {
      onSuccess: gone,
      onError: (error: unknown) => {
        const { status, info } = error as { status?: number; info?: { code?: string } };
        if (status === 404) void gone();
        // Somebody started to use it: read used_in again.
        if (info?.code === 'governance.document_in_use') void refreshDocuments(queryClient, associationId);
      },
    },
  });
  return (
    <ConfirmDelete
      action={t.delete}
      label={label}
      blocked={moving ? uk.storage.moving : usedIn.length > 0 ? t.deleteUsed(usedIn.map((u) => formatDate(u.meeting_date)).join(', ')) : undefined}
      title={t.deleteTitle(title)}
      text={selfHosted ? `${t.deleteText} ${t.historyKeeps}` : t.deleteText}
      pending={remove.isPending}
      error={remove.error}
      refusals={t.deleteRefusal}
      onConfirm={() => remove.mutate({ associationId, documentId })}
      onClose={() => remove.reset()}
    />
  );
}
