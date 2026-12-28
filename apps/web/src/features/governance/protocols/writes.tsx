import { useQueryClient, type QueryClient } from '@tanstack/react-query';

import {
  getGetAssociationSettingsQueryKey,
  getGetProtocolQueryKey,
  getGetSignedProtocolQueryKey,
  getListDocumentsQueryKey,
  getListProtocolsQueryKey,
  getSearchRegistryQueryKey,
} from '@/api/gen/endpoints/governance/governance';
import type { Protocol, SignedProtocol } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { AssociationProblemNotice } from '@/features/identity/association/suspended-notice';
import { isNoAccessProblem } from '@/features/identity/shell/entry';
import { RequestFallback } from '@/features/identity/shell/request-fallback';
import { boardOnlyText } from '@/features/identity/shell/use-rights';
import { uk } from '@/i18n/uk';

import { underKeys } from '../documents/shared';
import { InlineAlert } from '../inline-alert';
import type { ProblemError } from '../upload-refusal';

const t = uk.protocolPage;

// What a change of one protocol can make stale: the list, the renumbering, other protocols (all under the list's URL),
// the registry with its signed protocols, and the settings, whose first number is locked while a protocol holds a number.
export function invalidateProtocols(queryClient: QueryClient, associationId: string, except?: string) {
  const stale = underKeys(
    getListProtocolsQueryKey(associationId),
    getSearchRegistryQueryKey(associationId),
    getGetSignedProtocolQueryKey(associationId, ''),
    getGetAssociationSettingsQueryKey(associationId),
  );
  return queryClient.invalidateQueries({ predicate: (query) => query.queryKey[0] !== except && stale(query) });
}

// The answer to signing or correcting is the signed protocol from now on.
export function storeSigned(queryClient: QueryClient, associationId: string, response: { data: SignedProtocol }) {
  const queryKey = getGetSignedProtocolQueryKey(associationId, response.data.protocol_id);
  void queryClient.cancelQueries({ queryKey, exact: true });
  queryClient.setQueryData(queryKey, response);
  void invalidateProtocols(queryClient, associationId, queryKey[0]);
  void queryClient.invalidateQueries({ predicate: underKeys(getListDocumentsQueryKey(associationId)) });
}

// Every change of the protocol page goes through here: the answer is the protocol the page shows from now on.
export function useProtocolWrites(associationId: string, protocolId: string) {
  const queryClient = useQueryClient();
  const queryKey = getGetProtocolQueryKey(associationId, protocolId);
  const cached = () => queryClient.getQueryData<{ data: Protocol }>(queryKey)?.data;
  return {
    // The latest revision the page knows, for a request that was prepared earlier.
    latestRevision: (fallback: number) => cached()?.revision ?? fallback,
    reread: () => Promise.all([queryClient.invalidateQueries({ queryKey, exact: true }), invalidateProtocols(queryClient, associationId, queryKey[0])]),
    mutation: {
      onSuccess: async (response: { data: Protocol }) => {
        // A read already on its way may be older than this answer.
        await queryClient.cancelQueries({ queryKey, exact: true });
        if (response.data.revision >= (cached()?.revision ?? 0)) queryClient.setQueryData(queryKey, response);
        void invalidateProtocols(queryClient, associationId, queryKey[0]);
        void queryClient.invalidateQueries({ predicate: underKeys(getListDocumentsQueryKey(associationId)) });
      },
      // The page is behind: read it again, typed input stays in its form.
      onError: (error: unknown) => {
        const { status } = (error ?? {}) as ProblemError;
        if (status === 409 || status === 404) void queryClient.invalidateQueries({ queryKey, exact: true });
      },
    },
  };
}

export const codeOf = (error: unknown) => (error as ProblemError | null)?.info?.code;

// The answer to a write is lost: nobody knows whether the server did it.
export const isUnknownOutcome = (error: unknown) => {
  if (!error) return false;
  const { status } = error as ProblemError;
  return status === undefined || (status >= 500 && codeOf(error) !== 'governance.storage_unavailable');
};

export const pointersOf = (error: unknown) => {
  const { status, info } = (error ?? {}) as { status?: number; info?: { errors?: { pointer: string }[] } };
  return status === 422 ? (info?.errors ?? []).map((e) => e.pointer.replace(/^\//, '')) : [];
};

// Words a refused change: the code picks them, the only server text is the reason of a вимкнене ОСББ. `dismissible` for
// one that outlived its button or window, which nothing else on the page clears.
export function Refused({ error, onRetry, words, dismissible }: { error: unknown; onRetry: () => void; words?: Record<string, string>; dismissible?: boolean }) {
  if (!error) return null;
  const { status, info } = error as ProblemError;
  // RequestFallback navigates to /sign-in or /no-access.
  if (status === 401 || isNoAccessProblem(error)) return <RequestFallback error={error} onRetry={onRetry} />;
  const title =
    info?.code === 'identity.association_disabled'
      ? uk.association.disabled(info.detail ?? '')
      : (boardOnlyText(error) ?? words?.[info?.code ?? ''] ?? t.refusal[info?.code ?? ''] ?? (status === 404 ? t.gone : (words?.failed ?? t.refusal.failed!)));
  return (
    <InlineAlert
      title={title}
      action={
        dismissible && (
          <Button variant="outline" onClick={onRetry}>
            {t.lost.dismiss}
          </Button>
        )
      }
    />
  );
}

// An action that makes a final PDF can also be stopped by Google Drive.
export function FinalRefused({ associationId, ...refused }: { associationId: string } & React.ComponentProps<typeof Refused>) {
  const error = refused.error as ProblemError | null;
  if (error?.info?.code === 'governance.drive_not_connected') return <AssociationProblemNotice error={error} associationId={associationId} />;
  return <Refused {...refused} />;
}
