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
import { SlotCard } from '../slots/slot-card';
import { documentsOf } from './computed';
import { DecisionText, ItemTexts } from './decision-text';
import { ItemDocuments } from './item-documents';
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
  const [draft, setDraft] = useState<{ at: string; base: Values; values: Values }>();
  const dirty = !!draft && !same(draft.values, draft.base);
  const values = dirty ? draft.values : fromItem(item);
  const theirs = dirty && draft.at !== item.wording_revised_at;
  const { canEdit } = useRights(associationId);
  const editable = canEdit && protocol.state === 'draft';

  useEffect(() => {
    onUnsaved(item.id, dirty ? { item, number } : undefined);
  }, [item, number, dirty, onUnsaved]);
  useEffect(() => () => onUnsaved(item.id, undefined), [item.id, onUnsaved]);

  const change = (patch: Partial<Values>) =>
    setDraft((d) => {
      const from = d && !same(d.values, d.base) ? d : { at: item.wording_revised_at, base: fromItem(item), values: fromItem(item) };
      return { ...from, values: { ...from.values, ...patch } };
    });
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
          // Taking a proposal comes with board-protocol T48.
          proposal_id: null,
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
  const lost = dirty && (gone || !editable) && (
    <div className="space-y-3">
      <InlineAlert title={gone ? t.lost.deleted : protocol.state === 'draft' ? uk.association.boardOnly : t.lost.locked} />
      <div role="group" aria-label={t.lost.label} className="space-y-2 rounded-lg border p-3">
        <p className="text-sm font-medium break-words">{values.subject || t.noSubject}</p>
        {values.description && <p className="text-sm break-words whitespace-pre-wrap">{values.description}</p>}
        <ItemTexts associationId={associationId} texts={values} item={item} protocol={protocol} />
      </div>
      <Button type="button" variant="outline" onClick={() => setDraft(undefined)}>
        {t.lost.dismiss}
      </Button>
    </div>
  );
  if (gone) {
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
                  { onSuccess: () => setDraft(undefined) },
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
