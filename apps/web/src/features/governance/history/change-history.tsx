import { useInfiniteQuery } from '@tanstack/react-query';
import { useId } from 'react';

import { getListChangeHistoryQueryKey, listChangeHistory } from '@/api/gen/endpoints/governance/governance';
import type { ChangeHistoryEntry, ChangeHistoryField, ChangeHistoryValue } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { InfoHint } from '@/components/ui/info-hint';
import { isDisabledProblem } from '@/features/governance/association';
import { hundredths } from '@/features/governance/protocols/computed';
import { PageSkeleton, RequestFallback } from '@/features/identity/shell/request-fallback';
import { formatDate, formatDateTime, formatUah, historyFieldLabels, uk } from '@/i18n/uk';

const t = uk.history;

const money = (v: string) => formatUah(Number(v) / 100);
const name = (names: Record<string, string>) => (v: string) => names[v] ?? uk.protocolPage.missingSum;

// Every other field is shown as it came.
const formats: Partial<Record<ChangeHistoryField, (v: string) => string>> = {
  service_fee_kopiyky: money,
  contribution_kopiyky: money,
  net_kopiyky: money,
  vat_kopiyky: money,
  total_kopiyky: money,
  agreement_signed_on: formatDate,
  term_start: formatDate,
  term_end: formatDate,
  document_date: formatDate,
  share_part: (v) => hundredths(Number(v)),
  share_whole: (v) => hundredths(Number(v)),
  position: name(uk.association.roster.position),
  kind: name(uk.documents.kind),
};

// Marks: only `true` is kept, so null is «Ні».
const flags: readonly ChangeHistoryField[] = ['has_managing_company', 'company_manages_fund', 'net_confirmed', 'vat_confirmed', 'total_confirmed', 'layout_default'];

function text(field: ChangeHistoryField, value: string | null) {
  if (flags.includes(field)) return value === 'true' ? t.yes : t.no;
  if (!value) return uk.protocolPage.missingSum;
  return formats[field]?.(value) ?? value;
}

export function ChangeHistory({ associationId }: { associationId: string }) {
  const titleId = useId();
  const history = useInfiniteQuery({
    queryKey: [...getListChangeHistoryQueryKey(associationId), 'pages'],
    queryFn: ({ pageParam }) => listChangeHistory(associationId, pageParam ? { cursor: pageParam } : undefined),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.data.next_cursor ?? undefined,
    retry: false,
    // Saves elsewhere do not invalidate this list: every opening of the tab reads it again.
    refetchOnMount: 'always',
  });

  // The layout owns the suspended notice of a вимкнене ОСББ.
  if (isDisabledProblem(history.error)) return null;
  // A failed next page keeps the list. A later read holds the old error until it answers.
  if (history.error && !history.isFetchNextPageError && !history.isFetching) {
    return <RequestFallback error={history.error} onRetry={() => void history.refetch()} />;
  }
  if (!history.data) return <PageSkeleton />;

  const entries = history.data.pages.flatMap((page) => page.data.items);
  return (
    <section aria-labelledby={titleId} className="space-y-4">
      <div className="flex items-center gap-1">
        <h2 id={titleId} className="text-lg font-semibold">
          {t.title}
        </h2>
        <InfoHint>{t.hint}</InfoHint>
      </div>
      {entries.length === 0 ? (
        <p className="text-muted-foreground">{t.empty}</p>
      ) : (
        <ol className="space-y-3">
          {entries.map((entry) => (
            <Entry key={entry.id} entry={entry} />
          ))}
        </ol>
      )}
      {history.isFetchNextPageError ? (
        // Takes a 401 and a lost access away from the list itself.
        <RequestFallback error={history.error} onRetry={() => void history.fetchNextPage()} />
      ) : (
        history.hasNextPage && (
          // Any read in flight: fetchNextPage would cancel the one on opening and hide the newest entries.
          <Button variant="outline" disabled={history.isFetching} onClick={() => void history.fetchNextPage()}>
            {history.isFetchingNextPage ? t.loadingMore : t.more}
          </Button>
        )
      )}
    </section>
  );
}

function Entry({ entry }: { entry: ChangeHistoryEntry }) {
  const { section, action, subject, changes, changed_by_name: by, changed_by_email: email } = entry;
  const has = (field: ChangeHistoryField, side: 'old' | 'new') => changes.some((c) => c.field === field && c[side] !== null);
  const newVersion = section === 'document' && action === 'created' && has('file_name', 'old');
  const split = section === 'document' && action === 'deleted' && has('split_into', 'new');
  const heading = newVersion ? t.newVersion : split ? t.split : t.headings[section][action];
  // A new version under the same file name has no name to tell apart.
  const shown = newVersion ? changes.filter((c) => c.old !== c.new) : changes;
  const who = [by ?? t.admin, email].filter(Boolean).join(' · ');

  const value = ({ field, old, new: next }: ChangeHistoryValue) => {
    if (action === 'changed' || newVersion) {
      return (
        <>
          <dd>
            <span className="text-muted-foreground">{t.old}: </span>
            {text(field, old)}
          </dd>
          <dd>
            <span className="text-muted-foreground">{t.new}: </span>
            {text(field, next)}
          </dd>
        </>
      );
    }
    // A split is a deletion that says what came of the file.
    return <dd>{text(field, action === 'created' || field === 'split_into' ? next : old)}</dd>;
  };

  return (
    <li className="space-y-2 rounded-md border p-3 text-sm wrap-anywhere">
      <div className="space-y-1">
        <h3 className="text-base font-semibold">{heading}</h3>
        {subject && <p className="font-medium">{subject}</p>}
        <p className="text-muted-foreground">
          <time dateTime={entry.changed_at}>{formatDateTime(entry.changed_at)}</time> · {who}
        </p>
      </div>
      {shown.length > 0 && (
        <dl className="space-y-2">
          {shown.map((change) => (
            <div key={change.field} className="whitespace-pre-line">
              <dt className="font-medium">{historyFieldLabels[change.field]}</dt>
              {value(change)}
            </div>
          ))}
        </dl>
      )}
    </li>
  );
}
