import { useCallback, useState } from 'react';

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
export function DocumentPreview({ associationId, file, label = t.preview }: { associationId: string; file: FileRef; label?: string }) {
  // A browser without a PDF viewer leaves the frame blank and downloads the file on its own.
  const showable = allowedTypes.includes(file.media_type) && !(file.media_type === 'application/pdf' && navigator.pdfViewerEnabled === false);
  // A stored file never changes.
  const query = useDownloadFile(associationId, file.id, { query: { enabled: showable, retry: false, staleTime: Infinity } });
  const bytes = query.data?.data;
  // The id of the image the browser could not decode, so another file starts afresh.
  const [brokenId, setBrokenId] = useState<string>();
  const broken = brokenId === file.id;

  // The URL lives exactly as long as the element that shows it.
  const attach = useCallback(
    (element: HTMLIFrameElement | HTMLImageElement | null) => {
      if (!element || !bytes) return;
      const url = URL.createObjectURL(new Blob([bytes], { type: file.media_type }));
      // Chromium's PDF viewer: its thumbnails leave the page too small, and its toolbar is wider than the frame at common window sizes and scrolls sideways.
      element.src = file.media_type === 'application/pdf' ? `${url}#navpanes=0&toolbar=0` : url;
      return () => URL.revokeObjectURL(url);
    },
    [bytes, file.media_type],
  );

  return (
    // From lg up it is as tall as the window under the top bar and stays there while the fields scroll.
    <section aria-label={label} className="min-w-0 space-y-3 lg:sticky lg:top-8 lg:flex lg:h-[calc(100svh-7rem)] lg:flex-col lg:self-start">
      {!showable || broken || (query.isError && !bytes) ? (
        <InlineAlert
          title={t.previewFailed}
          action={
            showable && !broken && (
              <Button variant="outline" size="sm" onClick={() => void query.refetch()}>
                {t.previewRetry}
              </Button>
            )
          }
        />
      ) : !bytes ? (
        <div aria-busy className="lg:min-h-0 lg:flex-1">
          <span className="sr-only">{t.previewLoading}</span>
          <Skeleton className="h-[50svh] w-full rounded-lg lg:h-full" />
        </div>
      ) : file.media_type === 'application/pdf' ? (
        <iframe key={file.id} ref={attach} title={file.original_name} className="h-[75svh] w-full rounded-lg border bg-card lg:h-auto lg:min-h-0 lg:flex-1" />
      ) : (
        // A tall photo scrolls inside its box, so the box takes the keyboard focus.
        <div key={file.id} role="group" aria-label={file.original_name} tabIndex={0} className="overflow-hidden rounded-lg border bg-card lg:min-h-0 lg:overflow-y-auto">
          <img ref={attach} alt={file.original_name} className="w-full" onError={() => setBrokenId(file.id)} />
        </div>
      )}
      <a className="inline-block text-sm underline lg:self-start" href={getDownloadFileUrl(associationId, file.id)}>
        {t.download}
      </a>
    </section>
  );
}
