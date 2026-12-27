// A file that holds several documents (US-16, AC-78–AC-81, ADR-0022): the offer to cut it by pages, and the links
// between the documents it became.
import { useQueries, useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate, useRouter } from '@tanstack/react-router';
import { useId, useState } from 'react';

import { getGetDocumentQueryKey, getGetDocumentQueryOptions, useSplitDocument } from '@/api/gen/endpoints/governance/governance';
import type { DocumentReading, DocumentReadingPart, LibraryDocumentDetail } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { InfoHint } from '@/components/ui/info-hint';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { AssociationProblemNotice } from '@/features/identity/association/suspended-notice';
import { RequestFallback } from '@/features/identity/shell/request-fallback';
import { boardOnlyText } from '@/features/identity/shell/use-rights';
import { formatUah, uk } from '@/i18n/uk';

import { InlineAlert } from '../inline-alert';
import type { ProblemError } from '../upload-refusal';
import { cardRefusal } from './amounts';
import { documentTitle, forgetDocument, refreshDocuments } from './shared';

const t = uk.documents;
const s = t.parts;

type Range = { first: string; last: string };

// The pages of a range, or undefined when the file has no such range.
const rangeOf = ({ first, last }: Range, pages: number) => {
  const [from, to] = [Number(first), Number(last)];
  return Number.isInteger(from) && Number.isInteger(to) && from >= 1 && from <= to && to <= pages ? { first_page: from, last_page: to } : undefined;
};

const partName = (part: DocumentReadingPart) =>
  [part.kind ? t.kind[part.kind] : s.noKind, part.number ? `№ ${part.number}` : s.noNumber].join(' ');

// Key it by the reading: moved borders survive a refetch and belong to that reading only.
export function SplitOffer({
  associationId,
  detail,
  reading,
  protocol,
  typed,
  busy,
  onStart,
  onLoadCurrent,
}: {
  associationId: string;
  detail: LibraryDocumentDetail;
  reading: DocumentReading;
  protocol?: string;
  // Something typed in the card form is not saved.
  typed: boolean;
  // Something else of this card is on its way, or this split.
  busy: boolean;
  onStart: () => void;
  onLoadCurrent: () => void;
}) {
  const id = useId();
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const router = useRouter();
  const [open, setOpen] = useState(true);
  const [ranges, setRanges] = useState<Range[]>(() => reading.parts.map((p) => ({ first: String(p.first_page), last: String(p.last_page) })));

  const split = useSplitDocument({
    mutation: {
      // On the hook: the original is forgotten also when the person has left during the split.
      onSuccess: async ({ data }) => {
        for (const document of data.items) {
          queryClient.setQueryData(getGetDocumentQueryKey(associationId, document.id), { data: document, status: 200 });
        }
        if (router.state.location.pathname.endsWith(`/documents/${detail.id}`)) {
          // The original's page is left first, or dropping its cache entry would read it again.
          await navigate({
            to: '/o/$associationId/documents/$documentId',
            params: { associationId, documentId: data.items[0]!.id },
            search: { protocol, split: data.items.map((d) => d.id).join(',') },
            replace: true,
            ignoreBlocker: true,
          });
        }
        await forgetDocument(queryClient, associationId, detail.id);
      },
      // Without a known answer the split may have happened: everything is read again.
      onError: (error: unknown) => {
        const { status, info } = error as ProblemError;
        if (!status || (status >= 500 && !s.refusal[info?.code ?? ''])) void refreshDocuments(queryClient, associationId);
      },
    },
  });

  const pages = reading.page_count;
  const versions = detail.versions.length > 1;
  const splittable = pages !== null && !versions;
  const valid = ranges.map((range) => rangeOf(range, pages ?? 0));
  const allValid = valid.every((r) => r !== undefined);
  const missing = allValid
    ? Array.from({ length: pages ?? 0 }, (_, i) => i + 1).filter((page) => !valid.some((r) => r!.first_page <= page && page <= r!.last_page))
    : [];
  const problem = !allValid ? s.fixRanges : missing.length > 0 ? s.missingPages(missing.join(', ')) : undefined;

  const failed = split.error as ProblemError | null;
  const { gone, code, named } = cardRefusal(failed);
  const refusal = (() => {
    if (!failed) return undefined;
    if (code === 'identity.association_disabled') return uk.association.disabled(failed.info?.detail ?? '');
    if (boardOnlyText(failed)) return boardOnlyText(failed);
    if (s.refusal[code]) return s.refusal[code];
    if (failed.status === 404) return t.notFound;
    if (named.includes('reading_id')) return s.newerReading;
    if (named.includes('parts')) return s.badPages;
    return failed.status === 422 ? t.invalid : s.failed;
  })();
  const stale = code === 'governance.document_card_conflict' || code === 'governance.document_superseded' || named.includes('reading_id');

  const submit = (e: React.FormEvent) => {
    e.preventDefault();
    if (busy || problem) return;
    onStart();
    split.mutate({ associationId, documentId: detail.id, data: { reading_id: reading.id, card_revision: detail.card.revision, parts: valid.map((r) => r!) } });
  };
  const move = (index: number, patch: Partial<Range>) => setRanges((all) => all.map((r, i) => (i === index ? { ...r, ...patch } : r)));

  return (
    <section aria-labelledby={`${id}-title`} className="space-y-3 rounded-lg border bg-muted p-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 id={`${id}-title`} className="font-semibold">
          {s.title(reading.parts.length)}
        </h2>
        <Button type="button" size="sm" variant="ghost" aria-expanded={open} onClick={() => setOpen(!open)}>
          {open ? s.close : s.show}
        </Button>
      </div>
      {open && (
        <form noValidate onSubmit={submit} className="space-y-3">
          <ol className="space-y-3">
            {reading.parts.map((part, i) => {
              const range = ranges[i]!;
              const moved = range.first !== String(part.first_page) || range.last !== String(part.last_page);
              const wrong = splittable && !valid[i];
              const described = [wrong && `${id}-${i}-wrong`, splittable && moved && `${id}-${i}-moved`, splittable && missing.length > 0 && `${id}-problem`].filter(Boolean).join(' ');
              const page = (key: keyof Range, label: string) => (
                <div className="grid gap-1.5">
                  <Label htmlFor={`${id}-${i}-${key}`}>
                    <span className="sr-only">{s.document(i + 1)}, </span>
                    {label}
                  </Label>
                  <Input
                    id={`${id}-${i}-${key}`}
                    type="number"
                    inputMode="numeric"
                    min={1}
                    max={pages!}
                    className="w-24 bg-card"
                    disabled={busy}
                    aria-invalid={wrong || undefined}
                    aria-describedby={described || undefined}
                    value={range[key]}
                    onChange={(e) => move(i, { [key]: e.target.value })}
                  />
                </div>
              );
              return (
                <li key={i} className="space-y-2 rounded-md border bg-card p-3">
                  <p className="font-medium break-words">
                    {i + 1}. {partName(part)}
                  </p>
                  <p className="text-[13px] break-words text-muted-foreground">
                    {[part.total_kopiyky === null ? s.noSum : t.total(formatUah(part.total_kopiyky / 100)), part.counterparty ?? s.noCounterparty].join(' · ')}
                  </p>
                  {splittable ? (
                    <div className="flex flex-wrap gap-3">
                      {page('first', s.from)}
                      {page('last', s.to)}
                    </div>
                  ) : (
                    <p className="text-[13px]">{s.pages(part.first_page, part.last_page)}</p>
                  )}
                  {wrong && (
                    <p id={`${id}-${i}-wrong`} className="text-[13px] text-destructive">
                      {s.wrongRange(pages!)}
                    </p>
                  )}
                  {splittable && moved && (
                    <p id={`${id}-${i}-moved`} className="text-[13px]">
                      {s.moved}
                    </p>
                  )}
                </li>
              );
            })}
          </ol>
          {!splittable ? (
            <p className="text-sm">{versions ? s.hasVersions : s.cannotCut}</p>
          ) : (
            <>
              <div className="flex items-start gap-1">
                <p className="text-[13px]">
                  {s.consequence}
                  {(detail.card.revision > 0 || typed) && ` ${s.cardGoes}`}
                </p>
                <InfoHint>{s.hint}</InfoHint>
              </div>
              {problem && (
                <p id={`${id}-problem`} role="status" className="text-[13px] text-destructive">
                  {problem}
                </p>
              )}
              {gone && <RequestFallback error={failed} onRetry={() => split.reset()} />}
              {!gone && code === 'governance.drive_not_connected' && <AssociationProblemNotice error={failed!} associationId={associationId} />}
              {!gone && code !== 'governance.drive_not_connected' && refusal && (
                <InlineAlert
                  title={refusal}
                  action={
                    stale && (
                      <Button
                        type="button"
                        size="sm"
                        variant="outline"
                        onClick={() => {
                          split.reset();
                          onLoadCurrent();
                        }}
                      >
                        {t.loadCurrent}
                      </Button>
                    )
                  }
                />
              )}
              <Button type="submit" disabled={busy || !!problem} aria-describedby={problem ? `${id}-problem` : undefined}>
                {split.isPending ? s.splitting : s.split}
              </Button>
            </>
          )}
        </form>
      )}
    </section>
  );
}

// The other documents the same file became (AC-79). One that is gone or cannot be read is left out.
export function SplitSiblings({ associationId, documentId, split, protocol }: { associationId: string; documentId: string; split: string[]; protocol?: string }) {
  const queries = useQueries({ queries: split.map((other) => getGetDocumentQueryOptions(associationId, other, { query: { retry: false } })) });
  const found = queries.flatMap((query, i) => {
    const document = query.isError ? undefined : query.data?.data;
    // Until a card is saved, the type and the number are the model's.
    return document ? [{ id: document.id, at: i + 1, name: documentTitle(document.card.revision ? document : { card: document.reading ?? document.card, file: document.file }) }] : [];
  });
  const others = found.filter((d) => d.id !== documentId);
  if (others.length === 0) return null;
  return (
    <nav aria-label={s.siblings} className="text-sm">
      <p className="text-muted-foreground">{s.siblings}</p>
      <ul className="flex flex-wrap gap-x-4 gap-y-1">
        {others.map((d) => (
          <li key={d.id}>
            <Link className="underline" to="/o/$associationId/documents/$documentId" params={{ associationId, documentId: d.id }} search={{ protocol, split: split.join(',') }}>
              {found.some((other) => other.id !== d.id && other.name === d.name) ? `${d.name} (${d.at})` : d.name}
            </Link>
          </li>
        ))}
      </ul>
    </nav>
  );
}
