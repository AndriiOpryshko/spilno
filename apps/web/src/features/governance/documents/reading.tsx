// «Заповнити з документа» (US-16): a model's values go into the form, only a person saves them (AC-70).
import { useIsMutating, useQueryClient } from '@tanstack/react-query';
import { useId, useState } from 'react';

import { getReadDocumentMutationKey, type ReadDocumentMutationVariables, useReadDocument } from '@/api/gen/endpoints/governance/governance';
import type { DocumentCard, DocumentReading, LibraryDocumentDetail } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogTitle } from '@/components/ui/dialog';
import { InfoHint } from '@/components/ui/info-hint';
import { AssociationProblemNotice } from '@/features/identity/association/suspended-notice';
import { RequestFallback } from '@/features/identity/shell/request-fallback';
import { uk } from '@/i18n/uk';

import { InlineAlert } from '../inline-alert';
import type { ProblemError } from '../upload-refusal';
import { applyReading, cardRefusal, sameValue, type Values } from './amounts';
import { storeDocument } from './shared';

const t = uk.documents;
type Mode = Parameters<typeof applyReading>[2];

export type Draft = {
  base: DocumentCard;
  values: Values;
  // The reading applied to these values; `unchanged` when it brought nothing new.
  reading?: DocumentReading;
  unchanged?: boolean;
  // The values the window after a split was opened with: nobody typed them, so leaving them asks nothing.
  auto?: Values;
};

export const changes = (a: Values, b: Values) => (Object.keys(a) as (keyof Values)[]).some((name) => !sameValue(name, a[name], b[name]));

export function useReading({
  associationId,
  detail,
  form,
  busy,
  noOffer,
  refetch,
  onStart,
  onApply,
  onLoadCurrent,
}: {
  associationId: string;
  detail: LibraryDocumentDetail;
  form: Draft;
  // Something else of this card is on its way.
  busy: boolean;
  // Nothing on the screen offers the split, so several documents are said in sight.
  noOffer?: boolean;
  refetch: () => Promise<unknown>;
  onStart: () => void;
  onApply: (draft: Draft) => void;
  onLoadCurrent: () => void;
}) {
  const id = useId();
  const queryClient = useQueryClient();
  // What to do after the person chooses: send the file, or show the reading that is already there.
  const [asking, setAsking] = useState<'send' | 'show'>();
  const read = useReadDocument({
    mutation: {
      onSuccess: (response) => storeDocument(queryClient, associationId, response),
      // Without an answer the reading may still be stored: read again, so that it is offered.
      onError: (error: unknown) => {
        const { status, info } = error as ProblemError;
        if (!status || info?.code === 'governance.reading_in_progress') void refetch();
      },
    },
  });
  // Counted by document, so that a form mounted again during a reading is locked too.
  const reading =
    useIsMutating({
      mutationKey: getReadDocumentMutationKey(),
      predicate: (m) => (m.state.variables as ReadDocumentMutationVariables | undefined)?.documentId === detail.id,
    }) > 0;
  const replaced = detail.superseded;

  const apply = (result: DocumentReading, mode: Mode) => {
    // Several documents in the file: the form stays as it is and the split is offered instead (AC-78).
    if (result.parts.length > 0) return;
    const values = applyReading(form.values, result, mode);
    onApply({ base: form.base, values, reading: result, unchanged: !changes(form.values, values) });
  };
  const run = (what: 'send' | 'show', mode: Mode) => {
    setAsking(undefined);
    if (what === 'show') return apply(detail.reading!, mode);
    read.reset();
    onStart();
    // `form` is the card at the press: a card saved meanwhile is refused at «Зберегти» (AC-51).
    read.mutate({ associationId, documentId: detail.id }, { onSuccess: (response) => response.data.reading && apply(response.data.reading, mode) });
  };
  // An empty form has nothing to ask about.
  const press = (what: 'send' | 'show') => {
    const filled = Object.entries(form.values).some(([name, value]) => name !== 'description' && value.trim());
    if (filled) setAsking(what);
    else run(what, 'all');
  };

  const offered = detail.reading;
  const several = offered?.parts.length ?? 0;
  const offer = !!offered?.unsaved && several === 0 && offered.id !== form.reading?.id && !replaced && !reading && changes(form.values, applyReading(form.values, offered, 'all'));

  const why = !detail.reading_available ? t.readOff : replaced ? t.replaced : reading ? t.readingStatus : busy ? t.readBusy : undefined;
  const failed = read.error as ProblemError | null;
  const { gone, code, refusal } = cardRefusal(failed, t.readFailed);

  const panel = (
    <div className="grid gap-2">
      <div className="flex flex-wrap items-center gap-1">
        <Button type="button" variant="outline" disabled={!!why} aria-describedby={`${id}-why`} onClick={() => press('send')}>
          {reading ? t.readingNow : t.read}
        </Button>
        <InfoHint id={`${id}-why`}>{why ?? t.readHint}</InfoHint>
        {/* In the page before its text changes, so that the change is announced. */}
        {(detail.reading_available || form.unchanged) && (
          <p role="status" className={reading || (several && !noOffer) ? 'sr-only' : 'text-[13px] text-muted-foreground'}>
            {reading ? t.readingStatus : several ? !replaced && t.parts.title(several) : form.unchanged && t.noNews}
          </p>
        )}
      </div>
      {gone && <RequestFallback error={failed} onRetry={() => read.reset()} />}
      {!gone && code === 'governance.drive_not_connected' && <AssociationProblemNotice error={failed!} associationId={associationId} />}
      {!gone && code !== 'governance.drive_not_connected' && refusal && (
        <InlineAlert
          title={refusal}
          action={
            code === 'governance.document_superseded' && (
              <Button type="button" size="sm" variant="outline" onClick={onLoadCurrent}>
                {t.loadCurrent}
              </Button>
            )
          }
        />
      )}
      {offer && (
        <InlineAlert
          tone="neutral"
          title={t.offer}
          action={
            <Button type="button" size="sm" variant="outline" disabled={busy} onClick={() => press('show')}>
              {t.offerShow}
            </Button>
          }
        />
      )}
      <Dialog open={!!asking} onOpenChange={(open) => !open && setAsking(undefined)}>
        <DialogContent>
          <DialogTitle>{t.replaceTitle}</DialogTitle>
          <DialogDescription>{asking === 'send' ? `${t.replaceSends} ${t.replaceText}` : t.replaceText}</DialogDescription>
          <DialogFooter>
            <Button type="button" variant="ghost" onClick={() => setAsking(undefined)}>
              {uk.confirmDelete.cancel}
            </Button>
            <Button type="button" variant="outline" onClick={() => run(asking!, 'all')}>
              {t.replaceAll}
            </Button>
            <Button type="button" onClick={() => run(asking!, 'empty')}>
              {t.onlyEmpty}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );

  return { reading, reset: () => read.reset(), panel };
}
