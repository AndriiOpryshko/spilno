// «Перегляд» (AC-119–AC-121): the PDF that would go to the vote, made anew by the server after each save.
import { keepPreviousData } from '@tanstack/react-query';
import { useId, useState } from 'react';

import { usePreviewProtocol } from '@/api/gen/endpoints/governance/governance';
import type { Protocol } from '@/api/gen/model';
import { uk } from '@/i18n/uk';

import { PdfPages } from '../pdf-pages';

const t = uk.protocolPage.preview;

// The colours the printer draws under the words (adapters/pdf/marks.go), on the white of the page in both themes.
const marks = { proposal: 'rgb(205 228 255)', unsure: 'rgb(255 236 140)', fact: 'rgb(255 190 175)' } as const;

// What the colours of a preview mean; also beside the preview of a sample.
export function MarksLegend({ marks: shown }: { marks: (keyof typeof marks)[] }) {
  return (
    <ul aria-label={t.legend} className="flex flex-wrap gap-x-4 gap-y-1 text-[13px]">
      {shown.map((mark) => (
        <li key={mark} className="flex items-center gap-1.5">
          <span aria-hidden className="size-3 shrink-0 rounded-sm border" style={{ background: marks[mark] }} />
          {t.marks[mark]}
        </li>
      ))}
    </ul>
  );
}

export function ProtocolPreview({ associationId, protocol, enabled }: { associationId: string; protocol: Protocol; enabled: boolean }) {
  const id = useId();
  const [withProposals, setWithProposals] = useState(true);
  const offered = protocol.agenda_items.some((i) => i.proposal);
  const proposals = offered && withProposals;
  // Its URL is under the protocols' one, so every write of the page reads it again (writes.tsx).
  const query = usePreviewProtocol(associationId, protocol.id, { proposals }, { query: { enabled, retry: false, placeholderData: keepPreviousData } });

  return (
    <section aria-labelledby={id} className="space-y-2">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 id={id} className="text-base font-semibold">
          {t.title}
        </h2>
        {offered && (
          <label className="flex min-h-9 items-center gap-2 text-sm">
            <input type="checkbox" role="switch" className="size-4 accent-primary" checked={withProposals} onChange={(e) => setWithProposals(e.target.checked)} />
            {t.withProposals}
          </label>
        )}
      </div>
      <p className="text-[13px] text-muted-foreground">{t.unsaved}</p>
      <MarksLegend marks={proposals ? ['proposal', 'unsure', 'fact'] : ['unsure', 'fact']} />
      <PdfPages query={query} label={t.pages} words={t.refusal} className="lg:max-h-[calc(100svh-12rem)]" />
    </section>
  );
}
