import { useQueryClient } from '@tanstack/react-query';
import { useId, useState } from 'react';

import { useUploadDocument } from '@/api/gen/endpoints/governance/governance';
import type { LibraryDocumentDetail } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { FileField } from '@/components/ui/file-field';
import { InfoHint } from '@/components/ui/info-hint';
import { Label, RequiredNote } from '@/components/ui/label';
import { isNoAccessProblem } from '@/features/identity/shell/entry';
import { RequestFallback } from '@/features/identity/shell/request-fallback';
import { useStorageMoving } from '@/features/identity/storage/storage-move';
import { uk } from '@/i18n/uk';

import { InlineAlert } from '../inline-alert';
import { allowedTypes, checkFile, type ProblemError, type Refusal, UploadRefusal } from '../upload-refusal';
import { storeDocument } from './shared';

const t = uk.documents;

// One file into the library; with previousVersionId, a newer version of that document (AC-45, AC-47).
export function DocumentUpload({
  associationId,
  previousVersionId,
  blocked: blockedByPage,
  onUploaded,
  onSuperseded,
  onCancel,
}: {
  associationId: string;
  previousVersionId?: string;
  // Why nothing can be uploaded now.
  blocked?: string;
  onUploaded: (document: LibraryDocumentDetail) => void;
  onSuperseded?: () => void;
  // For a form opened on demand inside a page with an action of its own: it takes the cursor, can be closed, and
  // its button is not the page's main one.
  onCancel?: () => void;
}) {
  const id = useId();
  const moving = useStorageMoving(associationId);
  const blocked = blockedByPage ?? (moving ? uk.storage.moving : undefined);
  const queryClient = useQueryClient();
  const [file, setFile] = useState<File>();
  const [refusal, setRefusal] = useState<Refusal>();
  // On the hook, not on mutate: the list is read again even when the person has left during the upload.
  const upload = useUploadDocument({ mutation: { onSuccess: (response) => storeDocument(queryClient, associationId, response) } });

  const submit = (e: React.FormEvent) => {
    e.preventDefault();
    setRefusal(undefined);
    if (!file) return setRefusal('choose');
    const refused = checkFile(file);
    if (refused) return setRefusal(refused);
    upload.mutate(
      { associationId, data: { file, ...(previousVersionId && { previous_version_id: previousVersionId }) } },
      {
        onSuccess: (response) => onUploaded(response.data),
        onError: (err) => {
          const problem = (err ?? {}) as ProblemError;
          setRefusal(problem.status === 413 ? 'invalid' : problem);
          if (problem.info?.code === 'governance.document_superseded') onSuperseded?.();
        },
      },
    );
  };

  const problem = typeof refusal === 'object' ? refusal : undefined;
  const text = t.refusal[problem?.info?.code ?? ''];

  return (
    <form onSubmit={submit} className="space-y-3 rounded-lg border bg-card p-4">
      {!blocked && <RequiredNote />}
      <div className="space-y-2">
        <Label htmlFor={`${id}-file`} required={!blocked}>{previousVersionId ? t.newVersionFile : t.fileLabel}</Label>
        <FileField
          id={`${id}-file`}
          aria-required={!blocked || undefined}
          autoFocus={!!onCancel}
          accept={allowedTypes.join(',')}
          disabled={!!blocked}
          onChange={(e) => {
            setFile(e.target.files?.[0]);
            setRefusal(undefined);
          }}
        />
      </div>
      {/* RequestFallback navigates to /sign-in or /no-access. */}
      {problem && (problem.status === 401 || isNoAccessProblem(problem)) ? (
        <RequestFallback error={problem} onRetry={() => setRefusal(undefined)} />
      ) : text ? (
        <InlineAlert title={text} />
      ) : (
        refusal && <UploadRefusal refusal={refusal} associationId={associationId} newVersion={!!previousVersionId} />
      )}
      <div className="flex items-center gap-1">
        <Button type="submit" variant={onCancel ? 'outline' : 'default'} disabled={!!blocked || upload.isPending} aria-describedby={blocked ? `${id}-why` : undefined}>
          {upload.isPending ? t.uploading : previousVersionId ? t.uploadVersion : t.upload}
        </Button>
        {blocked && <InfoHint id={`${id}-why`}>{blocked}</InfoHint>}
        {/* Not while the file is on its way: closing would drop what follows the upload. */}
        {onCancel && (
          <Button type="button" variant="ghost" disabled={upload.isPending} onClick={onCancel}>
            {uk.protocolPage.cancel}
          </Button>
        )}
      </div>
    </form>
  );
}
