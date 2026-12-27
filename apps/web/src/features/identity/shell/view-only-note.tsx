import { cn } from 'cn';

import { uk } from '@/i18n/uk';

import { useRights } from './use-rights';

// Says once, by the account, that the pages offer this person nothing to change.
export function ViewOnlyNote({ associationId, className }: { associationId: string; className?: string }) {
  const { canEdit, canManage } = useRights(associationId);
  return canEdit ? null : <p data-slot="view-only" className={cn('text-[12px] opacity-65', className)}>{canManage ? uk.shell.adminViewOnly : uk.shell.viewOnly}</p>;
}
