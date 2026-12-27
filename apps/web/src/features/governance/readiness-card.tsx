import { Link } from '@tanstack/react-router';
import { useId } from 'react';

import type { BeforePdfIssue, Protocol } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { InfoHint } from '@/components/ui/info-hint';
import { uk } from '@/i18n/uk';

import { documentTitle } from './documents/shared';
import { StatusGlyph } from './status-glyph';

const t = uk.protocolPage.beforePdf;

function words(issue: BeforePdfIssue, protocol: Protocol) {
  const items = [...protocol.agenda_items].sort((a, b) => a.position - b.position);
  const index = items.findIndex((i) => i.id === issue.agenda_item_id);
  const linked = items[index]?.documents.find((d) => d.id === issue.item_document_id);
  const where = [index >= 0 && uk.protocolPage.item(index + 1), linked && documentTitle(linked.document)].filter(Boolean).join(', ');
  // No document to blame: a computed sum came to zero or less, or cannot be counted.
  const sum = issue.kind === 'value_missing' && issue.agenda_item_id && !issue.item_document_id;
  const text = [where, sum ? t.computedMissing : t.kind[issue.kind]].filter(Boolean).join(': ');
  return { text, documentId: linked?.document.id };
}

// «Перед PDF» (AC-64, AC-65): what the server found missing. It never stops editing or saving.
export function ReadinessCard({ associationId, protocol, canPrepare = true }: { associationId: string; protocol: Protocol; canPrepare?: boolean }) {
  const id = useId();
  const blocked = protocol.before_pdf.some((i) => i.blocking);

  return (
    <aside aria-labelledby={id} className="space-y-3 rounded-lg border bg-card p-4 shadow-[0_1px_3px_rgba(22,22,40,0.06),0_8px_24px_-4px_rgba(22,22,40,0.05)]">
      <h2 id={id} className="text-sm font-semibold">
        {t.title}
      </h2>
      {!blocked && (
        <p className="flex items-center gap-2 text-[13px]">
          <StatusGlyph state="done" /> {t.nothing}
        </p>
      )}
      {protocol.before_pdf.length > 0 && (
        <ul aria-labelledby={id} className="space-y-2 text-[13px]">
          {protocol.before_pdf.map((issue) => {
            const { text, documentId } = words(issue, protocol);
            return (
              <li key={`${issue.kind}-${issue.agenda_item_id}-${issue.item_document_id}`} className="flex items-start gap-2">
                <StatusGlyph state={issue.blocking ? 'attention' : 'neutral'} className="mt-0.5" />
                <span className={issue.blocking ? 'min-w-0 break-words' : 'min-w-0 break-words text-muted-foreground'}>
                  {documentId ? (
                    <Link className="underline" to="/o/$associationId/documents/$documentId" params={{ associationId, documentId }} search={{ protocol: protocol.id }}>
                      {text}
                    </Link>
                  ) : (
                    text
                  )}
                  {!issue.blocking && ` ${t.advice}`}
                </span>
              </li>
            );
          })}
        </ul>
      )}
      {canPrepare && (
        <div className="flex items-center gap-1">
          <Button disabled aria-describedby={`${id}-why`}>
            {t.prepare}
          </Button>
          <InfoHint id={`${id}-why`}>{t.notYet}</InfoHint>
        </div>
      )}
    </aside>
  );
}
