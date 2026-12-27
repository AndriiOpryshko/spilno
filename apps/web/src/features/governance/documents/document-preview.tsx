import { useCallback } from 'react';

import { getDownloadFileUrl, useDownloadFile } from '@/api/gen/endpoints/governance/governance';
import type { FileRef } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';
import { uk } from '@/i18n/uk';

import { InlineAlert } from '../inline-alert';
import { allowedTypes } from '../upload-refusal';

const t = uk.documents;

// The file beside its card (AC-54): the bytes shown from a blob: URL typed by the media type the server sniffed,
// so an upload never runs as a page of spilno (ADR-0019).
export function DocumentPreview({ associationId, file }: { associationId: string; file: FileRef }) {
  // A browser without a PDF viewer leaves the frame blank and downloads the file on its own.
  const showable = allowedTypes.includes(file.media_type) && !(file.media_type === 'application/pdf' && navigator.pdfViewerEnabled === false);
  // A stored file never changes.
  const query = useDownloadFile(associationId, file.id, { query: { enabled: showable, retry: false, staleTime: Infinity } });
  const bytes = query.data?.data;

  // The URL lives exactly as long as the element that shows it.
  const attach = useCallback(
    (element: HTMLIFrameElement | HTMLImageElement | null) => {
      if (!element || !bytes) return;
      const url = URL.createObjectURL(new Blob([bytes], { type: file.media_type }));
      // Chromium's PDF viewer opens its thumbnails by default, leaving the page too small to read beside the card.
      element.src = file.media_type === 'application/pdf' ? `${url}#navpanes=0` : url;
      return () => URL.revokeObjectURL(url);
    },
    [bytes, file.media_type],
  );

  return (
    <section aria-label={t.preview} className="min-w-0 space-y-3">
      {!showable || (query.isError && !bytes) ? (
        <InlineAlert
          title={t.previewFailed}
          action={
            showable && (
              <Button variant="outline" size="sm" onClick={() => void query.refetch()}>
                {t.previewRetry}
              </Button>
            )
          }
        />
      ) : !bytes ? (
        <div aria-busy>
          <span className="sr-only">{t.previewLoading}</span>
          <Skeleton className="h-[50svh] w-full rounded-lg" />
        </div>
      ) : file.media_type === 'application/pdf' ? (
        <iframe key={file.id} ref={attach} title={file.original_name} className="h-[75svh] w-full rounded-lg border bg-card" />
      ) : (
        <img key={file.id} ref={attach} alt={file.original_name} className="w-full rounded-lg border bg-card" />
      )}
      <a className="inline-block text-sm underline" href={getDownloadFileUrl(associationId, file.id)}>
        {t.download}
      </a>
    </section>
  );
}
