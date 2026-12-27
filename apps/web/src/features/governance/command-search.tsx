import { Link, useNavigate } from '@tanstack/react-router';
import { useEffect, useRef, useState } from 'react';

import { useListDocuments, useListProtocols } from '@/api/gen/endpoints/governance/governance';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogTitleWithHint } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { useRights } from '@/features/identity/shell/use-rights';
import { formatDate, uk } from '@/i18n/uk';

import { documentTitle, useDebounced } from './documents/shared';
import { NewProtocolDialog } from './protocols/new-protocol-dialog';

const t = uk.search;
const most = 5;
const row = 'block w-full rounded-md px-3 py-2 text-left text-sm break-words outline-none hover:bg-muted focus-visible:ring-2 focus-visible:ring-ring';

const pages = [
  { to: '/o/$associationId/protocols', label: uk.nav.protocols },
  { to: '/o/$associationId/documents', label: uk.nav.documents },
  { to: '/o/$associationId/association', label: uk.nav.association },
  { to: '/o/$associationId/roster', label: uk.nav.roster },
  { to: '/o/$associationId/registry', label: uk.nav.registry },
  { to: '/o/$associationId/settings', label: uk.nav.settings },
] as const;

// shortcut: finds among the 100 newest protocols; add `q` to listProtocols when an association has more.
const useNewestProtocols = (associationId: string, enabled = true) => useListProtocols(associationId, { limit: 100 }, { query: { enabled, retry: false } });

// «Пошук і команди»: opened by its button in the menu or ⌘K / Ctrl+K.
export function CommandSearch({ associationId, open, onOpenChange }: { associationId: string; open: boolean; onOpenChange: (open: boolean) => void }) {
  const [creating, setCreating] = useState(false);
  const navigate = useNavigate();

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      // `code`, not `key`: on a Ukrainian layout the same key types «л».
      if (e.code !== 'KeyK' || !(e.metaKey || e.ctrlKey) || e.shiftKey || e.altKey) return;
      e.preventDefault();
      // Never over another window: it may hold typed values.
      if (open || !document.querySelector('[role="dialog"]')) onOpenChange(!open);
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [open, onOpenChange]);

  const protocols = useNewestProtocols(associationId, creating);

  return (
    <>
      {open && (
        <SearchWindow associationId={associationId} onNew={() => setCreating(true)} onClose={() => onOpenChange(false)} />
      )}
      {creating && (
        <NewProtocolDialog
          associationId={associationId}
          protocols={protocols.data?.data.items ?? []}
          onCreated={(protocolId) => {
            setCreating(false);
            void navigate({ to: '/o/$associationId/protocols/$protocolId', params: { associationId, protocolId } });
          }}
          onClose={() => setCreating(false)}
        />
      )}
    </>
  );
}

// Mounted only while open, so every opening starts empty.
function SearchWindow({
  associationId,
  onNew,
  onClose,
}: {
  associationId: string;
  onNew: () => void;
  onClose: () => void;
}) {
  const { canEdit } = useRights(associationId);
  const protocols = useNewestProtocols(associationId);
  const [text, setText] = useState('');
  const results = useRef<HTMLDivElement>(null);
  const typed = text.trim();
  const q = useDebounced(typed);
  const documents = useListDocuments(associationId, { q, limit: most }, { query: { enabled: q !== '', retry: false } });

  const has = (label: string) => label.toLocaleLowerCase('uk').includes(typed.toLocaleLowerCase('uk'));
  const foundPages = pages.filter((p) => has(p.label));
  const canCreate = canEdit && has(uk.protocols.new);
  const foundProtocols = typed
    ? (protocols.data?.data.items ?? [])
        .map((p) => ({ id: p.id, name: p.agenda_subjects.join(' · ') || uk.protocols.untitled, details: [p.number !== null && uk.registry.number(p.number), uk.protocols.meeting(formatDate(p.meeting_date))].filter(Boolean).join(' · ') }))
        .filter((p) => has(`${p.name} ${p.details}`))
        .slice(0, most)
    : [];
  // The answer to an earlier text is not shown under the new one.
  const foundDocuments = typed && q === typed ? (documents.data?.data.items ?? []) : [];
  const failed = typed !== '' && (protocols.isError || documents.isError);
  const loading = typed !== '' && !failed && (q !== typed || documents.isFetching || protocols.isPending);
  const nothing = !canCreate && foundPages.length + foundProtocols.length + foundDocuments.length === 0;

  const rows = () => [...(results.current?.querySelectorAll<HTMLElement>('a, button[data-row]') ?? [])];
  const onKeyDown = (e: React.KeyboardEvent<HTMLElement>) => {
    const all = rows();
    const at = all.indexOf(document.activeElement as HTMLElement);
    if (e.key === 'Enter' && at < 0 && e.target instanceof HTMLInputElement) {
      e.preventDefault();
      all[0]?.click();
    } else if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault();
      const next = at + (e.key === 'ArrowDown' ? 1 : -1);
      if (next < 0) e.currentTarget.querySelector('input')?.focus();
      else all[next]?.focus();
    }
  };

  return (
    <Dialog open onOpenChange={(next) => !next && onClose()}>
      <DialogContent className="max-h-[80svh]" onKeyDown={onKeyDown}>
        <DialogTitleWithHint hint={t.hint}>{uk.app.search}</DialogTitleWithHint>
        <Input type="search" aria-label={uk.app.search} placeholder={t.placeholder} maxLength={200} value={text} onChange={(e) => setText(e.target.value)} />
        <div ref={results} className="-mx-3 min-h-0 space-y-3 overflow-y-auto px-3 py-1" aria-busy={loading}>
          {canCreate && (
            <Group label={t.commands}>
              <li>
                <button
                  type="button"
                  data-row
                  className={row}
                  onClick={() => {
                    onClose();
                    onNew();
                  }}
                >
                  {uk.protocols.new}
                </button>
              </li>
            </Group>
          )}
          {foundPages.length > 0 && (
            <Group label={t.pages}>
              {foundPages.map((p) => (
                <li key={p.to}>
                  <Link to={p.to} params={{ associationId }} className={row} onClick={onClose}>
                    {p.label}
                  </Link>
                </li>
              ))}
            </Group>
          )}
          {foundProtocols.length > 0 && (
            <Group label={uk.nav.protocols}>
              {foundProtocols.map((p) => (
                <li key={p.id}>
                  <Link to="/o/$associationId/protocols/$protocolId" params={{ associationId, protocolId: p.id }} className={row} onClick={onClose}>
                    {p.name}
                    <span className="block text-xs text-muted-foreground">{p.details}</span>
                  </Link>
                </li>
              ))}
            </Group>
          )}
          {foundDocuments.length > 0 && (
            <Group label={uk.nav.documents}>
              {foundDocuments.map((d) => (
                <li key={d.id}>
                  <Link to="/o/$associationId/documents/$documentId" params={{ associationId, documentId: d.id }} className={row} onClick={onClose}>
                    {documentTitle(d)}
                    <span className="block text-xs text-muted-foreground">{[d.card.counterparty, documentTitle(d) !== d.file.original_name && d.file.original_name].filter(Boolean).join(' · ')}</span>
                  </Link>
                </li>
              ))}
            </Group>
          )}
        </div>
        <p role="status" className="text-[13px] text-muted-foreground empty:hidden">
          {failed ? t.failed : loading ? t.loading : nothing ? t.nothing : ''}
        </p>
        {failed && (
          <Button
            variant="outline"
            onClick={() => {
              if (protocols.isError) void protocols.refetch();
              if (documents.isError) void documents.refetch();
            }}
          >
            {uk.association.retry}
          </Button>
        )}
      </DialogContent>
    </Dialog>
  );
}

function Group({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <section aria-label={label}>
      <h3 className="px-3 pb-1 text-xs font-medium text-muted-foreground">{label}</h3>
      <ul>{children}</ul>
    </section>
  );
}
