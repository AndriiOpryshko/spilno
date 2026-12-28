import { useListBoardMembers } from '@/api/gen/endpoints/governance/governance';
import type { SignedMember } from '@/api/gen/model';
import { uk } from '@/i18n/uk';

// The name as printed; somebody who joined the board later is looked up in the roster.
export function useMemberName(associationId: string, board: SignedMember[], ids?: string[]) {
  const unknown = ids === undefined || ids.some((id) => !board.some((m) => m.id === id));
  const roster = useListBoardMembers(associationId, { limit: 100 }, { query: { retry: false, enabled: unknown } });
  return (id: string) => board.find((m) => m.id === id)?.full_name ?? roster.data?.data.items.find((m) => m.id === id)?.full_name ?? uk.protocolPage.poll.other;
}
