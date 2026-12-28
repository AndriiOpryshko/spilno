import { Link, useNavigate } from '@tanstack/react-router';
import { useCallback, useId, useRef, useState } from 'react';

import { useAddAgendaItem, useCastPollVote, useFinishPollRound, useGetProtocol, useStartPollRound } from '@/api/gen/endpoints/governance/governance';
import type { AgendaItem, Protocol } from '@/api/gen/model';
import { TopBar } from '@/components/app-shell';
import { Button } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { useAllMemberships } from '@/features/identity/shell/use-all-memberships';
import { useRights } from '@/features/identity/shell/use-rights';
import { RequestFallback } from '@/features/identity/shell/request-fallback';
import { formatDate, uk } from '@/i18n/uk';

import { DeleteDraft } from '../drafts/delete-draft';
import { InlineAlert } from '../inline-alert';
import { LeaveDialog, useLeaveBlocker } from '../leave-guard';
import { ProtocolStateBadge } from '../protocol-state-badge';
import { ReadinessCard } from '../readiness-card';
import { useWide } from '../use-wide';
import { AddFromSamples } from './add-from-samples';
import { Item } from './agenda-item';
import { DateDialog } from './date-dialog';
import { LayoutChoice } from './layout-choice';
import { MeetingDialog } from './meeting-dialog';
import { NumberDialog } from './number-dialog';
import { EarlierPdfs, FinishVoting, ReturnToDraft, returnRefusals, Signing, useReturnToDraft, Voting } from './poll';
import { ProtocolPreview } from './preview';
import { OutOfOrder } from './renumber';
import { FinalRefused, isUnknownOutcome, Refused, useProtocolWrites } from './writes';

const t = uk.protocolPage;

type ProblemError = { status?: number; info?: { code?: string; detail?: string } };

// «Сторінка протоколу» (US-15): where a protocol is worked on while it is a чернетка, read-only afterwards.
export function ProtocolPage({ associationId, protocolId }: { associationId: string; protocolId: string }) {
  const query = useGetProtocol(associationId, protocolId, {
    // Others vote meanwhile: their tally is read again while the vote is open, and on coming back to the tab.
    query: { retry: false, refetchOnWindowFocus: true, refetchInterval: (q) => (q.state.data?.data.state === 'ready_for_vote' ? 15_000 : false) },
  });
  const protocol = query.data?.data;
  // The layout already loaded the roster; this reads the same cache entry.
  const { data: memberships } = useAllMemberships({ refetchOnMount: false });
  const membership = memberships?.data.items.find((m) => m.association_id === associationId);
  const { status, info } = (query.error ?? {}) as ProblemError;
  // A refused read takes the protocol off the screen; after a network or server failure the last one stays.
  const refused = status !== undefined && status < 500;

  const back = (
    <Button variant="outline" asChild>
      <Link to="/o/$associationId/protocols" params={{ associationId }}>
        {t.back}
      </Link>
    </Button>
  );

  return (
    <>
      <TopBar
        crumbs={[
          { label: uk.nav.protocols, to: `/o/${associationId}/protocols` },
          { label: protocol?.state === 'draft' ? t.draftCrumb : t.crumb },
        ]}
        associationName={membership?.association_name}
      />
      {/* A чернетка is wider: its preview stands beside the texts. */}
      <div className={`${protocol?.state === 'draft' ? 'max-w-[96rem]' : 'max-w-6xl'} space-y-6 px-4 py-6 lg:px-8 lg:py-8`}>
        {query.isPending && (
          <div className="space-y-2" aria-busy>
            <Skeleton className="h-8 w-64" />
            <Skeleton className="h-32 w-full rounded-lg" />
          </div>
        )}
        {query.isError &&
          (status === 404 ? (
            <InlineAlert title={t.notFound} action={back} />
          ) : info?.code === 'identity.association_disabled' ? (
            // The layout shows the notice once the membership says so; until then the reason is told here.
            membership?.association_state !== 'disabled' && <InlineAlert title={uk.association.disabled(info.detail ?? '')} />
          ) : (
            <>
              {!protocol && <h1 className="sr-only">{t.loadError}</h1>}
              <RequestFallback error={query.error} onRetry={() => void query.refetch()} action={back} />
            </>
          ))}
        {protocol && !refused && <Page associationId={associationId} protocol={protocol} />}
      </div>
    </>
  );
}

type Held = { item: AgendaItem; number: number };

// Leaving with unsaved text asks first. The items that hold it are remembered, so one deleted elsewhere stays.
function useLeaveGuard() {
  const unsaved = useRef(new Set<string>());
  const [held, setHeld] = useState<Record<string, Held>>({});
  const setUnsaved = useCallback((itemId: string, is: Held | undefined) => {
    if (is) unsaved.current.add(itemId);
    else unsaved.current.delete(itemId);
    setHeld((all) => {
      if (all[itemId]?.item === is?.item && all[itemId]?.number === is?.number) return all;
      const next = { ...all };
      if (is) next[itemId] = is;
      else delete next[itemId];
      return next;
    });
  }, []);
  const blocker = useLeaveBlocker(() => unsaved.current.size > 0);
  return { held, setUnsaved, forget: () => unsaved.current.clear(), blocker };
}

function Page({ associationId, protocol }: { associationId: string; protocol: Protocol }) {
  const boardId = useId();
  const navigate = useNavigate();
  const [changingMeeting, setChangingMeeting] = useState(false);
  const [changingNumber, setChangingNumber] = useState(false);
  const [changingDate, setChangingDate] = useState(false);
  // What the number or the date window was refused with, told here once the protocol has left the window behind.
  const [refused, setRefused] = useState<{ error: unknown; words: Record<string, string> }>();
  // Below `lg` the texts and the preview are tabs; both stay in the page, so nothing typed is lost.
  const [tab, setTab] = useState('text');
  const wide = useWide();
  const { held, setUnsaved, forget, blocker } = useLeaveGuard();
  const writes = useProtocolWrites(associationId, protocol.id);
  const add = useAddAgendaItem({ mutation: writes.mutation });
  const draft = protocol.state === 'draft';
  const voting = protocol.state === 'ready_for_vote';
  const signing = protocol.state === 'ready_for_signing';
  // The text is behind the PDF from the start of the vote on.
  const polled = voting || signing;
  const { canEdit } = useRights(associationId);
  const editable = canEdit && draft;
  // Held here: what they answer outlives the change of the view.
  const pdf = useStartPollRound({
    mutation: { ...writes.mutation, onError: (error: unknown) => (isUnknownOutcome(error) ? writes.reread() : writes.mutation.onError(error)) },
  });
  const vote = useCastPollVote({ mutation: { onError: writes.mutation.onError } });
  const finish = useFinishPollRound({
    mutation: {
      onSuccess: async (response) => {
        vote.reset();
        pdf.reset();
        await writes.mutation.onSuccess(response);
      },
      // The dialog says why; the next try needs what the server has now.
      onError: () => void writes.reread(),
    },
  });
  const back = useReturnToDraft(associationId, protocol.id, () => {
    pdf.reset();
    vote.reset();
    finish.reset();
    setRefused(undefined);
  });
  if (!signing && (changingNumber || changingDate)) {
    setChangingNumber(false);
    setChangingDate(false);
  }
  const chair = protocol.roster_in_force.find((m) => m.id === protocol.meeting.chair_board_member_id)?.full_name;
  const items = [...protocol.agenda_items].sort((a, b) => a.position - b.position);
  // One list, so an item deleted elsewhere keeps its component and with it what was typed.
  const shown = [
    ...items.map((item, i) => ({ item, number: i + 1, gone: false })),
    ...Object.values(held)
      .filter((h) => !items.some((i) => i.id === h.item.id))
      .map((h) => ({ ...h, gone: true })),
  ].sort((a, b) => a.item.position - b.item.position);

  return (
    <>
      <header className="space-y-3">
        <div className="flex flex-wrap items-center gap-3">
          <h1 className="text-[26px] font-semibold lg:text-[28px]">{t.title}</h1>
          <ProtocolStateBadge state={protocol.state} />
        </div>
        <ul className="flex flex-wrap items-center gap-x-4 gap-y-1 text-sm text-muted-foreground">
          <li>{t.meeting(formatDate(protocol.meeting.meeting_date))}</li>
          <li>{chair ? t.presides(chair) : t.noChair}</li>
          {protocol.number !== null && <li>{uk.registry.number(protocol.number)}</li>}
        </ul>
        <div className="flex flex-wrap items-center gap-2">
          {editable && (
            <>
              <Button variant="outline" onClick={() => setChangingMeeting(true)}>
                {t.changeMeeting}
              </Button>
              <DeleteDraft
                associationId={associationId}
                protocol={protocol}
                onDeleted={() => {
                  forget();
                  void navigate({ to: '/o/$associationId/protocols', params: { associationId } });
                }}
              />
            </>
          )}
          {voting && canEdit && <FinishVoting associationId={associationId} protocol={protocol} finish={finish} />}
          {signing && canEdit && (
            <>
              <Button variant="outline" onClick={() => setChangingNumber(true)}>
                {t.number.change}
              </Button>
              <Button variant="outline" onClick={() => setChangingDate(true)}>
                {t.date.change}
              </Button>
            </>
          )}
          {polled && canEdit && <ReturnToDraft associationId={associationId} protocol={protocol} back={back} />}
          {protocol.state === 'signed' && (
            <Button variant="outline" asChild>
              <Link to="/o/$associationId/registry/$protocolId" params={{ associationId, protocolId: protocol.id }}>
                {t.inRegistry}
              </Link>
            </Button>
          )}
        </div>
        {changingMeeting && editable && <MeetingDialog associationId={associationId} protocol={protocol} onClose={() => setChangingMeeting(false)} />}
        {changingNumber && canEdit && signing && (
          <NumberDialog
            associationId={associationId}
            protocol={protocol}
            onRefused={(error) => setRefused({ error, words: t.number.refusal })}
            onClose={() => {
              setChangingNumber(false);
              setRefused(undefined);
            }}
          />
        )}
        {changingDate && canEdit && signing && (
          <DateDialog
            associationId={associationId}
            protocol={protocol}
            onRefused={(error) => setRefused({ error, words: t.date.refusal })}
            onClose={() => {
              setChangingDate(false);
              setRefused(undefined);
            }}
          />
        )}
      </header>

      <section aria-labelledby={boardId} className="space-y-1">
        <h2 id={boardId} className="text-sm font-semibold">
          {t.board}
        </h2>
        {protocol.roster_in_force.length === 0 ? (
          <p className="text-sm text-muted-foreground">{t.boardEmpty}</p>
        ) : (
          <ul aria-labelledby={boardId} className="flex flex-wrap gap-x-4 gap-y-1 text-sm">
            {protocol.roster_in_force.map((m) => (
              <li key={m.id}>{m.full_name}</li>
            ))}
          </ul>
        )}
      </section>

      {voting && isUnknownOutcome(pdf.error) && <InlineAlert title={t.beforePdf.cutVoting} />}
      {!voting && <Refused dismissible error={vote.error} onRetry={vote.reset} />}
      {/* A refused action whose button or window is gone with the state it needed. A lost answer is not a refusal. */}
      {!draft && !isUnknownOutcome(pdf.error) && <FinalRefused dismissible associationId={associationId} error={pdf.error} onRetry={pdf.reset} words={t.beforePdf.refusal} />}
      {!voting && !isUnknownOutcome(finish.error) && <FinalRefused dismissible associationId={associationId} error={finish.error} onRetry={finish.reset} words={t.finish.refusal} />}
      {!signing && refused && <FinalRefused dismissible associationId={associationId} error={refused.error} onRetry={() => setRefused(undefined)} words={refused.words} />}
      {!polled && !isUnknownOutcome(back.error) && <Refused dismissible error={back.error} onRetry={back.reset} words={returnRefusals} />}
      {polled && isUnknownOutcome(finish.error) && <InlineAlert title={voting ? t.finish.cutOpen : t.finish.cutDone} />}
      {signing && <OutOfOrder associationId={associationId} />}

      <Tabs value={draft ? tab : 'text'} onValueChange={setTab} className={polled ? 'empty:hidden' : undefined}>
        {draft && (
          <TabsList aria-label={t.preview.tabs} className="mb-4 lg:hidden">
            <TabsTrigger value="text">{t.preview.text}</TabsTrigger>
            <TabsTrigger value="preview">{t.preview.title}</TabsTrigger>
          </TabsList>
        )}
        <div className={draft ? 'grid items-start gap-6 lg:grid-cols-2' : polled ? 'empty:hidden' : 'max-w-3xl'}>
          {/* The same place in every state, so that what was typed survives the start of a vote. */}
          <TabsContent
            value="text"
            forceMount
            className="min-w-0 space-y-4 empty:hidden max-lg:data-[state=inactive]:hidden"
            // Outside чернетка there are no tabs for it to belong to.
            {...(draft ? {} : { role: undefined, 'aria-labelledby': undefined, tabIndex: undefined })}
          >
            {draft && <LayoutChoice associationId={associationId} protocol={protocol} editable={editable} writes={writes} />}
            {items.length === 0 && !polled && <p className="text-sm text-muted-foreground">{t.agendaEmpty}</p>}
            {shown.filter(({ item }) => !polled || held[item.id]).map(({ item, number, gone }) => (
              <Item key={item.id} associationId={associationId} protocol={protocol} item={item} number={number} gone={gone} onUnsaved={setUnsaved} />
            ))}
            {editable && (
              <>
                <Refused error={add.error} onRetry={add.reset} />
                <div className="flex flex-wrap gap-2">
                  <Button
                    variant="outline"
                    disabled={add.isPending}
                    onClick={() => add.mutate({ associationId, protocolId: protocol.id, data: { protocol_revision: protocol.revision, template_ids: [] } })}
                  >
                    {t.addItem}
                  </Button>
                  <AddFromSamples associationId={associationId} protocol={protocol} writes={writes} />
                </div>
              </>
            )}
            {draft && (
              <ReadinessCard
                associationId={associationId}
                protocol={protocol}
                canPrepare={editable}
                unsaved={Object.keys(held).length > 0}
                pdf={{
                  pending: pdf.isPending,
                  error: pdf.error,
                  reset: pdf.reset,
                  start: () => {
                    vote.reset();
                    finish.reset();
                    back.reset();
                    setRefused(undefined);
                    pdf.mutate({ associationId, protocolId: protocol.id, data: { protocol_revision: protocol.revision } });
                  },
                }}
              />
            )}
          </TabsContent>
          {draft && (
            <TabsContent value="preview" forceMount className="min-w-0 max-lg:data-[state=inactive]:hidden lg:sticky lg:top-4">
              <ProtocolPreview associationId={associationId} protocol={protocol} enabled={wide || tab === 'preview'} />
            </TabsContent>
          )}
        </div>
      </Tabs>

      {voting && <Voting associationId={associationId} protocol={protocol} vote={vote} />}
      {signing && <Signing associationId={associationId} protocol={protocol} />}
      <EarlierPdfs associationId={associationId} protocol={protocol} />

      <LeaveDialog blocker={blocker} />
    </>
  );
}
