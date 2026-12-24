import { cn } from 'cn';

import { useSignOut } from '@/api/gen/endpoints/identity/identity';
import { InlineAlert } from '@/features/governance/inline-alert';
import { uk } from '@/i18n/uk';

export function SignOutButton({ className }: { className?: string }) {
  const signOut = useSignOut({
    mutation: {
      // An option of the hook, not of mutate(): it also runs when the button is gone before the answer.
      onSettled: (_data, error) => {
        // 401: the session has already ended, so the person is out as well. Anything else keeps them in.
        if (error && (error as { status?: number }).status !== 401) return;
        // A full load drops the page and the query cache together, so no data of the ended session stays.
        window.location.replace('/sign-in');
      },
    },
  });

  return (
    <>
      <button type="button" onClick={() => signOut.mutate()} disabled={signOut.isPending || signOut.isSuccess} className={cn('rounded-md px-3 py-2 text-left', className)}>
        {uk.shell.signOut}
      </button>
      {signOut.isError && (signOut.error as { status?: number }).status !== 401 && (
        <InlineAlert title={uk.association.requestFailed} className="text-foreground" />
      )}
    </>
  );
}
