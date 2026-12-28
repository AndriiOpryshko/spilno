// A save refused because of facts typed in the text (AC-123): they are listed, and a second press saves all the same.
import { Button } from '@/components/ui/button';
import { uk } from '@/i18n/uk';

import { InlineAlert } from '../inline-alert';
import type { ProblemError } from '../upload-refusal';

const t = uk.protocolLayouts.facts;

type Fact = { pointer: string; detail: string };

// The words as the person typed them, with their field; undefined for any other refusal.
export function typedFacts(error: unknown) {
  const info = (error as ProblemError | null)?.info as { code?: string; errors?: Fact[] } | undefined;
  return info?.code === 'governance.sample_facts_unconfirmed' ? (info.errors ?? []) : undefined;
}

export function FactsConfirm({
  facts,
  fields = {},
  pending,
  onConfirm,
}: {
  facts: Fact[];
  // The label of each field by its pointer; a form of one text gives none.
  fields?: Record<string, string>;
  pending: boolean;
  onConfirm: () => void;
}) {
  return (
    <InlineAlert
      title={t.title}
      action={
        <Button type="button" variant="outline" disabled={pending} onClick={onConfirm}>
          {t.confirm}
        </Button>
      }
    >
      {t.text}
      {[...new Set(facts.map((f) => f.pointer))].map((pointer) => (
        <span key={pointer} className="mt-1 block break-words">
          {fields[pointer] && `${fields[pointer]}: `}
          <span className="font-semibold">{facts.flatMap((f) => (f.pointer === pointer ? [f.detail] : [])).join(' · ')}</span>
        </span>
      ))}
    </InlineAlert>
  );
}
