import { useQueryClient } from '@tanstack/react-query';
import { useNavigate } from '@tanstack/react-router';
import { cn } from 'cn';

import { useSignOut } from '@/api/gen/endpoints/identity/identity';
import { InlineAlert } from '@/features/governance/inline-alert';
import { uk } from '@/i18n/uk';

export function SignOutButton({ className }: { className?: string }) {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const signOut = useSignOut();

  function leave() {
    signOut.mutate(undefined, {
      onSettled: async (_data, error) => {
        // 401: the session has already ended, so the person is out as well. Anything else keeps them in.
        if (error && (error as { status?: number }).status !== 401) return;
        await navigate({ to: '/sign-in', replace: true });
        // After the page is gone, so nothing on it reads again without a session.
        queryClient.clear();
      },
    });
  }

  return (
    <>
      <button type="button" onClick={leave} disabled={signOut.isPending} className={cn('rounded-md px-3 py-2 text-left', className)}>
        {uk.shell.signOut}
      </button>
      {signOut.isError && (signOut.error as { status?: number }).status !== 401 && (
        <InlineAlert title={uk.association.requestFailed} className="text-foreground" />
      )}
    </>
  );
}
