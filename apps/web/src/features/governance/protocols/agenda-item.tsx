import { useEffect, useId, useState } from 'react';

import { useDeleteAgendaItem, useSaveAgendaItemWording } from '@/api/gen/endpoints/governance/governance';
import type { AgendaItem, Protocol, TextFragment } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import { useRights } from '@/features/identity/shell/use-rights';
import { formatDateTime, uk } from '@/i18n/uk';

import { ConfirmDelete } from '../confirm-delete';
import { InlineAlert } from '../inline-alert';
import { AskProposal, useProposing } from './ask-proposal';
import { SlotCard } from '../slots/slot-card';
import { documentsOf } from './computed';
import { DecisionText, ItemTexts } from './decision-text';
import { ItemDocuments } from './item-documents';
import { Proposal, type Reply } from './proposal';
import { pointersOf, Refused, useProtocolWrites } from './writes';

const t = uk.protocolPage;

// In the order they are read; the last is the one that is printed as the decision.
const texts = [
  { name: 'report_fragments', label: t.report, hint: t.reportHint, example: t.reportExample },
  { name: 'motion_fragments', label: t.motion, hint: t.motionHint, example: t.motionExample },
  { name: 'fragments', label: t.text, hint: t.textHint, example: t.textExample },
] as const;
type Texts = Record<(typeof texts)[number]['name'], TextFragment[]>;
type Values = Texts & { subject: string; description: string };
const fromItem = (item: AgendaItem): Values => ({
  subject: item.subject ?? '',
  description: item.description ?? '',
  report_fragments: item.report_fragments,
  motion_fragments: item.motion_fragments,
  fragments: item.fragments,
});
const all = (v: Texts) => texts.flatMap(({ name }) => v[name]);
const same = (a: Values, b: Values) => JSON.stringify(a) === JSON.stringify(b);
// `proposalId`: the proposal the texts were taken from; `before`: what the form held before the first replace, to give
// back until one of the three texts is typed, and `subject`, the name a replace filled.
type Draft = { at: string; base: Values; values: Values; proposalId?: string; before?: { draft: Draft | undefined; subject?: string } };
const noReply: Reply = { answers: {}, change: '' };

interface ItemProps {
  associationId: string;
  protocol: Protocol;
  item: AgendaItem;
  number: number;
  // The item was deleted elsewhere and stays only for what was typed in it.
  gone?: boolean;
  // Told whether the item holds input that leaving the page would lose.
  onUnsaved: (itemId: string, held: { item: AgendaItem; number: number } | undefined) => void;
}

export function Item({ associationId, protocol, item, number, gone, onUnsaved }: ItemProps) {
  const id = useId();
  const formId = `${id}-form`;
  const writes = useProtocolWrites(associationId, protocol.id);
  const save = useSaveAgendaItemWording({ mutation: writes.mutation });
  const remove = useDeleteAgendaItem({ mutation: writes.mutation });
  // What the person types, and the wording they started from. Until then the form follows the server; from then on
  // a refetch changes neither, and somebody else's wording is not written over without being asked (AC-59).
  const [draft, setDraft] = useState<Draft>();
  const dirty = !!draft && !same(draft.values, draft.base);
  const values = dirty ? draft.values : fromItem(item);
  const theirs = dirty && draft.at !== item.wording_revised_at;
  const { canEdit } = useRights(associationId);
  const editable = canEdit && protocol.state === 'draft';

  // What was typed beside the proposal, to have it redone.
  const [reply, setReply] = useState(noReply);
  const replied = [reply.change, ...Object.values(reply.answers)].filter((x) => x.trim());
  const unsaved = dirty || replied.length > 0 || !!draft?.before?.draft;
  const proposing = useProposing(associationId, protocol, item, editable);
  // Still offered, and its texts are in the form.
  const taken = dirty && !!item.proposal && draft.proposalId === item.proposal.id && all(values).length > 0;
  // Unless nothing was unsaved then and the form follows the server already.
  const before = draft?.before && (dirty || draft.before.draft) ? draft.before : undefined;
  // The person's own unsaved texts that a replace took out of the form.
  const own = draft?.before?.draft;
  const replaced = own && texts.some(({ name }) => JSON.stringify(own.values[name]) !== JSON.stringify(own.base[name])) ? own.values : undefined;
  // What was typed for the model and has no field: no proposal, or one that does not ask that question.
  const asks = item.proposal?.clarifications ?? [];
  const unasked = Object.entries(reply.answers).filter(([question, answer]) => answer.trim() && !asks.includes(question));
  const wish = item.proposal ? '' : reply.change.trim();

  useEffect(() => {
    onUnsaved(item.id, unsaved ? { item, number } : undefined);
  }, [item, number, unsaved, onUnsaved]);
  useEffect(() => () => onUnsaved(item.id, undefined), [item.id, onUnsaved]);

  const change = (patch: Partial<Values>) =>
    setDraft((d) => {
      const fresh = { at: item.wording_revised_at, base: fromItem(item), values: fromItem(item), before: d?.before?.draft ? d.before : undefined };
      const from = d && !same(d.values, d.base) ? d : fresh;
      // The name and «Ваш опис» are not what a replace changes: typing them keeps the way back.
      const retyped = texts.some(({ name }) => name in patch);
      return { ...from, before: retyped ? undefined : from.before, values: { ...from.values, ...patch } };
    });
  // «Створити пункти» replaced the wording: what was typed stays, unsaved, on top of the new one.
  const rebase = (applied: Protocol) => {
    const next = applied.agenda_items.find((i) => i.id === item.id);
    if (!next) return;
    setDraft((d) => {
      if (!d) return undefined;
      const base = fromItem(next);
      const typed = Object.entries(d.values).filter(([key, value]) => JSON.stringify(value) !== JSON.stringify(d.base[key as keyof Values]));
      return { at: next.wording_revised_at, base, values: { ...base, ...Object.fromEntries(typed) } };
    });
  };
  const take = () => {
    const question = item.proposal!.questions[0]!;
    setDraft({
      at: dirty ? draft.at : item.wording_revised_at,
      base: dirty ? draft.base : fromItem(item),
      values: {
        ...values,
        subject: values.subject || (question.subject ?? ''),
        report_fragments: question.report_fragments,
        motion_fragments: question.motion_fragments,
        fragments: question.fragments,
      },
      proposalId: item.proposal!.id,
      before: {
        draft: draft?.before ? draft.before.draft : dirty ? draft : undefined,
        subject: !values.subject && question.subject ? question.subject : draft?.before?.subject,
      },
    });
  };
  // Gives back the three texts, and the name a replace filled; what was typed elsewhere since stays.
  const undo = () => {
    const { draft: old, subject } = draft!.before!;
    const from = old ?? { at: draft!.at, base: fromItem(item), values: fromItem(item) };
    const held = old?.values ?? draft!.base;
    const since = (key: 'subject' | 'description') =>
      values[key] === held[key] || (key === 'subject' && values.subject === subject) ? from.values[key] : values[key];
    setDraft({ ...from, values: { ...from.values, subject: since('subject'), description: since('description') } });
  };
  const send = () =>
    save.mutate(
      {
        associationId,
        protocolId: protocol.id,
        agendaItemId: item.id,
        data: {
          protocol_revision: protocol.revision,
          subject: values.subject || null,
          description: values.description || null,
          report_fragments: values.report_fragments,
          motion_fragments: values.motion_fragments,
          fragments: values.fragments,
          proposal_id: taken ? item.proposal!.id : null,
        },
      },
      { onSuccess: () => setDraft(undefined) },
    );
  const submit = (e: React.FormEvent) => {
    e.preventDefault();
    save.reset();
    // The conflict is on screen with its own two answers.
    if (!theirs) send();
  };

  const named = pointersOf(save.error);
  // The server names a fragment both for a long text and for a value of a document that left the item.
  const goneValue = (list: TextFragment[]) => list.some((f) => documentsOf(f).some((d) => !item.documents.some((x) => x.id === d)));
  const errorOf = (field: string) => {
    if (!named.some((p) => p === field || p.startsWith(`${field}/`))) return undefined;
    const list = texts.find((x) => x.name === field)?.name;
    return list && goneValue(values[list]) && named.some((p) => p.startsWith(`${list}/`)) ? t.goneValue : t.fieldErrors[field];
  };
  const unexplained = !!save.error && !(named.length > 0 && named.every((p) => t.fieldErrors[p.split('/')[0]!]));
  const author = item.wording_author_member_id
    ? protocol.roster_in_force.find((m) => m.id === item.wording_author_member_id)?.full_name
    : t.assistant;
  const fieldError = (field: string) =>
    errorOf(field) && (
      <p id={`${id}-${field}-error`} className="text-[13px] text-destructive">
        {errorOf(field)}
      </p>
    );
  const invalid = (field: string) => ({ 'aria-invalid': errorOf(field) ? true : undefined, 'aria-describedby': errorOf(field) ? `${id}-${field}-error` : undefined });

  // What was typed and can no longer be saved stays to be copied.
  const lost = unsaved && (gone || !editable) && (
    <div className="space-y-3">
      <InlineAlert title={gone ? t.lost.deleted : protocol.state === 'draft' ? uk.association.boardOnly : t.lost.locked} />
      <div role="group" aria-label={t.lost.label} className="space-y-2 rounded-lg border p-3">
        <p className="text-sm font-medium break-words">{values.subject || t.noSubject}</p>
        {values.description && <p className="text-sm break-words whitespace-pre-wrap">{values.description}</p>}
        <ItemTexts associationId={associationId} texts={values} item={item} protocol={protocol} />
        {replied.length > 0 && (
          <p className="text-sm break-words whitespace-pre-wrap">
            {t.proposal.typed}: {replied.join('; ')}
          </p>
        )}
      </div>
      {replaced && (
        <div role="group" aria-label={t.proposal.replacedText} className="space-y-2 rounded-lg border p-3">
          <p className="text-sm font-medium">{t.proposal.replacedText}</p>
          <ItemTexts associationId={associationId} texts={replaced} item={item} protocol={protocol} headed />
        </div>
      )}
      <Button
        type="button"
        variant="outline"
        onClick={() => {
          setDraft(undefined);
          setReply(noReply);
        }}
      >
        {t.lost.dismiss}
      </Button>
    </div>
  );
  // From the start of the vote to the signature only typed, unsaved text is shown: a card may have changed since the PDF.
  if (gone || protocol.state === 'ready_for_vote' || protocol.state === 'ready_for_signing') {
    return (
      <section aria-labelledby={`${id}-title`} className="space-y-3 rounded-lg border bg-card px-4 py-4 md:px-6">
        <h2 id={`${id}-title`} className="text-base font-semibold">
          {t.item(number)}
        </h2>
        {lost}
      </section>
    );
  }

  return (
    <article aria-labelledby={`${id}-title`} className="overflow-hidden rounded-lg border bg-card">
      <div className="space-y-4 px-4 py-4 md:px-6">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <h2 id={`${id}-title`} className="min-w-0 text-base font-semibold break-words">
            {t.item(number)}
            {item.subject && ` · ${item.subject}`}
          </h2>
          {editable && (
            <ConfirmDelete
              action={t.removeItem}
              label={t.removeItemLabel(number)}
              title={t.removeItemTitle(number)}
              text={t.removeItemText}
              pending={remove.isPending}
              error={remove.error}
              refusals={t.removeItemRefusals}
              onConfirm={() =>
                remove.mutate(
                  { associationId, protocolId: protocol.id, agendaItemId: item.id, params: { protocol_revision: protocol.revision } },
                  // The person's own delete: what was typed here goes with the item, not kept as «deleted elsewhere».
                  {
                    onSuccess: () => {
                      setDraft(undefined);
                      setReply(noReply);
                    },
                  },
                )
              }
              onClose={remove.reset}
            />
          )}
        </div>

        {/* The fields name this form: the documents between them have a form of their own. */}
        {editable && <form id={formId} noValidate onSubmit={submit} />}

        {editable && (
          <div className="grid gap-1.5">
            <Label htmlFor={`${id}-subject`}>{t.subject}</Label>
            <Input
              id={`${id}-subject`}
              form={formId}
              disabled={save.isPending}
              {...invalid('subject')}
              value={values.subject}
              onChange={(e) => change({ subject: e.target.value })}
            />
            {fieldError('subject')}
          </div>
        )}

        <ItemDocuments associationId={associationId} protocol={protocol} item={item} typed={all(values)} />

        {editable ? (
          <>
            <div className="grid gap-1.5">
              <Label htmlFor={`${id}-description`}>{t.description}</Label>
              <Textarea
                id={`${id}-description`}
                form={formId}
                rows={2}
                disabled={save.isPending}
                {...invalid('description')}
                value={values.description}
                onChange={(e) => change({ description: e.target.value })}
              />
              {fieldError('description')}
            </div>
            <AskProposal associationId={associationId} item={item} description={values.description} proposing={proposing} />
            {texts.map(({ name, label, hint, example }) => (
              <DecisionText
                key={name}
                associationId={associationId}
                protocol={protocol}
                item={item}
                form={formId}
                disabled={save.isPending}
                label={label}
                hint={hint}
                placeholder={example}
                main={name === 'fragments'}
                error={errorOf(name)}
                value={values[name]}
                saved={item[name]}
                onChange={(next) => change({ [name]: next })}
              />
            ))}
            {before && (
              <Button type="button" size="sm" variant="outline" disabled={save.isPending} onClick={undo}>
                {t.proposal.undo}
              </Button>
            )}
            {(unasked.length > 0 || wish) && (
              <div className="space-y-2">
                <div role="group" aria-label={t.proposal.typed} className="space-y-1 rounded-lg border p-3">
                  <p className="text-sm font-medium">{t.proposal.typed}</p>
                  {unasked.map(([question, answer]) => (
                    <p key={question} className="text-sm break-words whitespace-pre-wrap">
                      {question}: {answer}
                    </p>
                  ))}
                  {wish && (
                    <p className="text-sm break-words whitespace-pre-wrap">
                      {t.proposal.change}: {wish}
                    </p>
                  )}
                </div>
                <Button
                  type="button"
                  variant="outline"
                  onClick={() =>
                    setReply((r) => ({
                      answers: Object.fromEntries(Object.entries(r.answers).filter(([question]) => asks.includes(question))),
                      change: item.proposal ? r.change : '',
                    }))
                  }
                >
                  {t.lost.dismiss}
                </Button>
              </div>
            )}
            {item.proposal && (
              <Proposal
                key={item.proposal.id}
                associationId={associationId}
                protocol={protocol}
                item={item}
                number={number}
                proposal={item.proposal}
                proposing={proposing}
                description={values.description}
                reply={reply}
                onReply={setReply}
                textsTyped={dirty && texts.some(({ name }) => JSON.stringify(draft.values[name]) !== JSON.stringify(draft.base[name]))}
                onApplied={rebase}
                empty={all(values).length === 0}
                saving={save.isPending}
                taken={taken}
                onTake={take}
              />
            )}
          </>
        ) : (
          <>
            {item.description && (
              <div className="space-y-1">
                <h3 className="text-sm font-medium">{t.description}</h3>
                <p className="text-sm break-words whitespace-pre-wrap">{item.description}</p>
              </div>
            )}
            <ItemTexts associationId={associationId} texts={item} item={item} protocol={protocol} headed />
          </>
        )}

        {lost}
        <p className="text-xs text-muted-foreground">
          {t.textChanged(formatDateTime(item.wording_revised_at))}
          {author && ` · ${author}`}
        </p>

        {editable && theirs && (
          <div className="space-y-3">
            <InlineAlert title={t.theirs} />
            <div role="group" aria-label={t.saved} className="space-y-1 rounded-lg border p-3">
              <p className="text-xs font-semibold text-muted-foreground">{t.saved}</p>
              <p className="text-sm font-medium break-words">{item.subject ?? t.noSubject}</p>
              {item.description && <p className="text-sm break-words whitespace-pre-wrap">{item.description}</p>}
              <ItemTexts associationId={associationId} texts={item} item={item} protocol={protocol} />
            </div>
            <div className="flex flex-wrap gap-2">
              <Button
                type="button"
                variant="outline"
                disabled={save.isPending}
                onClick={() => {
                  save.reset();
                  setDraft(undefined);
                }}
              >
                {t.takeSaved}
              </Button>
              <Button
                type="button"
                disabled={save.isPending}
                onClick={() => {
                  save.reset();
                  send();
                }}
              >
                {t.saveMine}
              </Button>
            </div>
          </div>
        )}
        {editable && !theirs && unexplained && <Refused error={save.error} onRetry={save.reset} />}
        {editable && (
          <Button type="submit" form={formId} aria-label={t.saveItem(number)} disabled={save.isPending}>
            {save.isPending ? t.saving : t.save}
          </Button>
        )}
      </div>

      {item.slots.length > 0 && (
        <div className="border-t">
          <h3 className="px-4 pt-3 text-sm font-semibold md:px-6">{t.slots}</h3>
          {item.slots.map((slot) => (
            <SlotCard key={slot.id} slot={slot} documents={protocol.documents} members={protocol.roster_in_force} />
          ))}
        </div>
      )}
    </article>
  );
}
