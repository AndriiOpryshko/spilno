// A save refused because of facts typed in the text (AC-123): they are listed, and a second press saves all the same.
import { Button } from '@/components/ui/button';
import { uk } from '@/i18n/uk';

import { InlineAlert } from '../inline-alert';
import type { ProblemError } from '../upload-refusal';

const t = uk.protocolLayouts.facts;

// The words as the person typed them; undefined for any other refusal.
export function typedFacts(error: unknown) {
  const info = (error as ProblemError | null)?.info as { code?: string; errors?: { detail: string }[] } | undefined;
  return info?.code === 'governance.sample_facts_unconfirmed' ? (info.errors ?? []).map((e) => e.detail) : undefined;
}

export function FactsConfirm({ facts, pending, onConfirm }: { facts: string[]; pending: boolean; onConfirm: () => void }) {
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
      <span className="mt-1 block font-semibold break-words">{facts.join(' · ')}</span>
    </InlineAlert>
  );
}
