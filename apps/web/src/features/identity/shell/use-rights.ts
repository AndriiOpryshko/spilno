import { useGetSession } from '@/api/gen/endpoints/identity/identity';
import type { Membership, Principal } from '@/api/gen/model';
import { uk } from '@/i18n/uk';

import { useAllMemberships } from './use-all-memberships';

// What the signed-in person may write in one association; the server enforces the same (`identity.board_only`).
export function rightsOf(session: Principal | undefined, membership: Membership | undefined) {
  const canEdit = membership?.position === 'head' || membership?.position === 'member';
  // The admin of a one-association installation manages the roster, the storage, the association's data and the
  // protocol settings without a board seat.
  const canManage = canEdit || (!!membership && session?.hosted === false && session.is_operator);
  return { canEdit, canManage };
}

// Until both reads answer nothing may be written. `selfHosted` is false while the session is unknown.
export function useRights(associationId: string) {
  const session = useGetSession({ query: { retry: false, refetchOnMount: false } });
  const memberships = useAllMemberships({ refetchOnMount: false });
  const membership = memberships.data?.data.items.find((m) => m.association_id === associationId);
  return { ...rightsOf(session.data?.data, membership), selfHosted: session.data?.data.hosted === false };
}

// The words of a write refused to a reader, for a page that was open when the position changed.
export function boardOnlyText(error: unknown): string | undefined {
  const { status, info } = (error ?? {}) as { status?: number; info?: { code?: string } };
  return status === 403 && info?.code === 'identity.board_only' ? uk.association.boardOnly : undefined;
}
