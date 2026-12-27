import { Link } from '@tanstack/react-router';

import { InlineAlert } from '@/features/governance/inline-alert';
import { useRights } from '@/features/identity/shell/use-rights';
import { uk } from '@/i18n/uk';

export function SuspendedNotice({ reason }: { reason: string }) {
  return <InlineAlert title={uk.association.disabled(reason)} />;
}

type ProblemError = { status?: number; info?: { code?: string; detail?: string } };

export function AssociationProblemNotice({ error, associationId }: { error: ProblemError; associationId: string }) {
  const code = error.info?.code;
  if (error.status === 403 && code === 'identity.association_disabled') return <SuspendedNotice reason={error.info?.detail ?? ''} />;
  if (error.status === 409 && code === 'governance.drive_not_connected') return <NotConnected associationId={associationId} />;
  return null;
}

function NotConnected({ associationId }: { associationId: string }) {
  const { canManage, selfHosted } = useRights(associationId);
  return (
    <InlineAlert
      title={uk.storage.notConnected}
      action={
        canManage && (
          <Link className="underline" to="/o/$associationId/association" params={{ associationId }}>
            {uk.storage.connect}
          </Link>
        )
      }
    >
      {selfHosted ? uk.storage.boardOrAdminCanConnect : uk.storage.anyMemberCanConnect}
    </InlineAlert>
  );
}
