import { useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate } from '@tanstack/react-router';
import { useId, useState } from 'react';

import { getDownloadFileUrl, useGetProtocol, getGetProtocolQueryKey } from '@/api/gen/endpoints/governance/governance';
import type { DecisionSlot, AgendaItem, Protocol, TextFragment } from '@/api/gen/model';
import { TopBar } from '@/components/app-shell';
import { Button } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';
import { useAllMemberships } from '@/features/identity/shell/use-all-memberships';
import { RequestFallback } from '@/features/identity/shell/request-fallback';
import { formatDate, formatUah, uk } from '@/i18n/uk';

import { InlineAlert } from '../inline-alert';
import { ProtocolStateBadge } from '../protocol-state-badge';
import { SlotCard } from '../slots/slot-card';
import { SlotForm } from '../slots/slot-form';
import { DeleteDraft } from './delete-draft';

const t = uk.draft;

type ProblemError = { status?: number; info?: { code?: string; detail?: string } };

// The чернетка of a protocol read from the API, with the слоти рішення of each agenda item (AC-03, AC-21).
export function DraftView({ associationId, protocolId }: { associationId: string; protocolId: string }) {
  const query = useGetProtocol(associationId, protocolId, { query: { retry: false } });
  const protocol = query.data?.data;
  const navigate = useNavigate();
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
      <TopBar crumbs={[{ label: uk.nav.protocols, to: `/o/${associationId}/protocols` }, { label: t.breadcrumb }]} associationName={membership?.association_name} />
      <div className="max-w-3xl space-y-8 px-4 py-6 lg:px-8 lg:py-8">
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
        {protocol && !refused && (
          <Draft
            associationId={associationId}
            protocol={protocol}
            onDeleted={() => void navigate({ to: '/o/$associationId/protocols', params: { associationId } })}
          />
        )}
      </div>
    </>
  );
}

function Draft({ associationId, protocol, onDeleted }: { associationId: string; protocol: Protocol; onDeleted: () => void }) {
  const boardId = useId();
  const documentsId = useId();
  const chair = protocol.roster_in_force.find((m) => m.id === protocol.meeting.chair_board_member_id)?.full_name ?? t.noChair;
  const items = [...protocol.agenda_items].sort((a, b) => a.position - b.position);

  return (
    <>
      <header className="space-y-3">
        <p className="text-xs font-semibold tracking-wide text-muted-foreground uppercase">{t.eyebrow}</p>
        <h1 className="text-[26px] font-semibold lg:text-[28px]">{t.title}</h1>
        <p className="text-sm text-muted-foreground">{protocol.number === null ? t.noNumber : t.number(protocol.number)}</p>
        <dl className="grid grid-cols-[auto_1fr] items-center gap-x-4 gap-y-1 text-sm">
          <dt className="text-muted-foreground">{t.state}</dt>
          <dd>
            <ProtocolStateBadge state={protocol.state} />
          </dd>
          <dt className="text-muted-foreground">{t.meetingDate}</dt>
          <dd>{formatDate(protocol.meeting.meeting_date)}</dd>
          <dt className="text-muted-foreground" aria-hidden>
            {t.chair}
          </dt>
          <dd>
            <span role="group" aria-label={t.chair}>
              {chair}
            </span>
          </dd>
        </dl>
        <DeleteDraft associationId={associationId} protocol={protocol} onDeleted={onDeleted} />
      </header>

      <section aria-labelledby={boardId} className="space-y-2">
        <h2 id={boardId} className="text-lg font-semibold">
          {t.board}
        </h2>
        {protocol.roster_in_force.length === 0 ? (
          <p className="text-sm text-muted-foreground">{t.boardEmpty}</p>
        ) : (
          <ul aria-labelledby={boardId} className="space-y-1 text-sm">
            {protocol.roster_in_force.map((m) => (
              <li key={m.id}>{m.full_name}</li>
            ))}
          </ul>
        )}
      </section>

      <div className="space-y-4">
        <p className="text-lg font-semibold">{t.agenda}</p>
        {items.length === 0 ? (
          <p className="text-sm text-muted-foreground">{t.agendaEmpty}</p>
        ) : (
          items.map((item) => <Item key={item.id} associationId={associationId} protocol={protocol} item={item} />)
        )}
      </div>

      <section aria-labelledby={documentsId} className="space-y-2">
        <h2 id={documentsId} className="text-lg font-semibold">
          {t.documents}
        </h2>
        {protocol.documents.length === 0 ? (
          <p className="text-sm text-muted-foreground">{t.noDocuments}</p>
        ) : (
          <ul className="space-y-1">
            {protocol.documents.map((d) => (
              <li key={d.id}>
                <a className="text-sm font-medium underline underline-offset-2" href={getDownloadFileUrl(associationId, d.file.id)}>
                  {t.download(d.file.original_name)}
                </a>
              </li>
            ))}
          </ul>
        )}
      </section>
    </>
  );
}

// The words of one fragment: a slot shows its confirmed value, else the newest.
function fragmentText(fragment: TextFragment, item: AgendaItem, protocol: Protocol) {
  if ('text' in fragment) return fragment.text;
  if ('slot' in fragment) {
    const slot = item.slots.find((s) => s.id === fragment.slot);
    const value = slot?.values.find((v) => v.id === slot.confirmation?.slot_value_id) ?? slot?.values[0];
    if (!value) return uk.decisionSlot.noValue;
    if (value.amount_kopiyky !== null) return formatUah(value.amount_kopiyky / 100);
    if (value.date_value !== null) {
      return value.date_end_value ? uk.decisionSlot.term(formatDate(value.date_value), formatDate(value.date_end_value)) : formatDate(value.date_value);
    }
    if (value.person_member_id !== null) {
      return protocol.roster_in_force.find((m) => m.id === value.person_member_id)?.full_name ?? uk.decisionSlot.unknownPerson;
    }
    return value.text_value ?? uk.decisionSlot.noValue;
  }
  // Document values are shown by the protocol page that replaces this view (T46).
  if ('document' in fragment) return uk.decisionSlot.noValue;
  if (fragment.meeting === 'date') return formatDate(protocol.meeting.meeting_date);
  if (fragment.meeting === 'chair') return protocol.roster_in_force.find((m) => m.id === protocol.meeting.chair_board_member_id)?.full_name ?? t.noChair;
  // Who is present is known only after the meeting.
  return '___';
}

function Item({ associationId, protocol, item }: { associationId: string; protocol: Protocol; item: AgendaItem }) {
  const headingId = useId();
  // What the open form was opened from: the slot being corrected (or 'new') and that protocol's revision. A later
  // write by someone else must answer 409, so neither follows a re-read until the person asks for it.
  const [form, setForm] = useState<{ target: string; revision: number; slot?: DecisionSlot }>();
  const queryClient = useQueryClient();
  const editable = protocol.state === 'draft';
  const openForm = (target: string, from: Protocol) =>
    setForm({ target, revision: from.revision, slot: from.agenda_items.find((i) => i.id === item.id)?.slots.find((s) => s.id === target) });
  const retake = (target: string) => {
    const fresh = queryClient.getQueryData<{ data: Protocol }>(getGetProtocolQueryKey(associationId, protocol.id))?.data;
    if (fresh) openForm(target, fresh);
  };
  const common = {
    associationId,
    protocolId: protocol.id,
    revision: protocol.revision,
    documents: protocol.documents,
    members: protocol.roster_in_force,
  };

  return (
    <article aria-labelledby={headingId} className="overflow-hidden rounded-lg border bg-card">
      <div className="space-y-2 border-b px-4 py-4 md:px-6">
        <h2 id={headingId} className="text-sm font-semibold">
          {t.item(item.position)}
          {item.subject && ` · ${item.subject}`}
        </h2>
        {item.fragments.length === 0 ? (
          <p className="text-sm text-muted-foreground">{t.noWording}</p>
        ) : (
          <p className="text-sm leading-6">{item.fragments.map((f) => fragmentText(f, item, protocol)).join('')}</p>
        )}
      </div>

      {item.slots.length === 0 ? (
        <p className="px-4 py-3 text-sm text-muted-foreground md:px-6">{t.noSlots}</p>
      ) : (
        item.slots.map((slot) => (
          <SlotCard
            key={slot.id}
            {...common}
            state={protocol.state}
            slot={slot}
            actions={
              <Button size="sm" variant="outline" aria-label={t.correctKind(uk.decisionSlot.kind[slot.kind])} onClick={() => openForm(slot.id, protocol)}>
                {t.correct}
              </Button>
            }
          />
        ))
      )}

      {editable && (
        <div className="border-t px-4 py-3 md:px-6">
          <Button size="sm" variant="outline" aria-label={t.addSlotTo(item.position)} onClick={() => openForm('new', protocol)}>
            {t.addSlot}
          </Button>
        </div>
      )}
      {editable && form?.target === 'new' && (
        <SlotForm {...common} revision={form.revision} agendaItemId={item.id} onReload={() => retake('new')} onClose={() => setForm(undefined)} />
      )}
      {editable && form?.slot && (
        <SlotForm
          // A changed value remounts the form, so it starts from the new one.
          key={`${form.slot.id}:${form.slot.values[0]?.id}:${form.slot.confirmation?.slot_value_id}`}
          {...common}
          revision={form.revision}
          slot={form.slot}
          onReload={() => retake(form.target)}
          onClose={() => setForm(undefined)}
        />
      )}
    </article>
  );
}
