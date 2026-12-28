// What the model proposed, beside the person's text (AC-84–AC-89, AC-97). Nothing of it is in the form until taken.
import { useId, useState } from 'react';

import type { AgendaItem, ItemProposal, ProposalRemark, ProposedQuestion, Protocol } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { InfoHint } from '@/components/ui/info-hint';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import { formatUah, uk } from '@/i18n/uk';

import { documentTitle } from '../documents/shared';
import { ProposalRefused, type Proposing } from './ask-proposal';
import { documentsOf } from './computed';
import { marked, Shown } from './decision-text';
import { Refused } from './writes';

const page = uk.protocolPage;
const t = page.proposal;

// Answers are kept by the words of the question: another proposal's question never gets them.
export type Reply = { answers: Record<string, string>; change: string };

// The ones to check come first.
const order: ProposalRemark['kind'][] = ['nowhere', 'bad_reference', 'in_template', 'in_description'];
// A number of a sample may be an old one (AC-87): highlighted like one found nowhere.
const highlighted = (kind: ProposalRemark['kind']) => kind === 'nowhere' || kind === 'in_template';
const said = ({ kind, text }: ProposalRemark) =>
  kind === 'bad_reference'
    ? t.badReference
    : (kind === 'nowhere' ? t.nowhere : kind === 'in_description' ? t.inDescription : t.inTemplate)(text ?? '');

type Shared = { associationId: string; protocol: Protocol; item: AgendaItem };

// One question of the proposal: its texts with the values, and what to check in them.
function Question({ question, named, ...shared }: Shared & { question: ProposedQuestion; named: boolean }) {
  const toCheck = (part: ProposalRemark['part']) => question.remarks.flatMap((r) => (r.part === part && highlighted(r.kind) && r.text ? [r.text] : []));
  const texts = [
    ['report', question.report_fragments],
    ['motion', question.motion_fragments],
    ['decision', question.fragments],
  ] as const;
  const remarks = [...question.remarks].sort((a, b) => order.indexOf(a.kind) - order.indexOf(b.kind));

  return (
    <div className="space-y-2">
      {named && question.subject && (
        <p className="text-sm break-words">
          <span className="font-medium">{t.name}: </span>
          {marked(question.subject, toCheck('subject'))}
        </p>
      )}
      {texts.map(([part, value]) => (
        <div key={part} className="space-y-1">
          <p className="text-sm font-medium">{t.part[part]}</p>
          {value.length ? <Shown value={value} highlight={toCheck(part)} {...shared} /> : <p className="text-sm text-muted-foreground">{page.noText}</p>}
        </div>
      ))}
      {remarks.length > 0 && (
        <div className="space-y-1">
          <p className="text-sm font-medium">{t.remarks}</p>
          <ul aria-label={t.remarks} className="space-y-1 text-[13px]">
            {remarks.map((r, i) => (
              <li key={i} className={`break-words ${highlighted(r.kind) || r.kind === 'bad_reference' ? 'rounded-md bg-warning-subtle px-3 py-2' : 'text-muted-foreground'}`}>
                {t.part[r.part]}: {said(r)}
              </li>
            ))}
          </ul>
        </div>
      )}
    </div>
  );
}

// Every document of the item with its sum and whether the proposal uses it (AC-88).
function Documents({ item, questions }: { item: AgendaItem; questions: ProposedQuestion[] }) {
  const fragments = questions.flatMap((q) => [...q.report_fragments, ...q.motion_fragments, ...q.fragments]);
  const used = fragments.flatMap(documentsOf);
  return (
    <div className="space-y-1">
      <p className="text-sm font-medium">{t.documents}</p>
      <ul aria-label={t.documentsIn} className="space-y-1 text-[13px]">
        {item.documents.map((d) => {
          const { card } = d.document;
          const money = (kopiyky: number | null) => (kopiyky === null ? page.missingSum : formatUah(kopiyky / 100));
          // The sums of this document in the texts, computed ones included: «без ПДВ» for the total must be seen.
          const fields = fragments.flatMap((f) =>
            'document' in f && f.document === d.id ? [f.field] : 'computed' in f ? f.computed.terms.flatMap((x) => (x.document === d.id ? [x.field] : [])) : [],
          );
          const sums = (['net', 'vat', 'total'] as const).filter((field) => fields.includes(field));
          const status = sums.some((field) => field !== 'total')
            ? t.inText(sums.map((field) => `${uk.documents.amount[field]} ${money(card[field].amount_kopiyky)}`).join(', '))
            : used.includes(d.id)
              ? t.used
              : t.unused;
          // In no question of a split: the document stays with the first, which is this item.
          const stays = questions.length > 1 && !questions.some((q) => q.item_document_ids.includes(d.id));
          return (
            <li key={d.id} className="break-words">
              {documentTitle(d.document)} · {page.total(money(card.total.amount_kopiyky))} · {status}
              {stays && ` · ${t.staysHere}`}
            </li>
          );
        })}
      </ul>
    </div>
  );
}

export function Proposal({
  associationId,
  protocol,
  item,
  number,
  proposal,
  proposing,
  description,
  reply,
  onReply,
  textsTyped,
  onApplied,
  empty,
  saving,
  taken,
  onTake,
}: Shared & {
  number: number;
  proposal: ItemProposal;
  proposing: Proposing;
  description: string;
  reply: Reply;
  onReply: (next: (reply: Reply) => Reply) => void;
  // One of the three texts is typed and not saved; all three of the form are empty.
  textsTyped: boolean;
  onApplied: (protocol: Protocol) => void;
  empty: boolean;
  saving: boolean;
  taken: boolean;
  onTake: () => void;
}) {
  const id = useId();
  const [shown, setShown] = useState(false);
  const { apply, reject, pending, propose, templates } = proposing;
  const { questions, clarifications } = proposal;
  const several = questions.length > 1;
  const shared = { associationId, protocol, item };
  const template = templates?.find((x) => x.id === proposal.template_id);

  const answers = clarifications.flatMap((q, clarification) => {
    const text = reply.answers[q]?.trim();
    return text ? [{ clarification, text }] : [];
  });
  const change = reply.change.trim();
  const typed = answers.length > 0 || !!change;
  // What is typed here stays in sight: the block does not close over it.
  const open = !taken || shown || typed;
  const why = proposing.why(description) ?? (typed ? undefined : t.refineEmpty);
  const whyNotApply = textsTyped ? t.applyDirty : typed ? t.applyAnswers : undefined;
  // Used up with this proposal; an answer to an earlier one's question stays to be copied.
  const spent = () => onReply((r) => ({ answers: Object.fromEntries(Object.entries(r.answers).filter(([q]) => !clarifications.includes(q))), change: '' }));
  const refine = () => proposing.ask(description, { proposal_id: proposal.id, answers, change: change || null }, spent);

  const rejectButton = (
    <Button
      type="button"
      variant="ghost"
      disabled={reject.isPending || pending}
      onClick={() => reject.mutate({ associationId, protocolId: protocol.id, agendaItemId: item.id, proposalId: proposal.id }, { onSuccess: spent })}
    >
      {t.reject}
    </Button>
  );
  const linked = (itemDocumentId: string) => item.documents.find((d) => d.id === itemDocumentId);

  return (
    <section aria-label={t.titleOf(number)} className="space-y-4 rounded-lg border border-dashed border-primary/50 p-3">
      <h3 className="text-sm font-semibold">{t.title}</h3>
      {taken && (
        <div className="flex flex-wrap items-center gap-2">
          <p role="status" className="text-[13px]">
            {t.taken}
          </p>
          {!typed && (
            <Button type="button" size="sm" variant="ghost" aria-expanded={shown} onClick={() => setShown(!shown)}>
              {shown ? t.hide : t.show}
            </Button>
          )}
        </div>
      )}
      {open && (
        <>
          {!!templates?.length && <p className="text-[13px] text-muted-foreground">{template ? t.usedTemplate(template.name) : t.noTemplate}</p>}
          {several ? (
            <ol className="space-y-4">
              {questions.map((question, i) => (
                <li key={i} className="space-y-2 rounded-lg border p-3">
                  <h4 className="text-sm font-semibold">{t.question(i + 1)}</h4>
                  <p className="text-[13px] break-words">
                    {t.questionDocuments(
                      question.item_document_ids.flatMap((d) => (linked(d) ? [documentTitle(linked(d)!.document)] : [])).join(', ') || t.noDocuments,
                    )}
                  </p>
                  <Question question={question} named {...shared} />
                </li>
              ))}
            </ol>
          ) : (
            <Question question={questions[0]!} named={!item.subject} {...shared} />
          )}
          <p className="text-[13px] font-medium">{t.readIt}</p>

          {item.documents.length > 0 && <Documents item={item} questions={questions} />}

          {several && <p className="text-sm">{t.applyAbout}</p>}
          <div className="flex flex-wrap items-center gap-2">
            {several ? (
              <span className="flex items-center gap-1">
                <Button
                  type="button"
                  disabled={!!whyNotApply || apply.isPending || pending}
                  aria-describedby={whyNotApply ? `${id}-apply` : undefined}
                  onClick={() =>
                    apply.mutate(
                      { associationId, protocolId: protocol.id, agendaItemId: item.id, proposalId: proposal.id, data: { protocol_revision: protocol.revision } },
                      { onSuccess: (response) => onApplied(response.data) },
                    )
                  }
                >
                  {t.apply(questions.length)}
                </Button>
                {whyNotApply && <InfoHint id={`${id}-apply`}>{whyNotApply}</InfoHint>}
              </span>
            ) : (
              <Button
                type="button"
                disabled={saving}
                onClick={() => {
                  // Open over what is typed: it stays open when that is cleared.
                  if (typed) setShown(true);
                  onTake();
                }}
              >
                {empty ? t.take : t.replace}
              </Button>
            )}
            {rejectButton}
          </div>

          <div className="space-y-3 border-t pt-3">
            {clarifications.map((question, i) => (
              <div key={i} className="grid gap-1.5">
                <Label htmlFor={`${id}-answer-${i}`}>{question}</Label>
                <Textarea
                  id={`${id}-answer-${i}`}
                  rows={1}
                  maxLength={500}
                  disabled={pending}
                  value={reply.answers[question] ?? ''}
                  onChange={(e) => {
                    const { value } = e.target;
                    onReply((r) => ({ ...r, answers: { ...r.answers, [question]: value } }));
                  }}
                />
              </div>
            ))}
            {clarifications.length > 0 && <p className="text-[13px] text-muted-foreground">{t.optional}</p>}
            <div className="grid gap-1.5">
              <Label htmlFor={`${id}-change`}>{t.change}</Label>
              <Textarea
                id={`${id}-change`}
                rows={2}
                maxLength={1000}
                disabled={pending}
                value={reply.change}
                onChange={(e) => {
                  const { value } = e.target;
                  onReply((r) => ({ ...r, change: value }));
                }}
              />
            </div>
            <div className="flex items-center gap-1">
              <Button type="button" variant="outline" disabled={!!why} aria-describedby={why ? `${id}-refine` : undefined} onClick={refine}>
                {t.refine}
              </Button>
              {why && <InfoHint id={`${id}-refine`}>{why}</InfoHint>}
            </div>
          </div>
        </>
      )}
      {/* Outside the collapsed part: the text may have been taken while the refinement ran. */}
      {!pending && propose.variables?.data.refine && <ProposalRefused associationId={associationId} proposing={proposing} />}
      <Refused error={apply.error} onRetry={apply.reset} />
      <Refused error={reject.error} onRetry={reject.reset} />
    </section>
  );
}
