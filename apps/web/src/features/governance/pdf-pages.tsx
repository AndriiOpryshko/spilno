// The pages of a PDF drawn on the screen (ADR-0025). Unlike a frame, it keeps the place after a refresh and works on phones.
import { cn } from 'cn';
import { useEffect, useState } from 'react';

import { Button } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';
import { isNoAccessProblem } from '@/features/identity/shell/entry';
import { RequestFallback } from '@/features/identity/shell/request-fallback';
import { uk } from '@/i18n/uk';

import { InlineAlert } from './inline-alert';
import type { ProblemError } from './upload-refusal';

const t = uk.pdfPages;

// Loaded only when there is a PDF to draw. The legacy build: the modern one needs browsers newer than many phones.
// This version never evaluates code from a PDF, so there is no option to switch that off.
export async function loadPdfjs() {
  const [pdfjs, worker] = await Promise.all([import('pdfjs-dist/legacy/build/pdf.mjs'), import('pdfjs-dist/legacy/build/pdf.worker.min.mjs?url')]);
  pdfjs.GlobalWorkerOptions.workerSrc = worker.default;
  return pdfjs;
}

interface PdfPagesProps {
  // Any query that answers with a PDF: a generated hook as it is.
  query: { data?: { data: Blob }; error: unknown; isFetching: boolean; refetch: () => unknown };
  // Names the scrolling region.
  label: string;
  // Refusal words by the code of the problem; the server's own text is never shown.
  words?: Record<string, string>;
  // Sizes the scrolling region.
  className?: string;
}

export function PdfPages({ query, label, words, className }: PdfPagesProps) {
  const { error, isFetching, refetch } = query;
  const blob = query.data?.data;
  const [pages, setPages] = useState<HTMLDivElement | null>(null);
  const [width, setWidth] = useState(0);
  const [attempt, setAttempt] = useState(0);
  // The element that has pages in it, and the PDF that could not be drawn.
  const [drawnIn, setDrawnIn] = useState<HTMLDivElement>();
  const [broken, setBroken] = useState<Blob>();

  const has = !!blob;
  useEffect(() => {
    // Nothing to measure for before there is a PDF.
    if (!pages || !has) return;
    // A hidden tab measures nothing: the last width stays.
    const observer = new ResizeObserver(([entry]) => {
      const next = Math.round(entry!.contentRect.width);
      if (next > 0) setWidth(next);
    });
    observer.observe(pages);
    return () => observer.disconnect();
  }, [pages, has]);

  useEffect(() => {
    if (!pages || !blob || !width) return;
    let stale = false;
    let destroy = () => {};
    const draw = async () => {
      const pdfjs = await loadPdfjs();
      const data = await blob.arrayBuffer();
      if (stale) return;
      const task = pdfjs.getDocument({ data, verbosity: 0 });
      // Also stops a page being rendered.
      destroy = () => void task.destroy();
      try {
        const file = await task.promise;
        const made: HTMLElement[] = [];
        for (let n = 1; n <= file.numPages; n++) {
          const page = await file.getPage(n);
          const scale = (width / page.getViewport({ scale: 1 }).width) * (window.devicePixelRatio || 1);
          const viewport = page.getViewport({ scale });
          const canvas = document.createElement('canvas');
          canvas.width = Math.floor(viewport.width);
          canvas.height = Math.floor(viewport.height);
          canvas.className = 'block h-auto w-full bg-white shadow-md';
          canvas.setAttribute('aria-hidden', 'true');
          await page.render({ canvas, viewport }).promise;
          // The words for a screen reader, in one node: the pages themselves are pictures.
          const words = document.createElement('p');
          words.className = 'sr-only whitespace-pre-line';
          words.textContent = (await page.getTextContent()).items.map((i) => ('str' in i ? i.str + (i.hasEOL ? '\n' : '') : '')).join('');
          const sheet = document.createElement('div');
          sheet.setAttribute('role', 'group');
          sheet.setAttribute('aria-label', t.page(n, file.numPages));
          sheet.append(canvas, words);
          made.push(sheet);
        }
        if (stale) return;
        // All at once, so the scroll place holds and the old pages stay until the new are ready.
        pages.replaceChildren(...made);
        setDrawnIn(pages);
        setBroken(undefined);
      } finally {
        destroy();
      }
    };
    draw().catch(() => {
      // Nothing is logged: the message may quote the document.
      if (!stale) setBroken(blob);
    });
    return () => {
      stale = true;
      destroy();
    };
  }, [pages, blob, width, attempt]);

  const retry = () => {
    setBroken(undefined);
    setAttempt((a) => a + 1);
    void refetch();
  };
  const again = (
    <Button type="button" variant="outline" onClick={retry}>
      {uk.association.retry}
    </Button>
  );

  const { status, info } = (error ?? {}) as ProblemError;
  if (status === 401 || (error && isNoAccessProblem(error))) return <RequestFallback error={error} onRetry={retry} />;
  const title = error
    ? info?.code === 'identity.association_disabled'
      ? uk.association.disabled(info.detail ?? '')
      : (words?.[info?.code ?? ''] ?? t.failed)
    : broken && broken === blob
      ? t.failed
      : undefined;
  // A refusal takes the pages off the screen; after a network or server failure the last ones stay.
  const refused = status !== undefined && status < 500;
  const drawn = !!pages && drawnIn === pages;

  return (
    <div className="space-y-2">
      {title && <InlineAlert title={title} action={again} />}
      {!refused && (
        <>
          <p role="status" className="text-[13px] text-muted-foreground empty:sr-only">
            {drawn && isFetching ? t.updating : null}
          </p>
          <div
            role="region"
            aria-label={label}
            tabIndex={0}
            className={cn('overflow-y-auto rounded-md outline-none [scrollbar-gutter:stable] focus-visible:ring-2 focus-visible:ring-ring', className)}
          >
            {!drawn && !title && (
              <div aria-busy>
                <span className="sr-only">{t.loading}</span>
                <Skeleton className="aspect-[210/297] w-full" />
              </div>
            )}
            <div ref={setPages} className="space-y-3" />
          </div>
        </>
      )}
    </div>
  );
}
