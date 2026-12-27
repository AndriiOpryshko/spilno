import { Link, useBlocker, useNavigate } from '@tanstack/react-router';
import { useCallback, useId, useRef, useState } from 'react';

import { useAddAgendaItem, useGetProtocol } from '@/api/gen/endpoints/governance/governance';
import type { AgendaItem, Protocol } from '@/api/gen/model';
import { TopBar } from '@/components/app-shell';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogTitle } from '@/components/ui/dialog';
import { InfoHint } from '@/components/ui/info-hint';
import { Skeleton } from '@/components/ui/skeleton';
import { useAllMemberships } from '@/features/identity/shell/use-all-memberships';
import { RequestFallback } from '@/features/identity/shell/request-fallback';
import { formatDate, uk } from '@/i18n/uk';

import { DeleteDraft } from '../drafts/delete-draft';
import { InlineAlert } from '../inline-alert';
import { ProtocolStateBadge } from '../protocol-state-badge';
import { ReadinessCard } from '../readiness-card';
import { Item } from './agenda-item';
import { MeetingDialog } from './meeting-dialog';
import { Refused, useProtocolWrites } from './writes';

const t = uk.protocolPage;

type ProblemError = { status?: number; info?: { code?: string; detail?: string } };

// «Сторінка протоколу» (US-15): where a protocol is worked on while it is a чернетка, read-only afterwards.
export function ProtocolPage({ associationId, protocolId }: { associationId: string; protocolId: string }) {
  const query = useGetProtocol(associationId, protocolId, { query: { retry: false } });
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
      <div className="max-w-6xl space-y-6 px-4 py-6 lg:px-8 lg:py-8">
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
  const blocker = useBlocker({
    // Nobody is held on the page once the access is gone.
    shouldBlockFn: ({ next }) => unsaved.current.size > 0 && !['/sign-in', '/no-access'].includes(next.pathname),
    enableBeforeUnload: () => unsaved.current.size > 0,
    withResolver: true,
  });
  return { held, setUnsaved, forget: () => unsaved.current.clear(), blocker };
}

function Page({ associationId, protocol }: { associationId: string; protocol: Protocol }) {
  const boardId = useId();
  const navigate = useNavigate();
  const [changingMeeting, setChangingMeeting] = useState(false);
  const { held, setUnsaved, forget, blocker } = useLeaveGuard();
  const writes = useProtocolWrites(associationId, protocol.id);
  const add = useAddAgendaItem({ mutation: writes.mutation });
  const editable = protocol.state === 'draft';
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
          <li className="flex items-center gap-1">
            {protocol.number === null ? (
              <>
                {t.noNumber}
                <InfoHint>{t.numberHint}</InfoHint>
              </>
            ) : (
              uk.registry.number(protocol.number)
            )}
          </li>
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
          {protocol.state === 'signed' && (
            <Button variant="outline" asChild>
              <Link to="/o/$associationId/registry/$protocolId" params={{ associationId, protocolId: protocol.id }}>
                {t.inRegistry}
              </Link>
            </Button>
          )}
        </div>
        {changingMeeting && editable && <MeetingDialog associationId={associationId} protocol={protocol} onClose={() => setChangingMeeting(false)} />}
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

      <div className={editable ? 'grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_20rem]' : 'max-w-3xl'}>
        <div className="space-y-4">
          {items.length === 0 && <p className="text-sm text-muted-foreground">{t.agendaEmpty}</p>}
          {shown.map(({ item, number, gone }) => (
            <Item key={item.id} associationId={associationId} protocol={protocol} item={item} number={number} gone={gone} onUnsaved={setUnsaved} />
          ))}
          {editable && (
            <>
              <Refused error={add.error} onRetry={add.reset} />
              <Button
                variant="outline"
                disabled={add.isPending}
                onClick={() => add.mutate({ associationId, protocolId: protocol.id, data: { protocol_revision: protocol.revision } })}
              >
                {t.addItem}
              </Button>
            </>
          )}
        </div>
        {editable && <ReadinessCard protocol={protocol} />}
      </div>

      <Dialog open={blocker.status === 'blocked'} onOpenChange={(open) => !open && blocker.reset?.()}>
        <DialogContent>
          <DialogTitle>{t.leave.title}</DialogTitle>
          <DialogDescription>{t.leave.text}</DialogDescription>
          <DialogFooter>
            <Button variant="outline" onClick={() => blocker.reset?.()}>
              {t.leave.stay}
            </Button>
            <Button variant="destructive" onClick={() => blocker.proceed?.()}>
              {t.leave.go}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  );
}
