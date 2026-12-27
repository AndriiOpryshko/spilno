import { useQueryClient } from '@tanstack/react-query';
import { useRef, useState } from 'react';

import { getDownloadFileUrl, getGetCaseQueryKey, useAddCaseDocument } from '@/api/gen/endpoints/governance/governance';
import type { CaseDocument } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { DateField } from '@/components/ui/date-field';
import { FileField } from '@/components/ui/file-field';
import { InfoHint } from '@/components/ui/info-hint';
import { Label } from '@/components/ui/label';
import { formatDate, uk } from '@/i18n/uk';

import { allowedTypes, checkFile, type ProblemError, type Refusal, UploadRefusal } from './upload-refusal';

// The version number of a document: how many documents lead to it through previous_version_id.
function versionOf(doc: CaseDocument, all: CaseDocument[]) {
  let n = 1;
  let previous = doc.previous_version_id;
  while (previous && n <= all.length) {
    n += 1;
    previous = all.find((d) => d.id === previous)?.previous_version_id ?? null;
  }
  return n;
}

// The documents of a справа with their versions, and the upload of a new one (AC-09, AC-28).
export function CaseDocuments({ associationId, caseId, documents }: { associationId: string; caseId: string; documents: CaseDocument[] }) {
  const queryClient = useQueryClient();
  const formRef = useRef<HTMLFormElement>(null);
  const fileRef = useRef<HTMLInputElement>(null);
  const [file, setFile] = useState<File | undefined>();
  const [refusal, setRefusal] = useState<Refusal | undefined>();
  const [previous, setPrevious] = useState<CaseDocument | undefined>();
  const [documentDate, setDocumentDate] = useState('');
  const upload = useAddCaseDocument();

  const startVersion = (doc: CaseDocument) => {
    setPrevious(doc);
    setRefusal(undefined);
    fileRef.current?.click();
  };
  const resetForm = () => {
    formRef.current?.reset();
    setFile(undefined);
    setPrevious(undefined);
    setDocumentDate('');
    setRefusal(undefined);
  };

  const submit = (e: React.FormEvent) => {
    e.preventDefault();
    setRefusal(undefined);
    if (!file) return setRefusal('choose');
    const refused = checkFile(file);
    if (refused) return setRefusal(refused);
    upload.mutate(
      { associationId, caseId, data: { file, ...(previous && { previous_version_id: previous.id }), ...(documentDate && { document_date: documentDate }) } },
      {
        onSuccess: () => {
          resetForm();
          void queryClient.invalidateQueries({ queryKey: getGetCaseQueryKey(associationId, caseId) });
        },
        onError: (err) => setRefusal((err as ProblemError) ?? {}),
      },
    );
  };

  return (
    <section className="space-y-4" aria-labelledby="case-documents-title">
      <div className="flex items-center gap-1">
        <h2 id="case-documents-title" className="text-lg font-semibold">
          {uk.cases.documentsTitle}
        </h2>
        <InfoHint>{uk.cases.documentsHint}</InfoHint>
      </div>
      {documents.length === 0 ? (
        <p className="text-sm text-muted-foreground">{uk.cases.noDocuments}</p>
      ) : (
        <ul className="overflow-hidden rounded-lg border bg-card">
          {documents.map((d) => (
            <li key={d.id} className="space-y-1 border-b px-4 py-3 last:border-b-0">
              <a className="text-sm font-medium underline" href={getDownloadFileUrl(associationId, d.file.id)}>
                {d.file.original_name}
              </a>
              <p className="text-xs text-muted-foreground">
                {uk.cases.version(versionOf(d, documents))}
                {d.document_date && ` · ${uk.cases.documentDate(formatDate(d.document_date))}`}
              </p>
              <Button type="button" variant="outline" size="sm" aria-label={uk.cases.newVersionFor(d.file.original_name)} onClick={() => startVersion(d)}>
                {uk.cases.newVersion}
              </Button>
            </li>
          ))}
        </ul>
      )}

      <form ref={formRef} onSubmit={submit} className="space-y-3 rounded-lg border bg-card p-4">
        <div className="flex items-center gap-1">
          <h3 className="font-semibold">{previous ? uk.cases.newVersionTitle(previous.file.original_name) : uk.cases.addTitle}</h3>
          {previous && <InfoHint>{uk.cases.newVersionHint}</InfoHint>}
        </div>
        <div className="space-y-2">
          <Label htmlFor="case-document-file">{uk.cases.fileLabel}</Label>
          <FileField
            id="case-document-file"
            ref={fileRef}
            accept={allowedTypes.join(',')}
            onChange={(e) => {
              setFile(e.target.files?.[0]);
              setRefusal(undefined);
            }}
          />
        </div>
        <div className="space-y-2">
          <Label htmlFor="case-document-date">{uk.cases.documentDateLabel}</Label>
          <DateField id="case-document-date" value={documentDate} onChange={(e) => setDocumentDate(e.target.value)} />
        </div>
        {refusal && <UploadRefusal refusal={refusal} associationId={associationId} newVersion={!!previous} />}
        <div className="flex flex-wrap gap-2">
          <Button type="submit" disabled={upload.isPending}>
            {upload.isPending ? uk.cases.adding : previous ? uk.cases.addVersion : uk.cases.addDocument}
          </Button>
          {previous && (
            <Button type="button" variant="ghost" disabled={upload.isPending} onClick={resetForm}>
              {uk.cases.cancelNewVersion}
            </Button>
          )}
        </div>
      </form>
    </section>
  );
}
