import { Link, useNavigate, useParams } from '@tanstack/react-router';
import { useCallback } from 'react';

import { useGetDocument } from '@/api/gen/endpoints/governance/governance';
import type { LibraryDocumentDetail } from '@/api/gen/model';
import { TopBar } from '@/components/app-shell';
import { Button } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';
import { isNoAccessProblem } from '@/features/identity/shell/entry';
import { RequestFallback } from '@/features/identity/shell/request-fallback';
import { useRights } from '@/features/identity/shell/use-rights';
import { formatDate, uk } from '@/i18n/uk';

import { isDisabledProblem, useAssociationName } from '../association';
import { InlineAlert } from '../inline-alert';
import { CardForm } from './card-form';
import { DeleteDocument } from './delete-document';
import { DocumentPreview } from './document-preview';
import { SplitSiblings } from './split';
import { documentTitle, ProtocolLinks, StateBadge, versionOf } from './shared';

const t = uk.documents;

// `protocol` is the protocol the card was opened from: the way back leads there and follows the versions.
export function DocumentScreen({ documentId, protocol, split }: { documentId: string; protocol?: string; split?: string[] }) {
  const { associationId } = useParams({ from: '/o/$associationId' });
  const associationName = useAssociationName(associationId);
  const navigate = useNavigate();
  // After a split the pressed button is gone: the cursor goes to the name of the opened document.
  const focusTitle = useCallback((element: HTMLHeadingElement | null) => element?.focus(), []);
  const { canEdit } = useRights(associationId);
  const query = useGetDocument(associationId, documentId, { query: { retry: false } });
  const status = (query.error as { status?: number } | null)?.status;
  // A document that is gone is not shown from the cache.
  const detail = status === 404 ? undefined : query.data?.data;
  const disabled = isDisabledProblem(query.error);
  // A failed refetch keeps the card (and what was typed) on screen, unless the access itself is gone.
  const fallback = query.isError && !disabled && (!detail || status === 401 || isNoAccessProblem(query.error));
  const backTo = protocol
    ? { label: t.backToProtocol, to: `/o/${associationId}/protocols/${protocol}` }
    : { label: uk.nav.documents, to: `/o/${associationId}/documents` };
  const back = (
    <Button variant="outline" asChild>
      <Link to={backTo.to}>{backTo.label}</Link>
    </Button>
  );
  const open = (document: { id: string }) =>
    void navigate({ to: '/o/$associationId/documents/$documentId', params: { associationId, documentId: document.id }, search: { protocol } });

  return (
    <>
      <TopBar crumbs={[backTo, ...(detail ? [{ label: documentTitle(detail) }] : [])]} associationName={associationName} />
      <div className="space-y-6 px-4 py-6 lg:px-8 lg:py-8">
        {query.isPending && (
          <div aria-busy>
            <Skeleton className="h-40 w-full rounded-lg" />
          </div>
        )}
        {fallback && status === 404 && <InlineAlert title={t.notFound} action={back} />}
        {fallback && status !== 404 && <RequestFallback error={query.error} onRetry={() => void query.refetch()} action={back} />}
        {detail && !disabled && (
          <div className="grid gap-6 lg:grid-cols-2">
            <div className="min-w-0 space-y-6">
              <header className="space-y-3">
                <div className="flex flex-wrap items-center gap-3">
                  <h1 ref={split ? focusTitle : undefined} tabIndex={split ? -1 : undefined} className="min-w-0 text-[26px] font-semibold break-words lg:text-[28px]">{documentTitle(detail)}</h1>
                  <StateBadge state={detail.card.amounts_state} />
                  {canEdit && (
                    <DeleteDocument
                      key={detail.id}
                      associationId={associationId}
                      documentId={detail.id}
                      title={documentTitle(detail)}
                      usedIn={detail.used_in}
                      // Typed card fields go with the document: nothing to ask about.
                      onDeleted={() =>
                        protocol
                          ? navigate({ to: '/o/$associationId/protocols/$protocolId', params: { associationId, protocolId: protocol }, ignoreBlocker: true })
                          : navigate({ to: '/o/$associationId/documents', params: { associationId }, ignoreBlocker: true })
                      }
                    />
                  )}
                </div>
                <Versions associationId={associationId} detail={detail} protocol={protocol} />
                {split && <SplitSiblings associationId={associationId} documentId={detail.id} split={split} protocol={protocol} />}
                {detail.used_in.length > 0 && (
                  <p className="text-sm text-muted-foreground">
                    {t.usedInCard} <ProtocolLinks associationId={associationId} uses={detail.used_in} />
                  </p>
                )}
                {detail.superseded && (
                  <p className="text-sm">
                    {t.replaced}{' '}
                    <Link className="underline" to="/o/$associationId/documents/$documentId" params={{ associationId, documentId: detail.versions.at(-1)!.id }} search={{ protocol }}>
                      {t.latest}
                    </Link>
                  </p>
                )}
              </header>
              <CardForm
                associationId={associationId}
                detail={detail}
                protocol={protocol}
                fromSplit={split?.includes(detail.id)}
                refetch={() => query.refetch()}
                onUploaded={open}
              />
            </div>
            <DocumentPreview associationId={associationId} file={detail.file} />
          </div>
        )}
      </div>
    </>
  );
}

function Versions({ associationId, detail, protocol }: { associationId: string; detail: LibraryDocumentDetail; protocol?: string }) {
  return (
    <nav aria-label={t.versions}>
      <ul className="flex flex-wrap gap-x-4 gap-y-1 text-sm">
        {detail.versions.map((v) => (
          <li key={v.id}>
            <Link
              className={v.id === detail.id ? 'font-semibold' : 'underline'}
              to="/o/$associationId/documents/$documentId"
              params={{ associationId, documentId: v.id }}
              search={{ protocol }}
            >
              {t.version(versionOf(v, detail.versions), formatDate(v.created_at))}
            </Link>
          </li>
        ))}
      </ul>
    </nav>
  );
}
