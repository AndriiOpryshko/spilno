// The window after a split (AC-82, ADR-0022): every new document with its card and pages, and one press that saves the
// cards and confirms their sums. Each document is saved and confirmed by itself, so a refusal stops no other.
import { useIsMutating, useQueries, useQueryClient } from '@tanstack/react-query';
import { Link, useParams } from '@tanstack/react-router';
import { useCallback, useEffect, useId, useRef, useState } from 'react';
import { flushSync } from 'react-dom';

import {
  getGetDocumentQueryOptions,
  getReadDocumentMutationKey,
  type ReadDocumentMutationVariables,
  useConfirmDocumentAmount,
  useSaveDocumentCard,
} from '@/api/gen/endpoints/governance/governance';
import type { DocumentCard, LibraryDocumentDetail } from '@/api/gen/model';
import { TopBar } from '@/components/app-shell';
import { Button } from '@/components/ui/button';
import { InfoHint } from '@/components/ui/info-hint';
import { Skeleton } from '@/components/ui/skeleton';
import { isNoAccessProblem } from '@/features/identity/shell/entry';
import { RequestFallback } from '@/features/identity/shell/request-fallback';
import { useRights } from '@/features/identity/shell/use-rights';
import { formatUah, uk } from '@/i18n/uk';

import { isDisabledProblem, useAssociationName } from '../association';
import { InlineAlert } from '../inline-alert';
import { LeaveDialog, useLeaveBlocker } from '../leave-guard';
import type { ProblemError } from '../upload-refusal';
import { amounts, applyReading, cardRefusal, codeError, fromCard, readAmount, toInput, unreadFields } from './amounts';
import { CardForm } from './card-form';
import { DocumentPreview } from './document-preview';
import { changes, type Draft } from './reading';
import { documentTitle, StateBadge, storeDocument } from './shared';

const t = uk.documents;
const w = t.window;

// A card nobody has saved opens filled with what the model read in it (AC-79), nothing saved.
function prefilled({ card, reading, superseded }: LibraryDocumentDetail): Draft | undefined {
  if (superseded || card.revision > 0 || !reading?.unsaved || reading.parts.length > 0) return undefined;
  const values = applyReading(fromCard(card), reading, 'all');
  return changes(fromCard(card), values) ? { base: card, values, reading, auto: values } : undefined;
}

// What the press would do with one card, from the server's card and what is on screen: nothing else is remembered.
function planOf({ card }: LibraryDocumentDetail, draft: Draft | undefined) {
  const values = draft?.values ?? fromCard(card);
  const [net, vat, total] = amounts.map((name) => readAmount(values[name]));
  const bad = [net, vat, total].includes(undefined);
  const badCode = !!codeError(values.counterparty_code);
  const saved = card.revision > 0 && !changes(fromCard(card), values);
  // A card that was never saved may carry the date of the upload: that alone is not a card to save (AC-82).
  const untouched = !draft?.reading && !changes(fromCard(card), values);
  const empty = card.revision === 0 && (untouched || Object.values(values).every((value) => !value.trim()));
  const mismatch = net != null && vat != null && total != null && net + vat !== total;
  const confirmed = saved && card.amounts_state === 'confirmed';
  return {
    values,
    net,
    vat,
    total,
    bad,
    badCode,
    saved,
    empty,
    mismatch,
    confirmed,
    save: !saved && !empty,
    confirm: !empty && !confirmed && !bad && !badCode && total != null && !mismatch,
    // Nothing is left to do here: the form gives way to a summary.
    finished: saved && (confirmed || total === null),
  };
}

function planText(plan: ReturnType<typeof planOf>) {
  if (plan.bad) return w.badAmount;
  if (plan.empty) return w.emptyCard;
  if (plan.badCode) return w.badCode;
  if (plan.confirm) {
    const sums = [
      t.total(formatUah(plan.total! / 100)),
      plan.net != null && `${t.amount.net} ${formatUah(plan.net / 100)}`,
      plan.vat != null && `${t.amount.vat} ${formatUah(plan.vat / 100)}`,
    ];
    return `${sums.filter(Boolean).join(', ')}: ${plan.saved ? w.willConfirm : w.willSaveConfirm}`;
  }
  if (plan.confirmed) return w.confirmed;
  if (plan.saved) return w.unconfirmed;
  return plan.mismatch ? w.mismatch : w.noSum;
}

export function SplitWindow({ ids, protocol }: { ids: string[]; protocol?: string }) {
  const { associationId } = useParams({ from: '/o/$associationId' });
  const associationName = useAssociationName(associationId);
  const queryClient = useQueryClient();
  const { canEdit } = useRights(associationId);
  const uid = useId();
  const queries = useQueries({ queries: ids.map((id) => getGetDocumentQueryOptions(associationId, id, { query: { retry: false } })) });
  const [drafts, setDrafts] = useState<Record<string, Draft | undefined>>({});
  const [errors, setErrors] = useState<Record<string, unknown>>({});
  const [unread, setUnread] = useState<Record<string, string[]>>({});
  const [pressing, setPressing] = useState(false);
  const [result, setResult] = useState('');
  // The session or the access went during the press.
  const [lost, setLost] = useState<unknown>();
  // The person has left: nothing more is sent under their name.
  const stopped = useRef(false);
  useEffect(
    () => () => {
      stopped.current = true;
    },
    [],
  );
  const save = useSaveDocumentCard();
  const confirm = useConfirmDocumentAmount();
  const reading =
    useIsMutating({
      mutationKey: getReadDocumentMutationKey(),
      predicate: (m) => ids.includes((m.state.variables as ReadDocumentMutationVariables | undefined)?.documentId ?? ''),
    }) > 0;
  // After a split the pressed button is gone: the cursor goes to the name of the window.
  const focusTitle = useCallback((element: HTMLHeadingElement | null) => element?.focus(), []);

  const items = ids.map((id, i) => {
    const query = queries[i]!;
    const status = (query.error as ProblemError | null)?.status;
    // A document that is gone is not shown from the cache.
    const detail = status === 404 ? undefined : query.data?.data;
    const draft = detail && (drafts[id] ?? (canEdit ? prefilled(detail) : undefined));
    return { id, query, gone: status === 404, detail, draft, plan: detail && !detail.superseded ? planOf(detail, draft) : undefined };
  });
  // Until a card is saved, the type and the number are the model's.
  const titles = items.map(({ detail }) =>
    detail ? documentTitle(detail.card.revision ? detail : { card: detail.reading ?? detail.card, file: detail.file }) : t.parts.noKind,
  );
  const names = titles.map((title, i) => (titles.indexOf(title) === titles.lastIndexOf(title) ? title : `${title} (${i + 1})`));

  const disabled = items.some(({ query }) => isDisabledProblem(query.error));
  const refused = items.find(({ query }) => (query.error as ProblemError | null)?.status === 401 || isNoAccessProblem(query.error));
  const loading = items.some(({ query }) => query.isPending);
  const none = items.every((item) => item.gone);
  const sendable = items.filter((item) => item.plan && (item.plan.save || item.plan.confirm));
  // Every card that can be shown is saved and the press has nothing left.
  const allDone =
    canEdit && !loading && sendable.length === 0 && items.some((item) => item.plan) && items.every((item) => item.gone || item.detail?.superseded || item.plan?.saved);
  const why = reading ? t.waitReading : loading ? t.readBusy : sendable.length === 0 ? w.nothing : undefined;

  const unsaved = () =>
    pressing ||
    items.some(({ detail, draft, plan }) => !!detail && !!draft && !!plan && changes(fromCard(detail.card), draft.values) && (!draft.auto || changes(draft.auto, draft.values)));
  const blocker = useLeaveBlocker(unsaved);

  const sectionId = (id: string) => `${uid}-${id}`;
  const back = (variant: 'default' | 'outline') => (
    <Button variant={variant} asChild>
      {protocol ? (
        <Link to="/o/$associationId/protocols/$protocolId" params={{ associationId, protocolId: protocol }}>
          {t.backToProtocol}
        </Link>
      ) : (
        <Link to="/o/$associationId/documents" params={{ associationId }}>
          {uk.nav.documents}
        </Link>
      )}
    </Button>
  );

  const press = async () => {
    setErrors({});
    setResult('');
    // Everything is checked before anything is sent.
    const bad: Record<string, string[]> = {};
    for (const { id, plan } of items) {
      if (!plan) continue;
      const fields = unreadFields(plan.values, window.document.getElementById(sectionId(id)));
      if (fields.length > 0) bad[id] = fields;
    }
    const broken = Object.keys(bad);
    flushSync(() => setUnread(bad));
    if (broken.length > 0) {
      window.document.getElementById(sectionId(broken[0]!))?.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus();
      return;
    }
    const todo = items.flatMap((item, i) => (item.detail && item.plan && (item.plan.save || item.plan.confirm) ? [{ ...item, detail: item.detail, plan: item.plan, name: names[i]! }] : []));
    // What is on screen stays there, whatever a refetch brings.
    setDrafts((all) => ({ ...all, ...Object.fromEntries(todo.map((item) => [item.id, item.draft])) }));
    stopped.current = false;
    setPressing(true);
    const confirmedNames: string[] = [];
    const savedNames: string[] = [];
    const failed: { id: string; name: string }[] = [];
    for (const { id, query, detail, draft, plan, name } of todo) {
      if (stopped.current) break;
      // A write, answered with the card it left. When the answer is lost, the server's card counts as that answer if
      // it holds what was typed and `landed` agrees; with what was typed the next press goes on from there.
      const write = async (send: () => Promise<{ data: LibraryDocumentDetail }>, landed: (card: DocumentCard) => boolean) => {
        const forget = () => setDrafts((all) => ({ ...all, [id]: undefined }));
        let response: { data: LibraryDocumentDetail };
        try {
          response = await send();
        } catch (error) {
          const { status } = error as ProblemError;
          // A refusal is an answer. A card somebody else changed keeps the old revision and is refused.
          if (status && status < 500) throw error;
          const again = await query.refetch();
          if (again.isError || !again.data || changes(fromCard(again.data.data.card), plan.values)) throw error;
          forget();
          if (!landed(again.data.data.card)) throw error;
          response = again.data;
        }
        storeDocument(queryClient, associationId, response);
        forget();
        return response.data.card;
      };
      try {
        const sentRevision = (draft?.base ?? detail.card).revision;
        let card = detail.card;
        if (plan.save) {
          card = await write(
            () => save.mutateAsync({ associationId, documentId: id, data: toInput(draft?.base ?? detail.card, plan.values, draft?.reading?.id) }),
            // To go on to the confirmation, this save has to be the only change since.
            (now) => now.revision > sentRevision && (!plan.confirm || now.amounts_state === 'confirmed' || now.revision === sentRevision + 1),
          );
        }
        if (plan.confirm) {
          if (card.amounts_state !== 'confirmed') {
            if (stopped.current) break;
            // The revision that save returned: only what the person saw is confirmed.
            await write(
              () => confirm.mutateAsync({ associationId, documentId: id, data: { card_revision: card.revision, amount: 'all' } }),
              (now) => now.amounts_state === 'confirmed',
            );
          }
          confirmedNames.push(name);
        } else savedNames.push(name);
      } catch (error) {
        if (cardRefusal(error).gone) {
          setPressing(false);
          return setLost(error);
        }
        setErrors((all) => ({ ...all, [id]: error }));
        failed.push({ id, name });
      }
    }
    if (stopped.current) return setPressing(false);
    flushSync(() => {
      setPressing(false);
      setResult(
        [
          confirmedNames.length > 0 && w.resultConfirmed(confirmedNames.join(', ')),
          savedNames.length > 0 && w.resultSaved(savedNames.join(', ')),
          failed.length > 0 && w.resultFailed(failed.map((f) => f.name).join(', ')),
        ]
          .filter(Boolean)
          .join(' '),
      );
    });
    // The first refused document, else the end of the window: the pressed button may be gone.
    window.document.getElementById(failed[0] ? `${sectionId(failed[0].id)}-title` : `${uid}-end`)?.focus();
  };

  const card = ({ id, query, gone, detail, draft, plan }: (typeof items)[number]) => {
    if (gone) return <p className="text-sm">{t.notFound}</p>;
    if (!detail) {
      return query.isPending ? (
        <div aria-busy>
          <Skeleton className="h-40 w-full rounded-lg" />
        </div>
      ) : (
        <RequestFallback error={query.error} onRetry={() => void query.refetch()} />
      );
    }
    const link = (documentId: string, text: string) => (
      <Link className="underline" to="/o/$associationId/documents/$documentId" params={{ associationId, documentId }} search={{ protocol }}>
        {text}
      </Link>
    );
    // A finished one needs no pages beside it: its ordinary page has them.
    if (plan?.finished) {
      const { total, amounts_state: state } = detail.card;
      return (
        <div className="space-y-2 rounded-lg border bg-card p-4 text-sm">
          {/* The badge beside the name says the state; «Без сум» also says that there is no sum. */}
          {total.amount_kopiyky !== null ? (
            <p className="font-medium">{t.total(formatUah(total.amount_kopiyky / 100))}</p>
          ) : (
            state !== 'no_amounts' && <p className="font-medium">{w.savedSum}</p>
          )}
          <p>{link(id, w.open)}</p>
        </div>
      );
    }
    const form = !plan ? (
      <p className="text-sm">
        {t.replaced} {link(detail.versions.at(-1)!.id, t.latest)}
      </p>
    ) : (
      <CardForm
        associationId={associationId}
        detail={detail}
        protocol={protocol}
        refetch={() => query.refetch()}
        batch={{
          draft,
          // An untouched prefilled card is what a change starts from.
          setDraft: (next) => setDrafts((all) => ({ ...all, [id]: typeof next === 'function' ? next(all[id] ?? draft) : next })),
          unread: unread[id] ?? [],
          error: errors[id],
          busy: pressing,
          reset: () => {
            setErrors((all) => ({ ...all, [id]: undefined }));
            setUnread((all) => ({ ...all, [id]: [] }));
          },
        }}
      />
    );
    return (
      <div className="grid gap-6 lg:grid-cols-2">
        <div className="min-w-0">{form}</div>
        <DocumentPreview associationId={associationId} file={detail.file} label={`${t.preview}: ${names[ids.indexOf(id)]}`} />
      </div>
    );
  };

  const crumbs = [
    protocol ? { label: t.backToProtocol, to: `/o/${associationId}/protocols/${protocol}` } : { label: uk.nav.documents, to: `/o/${associationId}/documents` },
    { label: w.crumb },
  ];

  return (
    <>
      <TopBar crumbs={crumbs} associationName={associationName} />
      <div className="space-y-6 px-4 py-6 lg:px-8 lg:py-8">
        {!disabled &&
          (lost || refused ? (
            <RequestFallback error={lost ?? refused!.query.error} onRetry={() => (lost ? setLost(undefined) : void refused!.query.refetch())} action={back('outline')} />
          ) : none ? (
            <InlineAlert title={t.notFound} action={back('outline')} />
          ) : (
            <>
              <header className="space-y-3">
                <h1 ref={focusTitle} tabIndex={-1} className="text-[26px] font-semibold break-words lg:text-[28px]">
                  {w.title(ids.length)}
                </h1>
                {!allDone && (
                  <div className="flex items-start gap-1">
                    <p className="text-sm text-muted-foreground">{w.intro}</p>
                    <InfoHint>{w.hint}</InfoHint>
                  </div>
                )}
                {!allDone && back('outline')}
              </header>
              {!canEdit && <InlineAlert tone="neutral" title={uk.association.boardOnly} />}
              {items.map((item, i) => (
                <section key={item.id} id={sectionId(item.id)} aria-labelledby={`${sectionId(item.id)}-title`} className="space-y-4 border-t pt-6">
                  <div className="flex flex-wrap items-center gap-3">
                    <h2 id={`${sectionId(item.id)}-title`} tabIndex={-1} className="min-w-0 text-xl font-semibold break-words">
                      {names[i]}
                    </h2>
                    {item.detail && <StateBadge state={item.detail.card.amounts_state} />}
                  </div>
                  {card(item)}
                </section>
              ))}
              {canEdit && (
                <div id={`${uid}-end`} tabIndex={-1} className="space-y-3 border-t pt-6">
                  {allDone ? (
                    <>
                      <p className="font-medium">{w.allDone}</p>
                      {back('default')}
                    </>
                  ) : (
                    <>
                      <div className="text-sm">
                        <p className="font-medium">{w.plan}</p>
                        <ul className="space-y-1">
                          {items.map((item, i) => (
                            <li key={item.id} className="break-words">
                              {names[i]}: {item.plan
                                ? planText(item.plan)
                                : item.gone
                                  ? t.notFound
                                  : item.detail
                                    ? w.replaced
                                    : item.query.isPending
                                      ? t.previewLoading
                                      : uk.association.requestFailed}
                            </li>
                          ))}
                        </ul>
                      </div>
                      <div className="flex items-center gap-1">
                        <Button
                          type="button"
                          // The long name wraps on a phone.
                          className="h-auto min-h-9 py-2 whitespace-normal"
                          disabled={pressing || !!why}
                          aria-describedby={why ? `${uid}-why` : undefined}
                          onClick={() => void press()}
                        >
                          {pressing ? w.pressing : sendable.some((item) => item.plan!.confirm) ? w.press : w.pressSave}
                        </Button>
                        {why && <InfoHint id={`${uid}-why`}>{why}</InfoHint>}
                      </div>
                      {/* Only an untouched empty card is left: the way on is here too. */}
                      {!pressing && sendable.length === 0 && back('outline')}
                    </>
                  )}
                </div>
              )}
              {/* In the page before its text changes, so that the change is announced. */}
              <p role="status" className="text-sm">
                {result}
              </p>
            </>
          ))}
      </div>
      <LeaveDialog
        blocker={blocker}
        words={pressing ? w.leave : undefined}
        onGo={() => {
          stopped.current = true;
        }}
      />
    </>
  );
}
