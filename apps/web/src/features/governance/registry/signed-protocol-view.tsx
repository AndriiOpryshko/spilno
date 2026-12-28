import { Link } from '@tanstack/react-router';
import { useState } from 'react';

import type { FileRef, MeetingFacts, SignedAgendaItem, SignedProtocol } from '@/api/gen/model';
import { getDownloadFileUrl } from '@/api/gen/endpoints/governance/governance';
import { Button } from '@/components/ui/button';
import { formatDate, formatDateTime, uk } from '@/i18n/uk';

import { ProtocolStateBadge } from '../protocol-state-badge';
import { CorrectDialog } from './signed-copy-dialog';
import { useMemberName } from './use-member-name';

const t = uk.registry.signed;

// The signed protocol: the text as printed, the current facts of the meeting, the files and the history. The text never
// changes; the scan and the facts can be corrected with a reason (AC-17, AC-136).
export function SignedProtocolView({ associationId, protocol, canEdit = true }: { associationId: string; protocol: SignedProtocol; canEdit?: boolean }) {
  const [correcting, setCorrecting] = useState(false);
  const facts = protocol.versions[0]!.meeting_facts;
  const nameOf = useMemberName(
    associationId,
    protocol.board,
    protocol.versions.flatMap((v) => [v.meeting_facts.entered_by_member_id, ...v.meeting_facts.present_member_ids]),
  );
  const { association } = protocol;
  return (
    <div className="max-w-3xl space-y-8 break-words">
      <header className="space-y-2">
        <p className="text-xs font-semibold tracking-wide text-muted-foreground uppercase">{t.eyebrow}</p>
        <ProtocolStateBadge state="signed" />
        <h1 className="text-[22px] leading-7 font-semibold lg:text-[28px] lg:leading-9">{t.title(protocol.number)}</h1>
        {protocol.paper_number !== protocol.number && <p className="text-sm font-medium">{uk.registry.paper(protocol.paper_number)}</p>}
        <p className="text-sm text-muted-foreground">{t.meetingDate(formatDate(protocol.meeting_date))}</p>
        <p className="text-sm text-muted-foreground">{uk.protocol.stateIntro.signed}</p>
        {canEdit && (
          <>
            <p className="text-sm">
              <Link className="underline underline-offset-2" to="/o/$associationId/protocols" params={{ associationId }}>
                {t.newDecision}
              </Link>
            </p>
            <Button variant="outline" onClick={() => setCorrecting(true)}>
              {uk.signedCopy.correct}
            </Button>
          </>
        )}
        {correcting && canEdit && <CorrectDialog associationId={associationId} protocol={protocol} onClose={() => setCorrecting(false)} />}
      </header>

      <section aria-labelledby="signed-requisites" className="space-y-1 text-sm">
        <h2 id="signed-requisites" className="text-lg font-semibold">
          {t.requisites}
        </h2>
        {[association.name, t.code(association.code), association.address, association.phone, association.email, association.iban, association.bank]
          .filter((line): line is string => !!line)
          .map((line, i) => (
            <p key={i}>{line}</p>
          ))}
      </section>

      <section aria-labelledby="signed-board" className="space-y-1 text-sm">
        <h2 id="signed-board" className="text-lg font-semibold">
          {t.board}
        </h2>
        <ul aria-labelledby="signed-board">
          {protocol.board.map((m) => (
            <li key={m.id}>
              {m.full_name}
              {m.id === protocol.chair_member_id && ` · ${t.presides}`}
            </li>
          ))}
        </ul>
      </section>

      <section aria-labelledby="signed-agenda" className="space-y-4">
        <h2 id="signed-agenda" className="text-lg font-semibold">
          {t.agenda}
        </h2>
        {protocol.items.map((item) => (
          <AgendaItemCard key={item.id} item={item} facts={facts} />
        ))}
      </section>

      {facts.has_handwritten_corrections && (
        <section aria-labelledby="signed-corrections" className="space-y-2 rounded-lg border bg-card p-4">
          <h2 id="signed-corrections" className="text-lg font-semibold">
            {t.corrections}
          </h2>
          {facts.corrections_note && <p className="text-sm">{facts.corrections_note}</p>}
          <p className="text-[13px] text-muted-foreground">{t.correctionsHint}</p>
        </section>
      )}

      <section aria-labelledby="signed-present" className="space-y-1 text-sm">
        <h2 id="signed-present" className="text-lg font-semibold">
          {t.presentTitle}
        </h2>
        <ul aria-labelledby="signed-present">
          {facts.present_member_ids.map((id) => (
            <li key={id}>{nameOf(id)}</li>
          ))}
        </ul>
      </section>

      <FilesSection associationId={associationId} protocol={protocol} />
      <History associationId={associationId} protocol={protocol} nameOf={nameOf} />
      <PollHistory protocol={protocol} />
    </div>
  );
}

const votesText = (facts: MeetingFacts, itemId: string) => {
  const votes = facts.item_votes.find((v) => v.agenda_item_id === itemId);
  return votes && uk.protocol.poll.tally(votes.votes_for, votes.votes_against, votes.votes_abstained);
};

function AgendaItemCard({ item, facts }: { item: SignedAgendaItem; facts: MeetingFacts }) {
  const all: [string, string][] = [
    [uk.protocolPage.report, item.report],
    [uk.protocolPage.motion, item.motion],
    [uk.protocolPage.text, item.decision],
  ];
  const texts = all.filter(([name, text]) => name === uk.protocolPage.text || text);
  const votes = votesText(facts, item.id);
  return (
    <article className="space-y-2 rounded-lg border bg-card p-4">
      <h3 className="text-sm font-semibold">
        {t.agendaItem(item.position)}
        {item.subject && ` · ${item.subject}`}
      </h3>
      {/* An empty «Розгляд» or «Запропонував» is not shown, so an earlier protocol reads as before (AC-95). */}
      {texts.map(([name, text]) => (
        <div key={name} className="space-y-1">
          {texts.length > 1 && <h4 className="text-sm font-medium">{name}</h4>}
          <p className="text-sm leading-6 whitespace-pre-line">{text}</p>
        </div>
      ))}
      {votes && (
        <p className="text-[13px] text-muted-foreground">
          {t.meetingVotes}: {votes}
        </p>
      )}
    </article>
  );
}

function FileLink({ associationId, label, file }: { associationId: string; label: string; file: FileRef }) {
  return (
    <li className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
      <span className="w-40 text-[13px] text-muted-foreground">{label}</span>
      <a href={getDownloadFileUrl(associationId, file.id)} className="text-sm font-medium break-all underline underline-offset-2">
        {t.download(file.original_name)}
      </a>
    </li>
  );
}

function FilesSection({ associationId, protocol }: { associationId: string; protocol: SignedProtocol }) {
  return (
    <section aria-labelledby="signed-files" className="space-y-3">
      <h2 id="signed-files" className="text-lg font-semibold">
        {t.files}
      </h2>
      <ul className="space-y-2">
        <FileLink associationId={associationId} label={t.scan} file={protocol.versions[0]!.meeting_facts.signed_scan} />
        <FileLink associationId={associationId} label={t.printCopy} file={protocol.print_copy.file} />
        {protocol.documents.map((doc) => (
          <FileLink key={doc.id} associationId={associationId} label={t.cited} file={doc.file} />
        ))}
      </ul>
    </section>
  );
}

// Newest first. A version's `reason` says why it was made, so it explains the replacement of the one below it.
function History({ associationId, protocol, nameOf }: { associationId: string; protocol: SignedProtocol; nameOf: (id: string) => string }) {
  const { versions } = protocol;
  if (versions.length < 2) return null;
  const latest = versions[0]!.meeting_facts;
  return (
    <section aria-labelledby="signed-history" className="space-y-3">
      <h2 id="signed-history" className="text-lg font-semibold">
        {t.history}
      </h2>
      <p className="text-sm">{t.current(nameOf(latest.entered_by_member_id), formatDateTime(latest.entered_at))}</p>
      {versions.slice(1).map((version, i) => {
        const facts = version.meeting_facts;
        const n = versions.length - 1 - i;
        return (
          <article key={version.id} aria-label={t.earlier(n)} className="space-y-1 rounded-lg border bg-card p-4 text-sm">
            <h3 className="font-semibold">{t.earlier(n)}</h3>
            <p className="text-[13px] text-muted-foreground">{t.entered(nameOf(facts.entered_by_member_id), formatDateTime(facts.entered_at))}</p>
            <p className="font-medium">{t.replaced(versions[i]!.reason ?? '')}</p>
            <p>
              <a className="break-all underline" href={getDownloadFileUrl(associationId, facts.signed_scan.id)}>
                {t.oldScan(n, facts.signed_scan.original_name)}
              </a>
            </p>
            <p>
              {t.presentTitle}: {facts.present_member_ids.map(nameOf).join(', ')}
            </p>
            <ul>
              {protocol.items.map((item) => (
                <li key={item.id}>
                  {t.agendaItem(item.position)}: {votesText(facts, item.id)}
                </li>
              ))}
            </ul>
            {facts.has_handwritten_corrections && (
              <p>
                {t.corrections}: {facts.corrections_note}
              </p>
            )}
          </article>
        );
      })}
    </section>
  );
}

function PollHistory({ protocol }: { protocol: SignedProtocol }) {
  if (protocol.poll_history.length === 0) return null;
  const subjectOf = (id: string) => protocol.items.find((i) => i.id === id)?.subject ?? '';
  return (
    <section aria-labelledby="signed-polls" className="space-y-3">
      <h2 id="signed-polls" className="text-lg font-semibold">
        {t.pollHistory}
      </h2>
      {protocol.poll_history.map((round) => (
        <article key={round.id} className="space-y-1 rounded-lg border bg-card p-4">
          <h3 className="text-sm font-semibold">
            {t.pollRound(round.round_number)} · {round.closed_at ? t.pollClosed(formatDate(round.closed_at)) : t.pollOpen}
          </h3>
          <p className="text-[13px] text-muted-foreground">{round.label}</p>
          <ul className="space-y-0.5 text-[13px]">
            {round.items.map((i) => (
              <li key={i.agenda_item_id}>
                {subjectOf(i.agenda_item_id)} · {uk.protocol.poll.tally(i.tally.for, i.tally.against, i.tally.abstain)}
              </li>
            ))}
          </ul>
        </article>
      ))}
    </section>
  );
}
