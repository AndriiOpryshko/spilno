import { Link } from '@tanstack/react-router';

import { useGetSession } from '@/api/gen/endpoints/identity/identity';
import { Button } from '@/components/ui/button';
import { uk } from '@/i18n/uk';

import { useAllMemberships } from './use-all-memberships';
import { rightsOf } from './use-rights';

const t = uk.association.adminOffBoard;

// Tells the admin who is on no roster why nothing can be written here, and where to add themselves.
export function AdminBoardHint({ associationId }: { associationId: string }) {
  const session = useGetSession({ query: { retry: false, refetchOnMount: false } }).data?.data;
  const membership = useAllMemberships({ refetchOnMount: false }).data?.data.items.find((m) => m.association_id === associationId);
  // An admin who is the ревізор chose to read only.
  if (!session || !membership || membership.position !== null || !rightsOf(session, membership).canManage) return null;
  return (
    <div role="note" className="flex flex-wrap items-center justify-between gap-3 rounded-lg border bg-card px-4 py-3">
      <div className="min-w-0">
        <p className="font-semibold">{t.title}</p>
        <p className="text-[13px] break-words text-muted-foreground">{t.hint(session.email)}</p>
      </div>
      <Button asChild variant="outline">
        <Link to="/o/$associationId/roster" params={{ associationId }}>
          {t.action}
        </Link>
      </Button>
    </div>
  );
}
