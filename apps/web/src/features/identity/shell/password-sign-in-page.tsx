import { useQueryClient } from '@tanstack/react-query';

import { useSignInWithPassword } from '@/api/gen/endpoints/identity/identity';
import { BrandMark } from '@/components/app-shell';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { InlineAlert } from '@/features/governance/inline-alert';
import { uk } from '@/i18n/uk';

function refusal(error: unknown) {
  const status = (error as { status?: number } | null)?.status;
  if (status === 401) return uk.association.signInRefused;
  if (status === 501) return uk.association.signInOff;
  return uk.association.requestFailed;
}

// The temporary sign-in of the оператор (repo ADR 0005).
export function PasswordSignInPage({ onSignedIn }: { onSignedIn: () => void }) {
  const queryClient = useQueryClient();
  const signIn = useSignInWithPassword({
    mutation: {
      onSuccess: () => {
        // Answers read before the sign-in belong to nobody.
        queryClient.clear();
        onSignedIn();
      },
    },
  });

  function submit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    signIn.mutate({ data: { login: form.get('login') as string, password: form.get('password') as string } });
  }

  return (
    <div className="mx-auto flex max-w-sm flex-col items-center gap-4 px-4 py-24">
      <BrandMark />
      <h1 className="text-2xl font-semibold">{uk.association.signInTitle}</h1>
      <form onSubmit={submit} className="flex w-full flex-col gap-4">
        <div className="space-y-2">
          <Label htmlFor="sign-in-login">{uk.association.signInLogin}</Label>
          <Input id="sign-in-login" name="login" autoComplete="username" autoCapitalize="none" required maxLength={320} />
        </div>
        <div className="space-y-2">
          <Label htmlFor="sign-in-password">{uk.association.signInPassword}</Label>
          <Input id="sign-in-password" name="password" type="password" autoComplete="current-password" required maxLength={200} />
        </div>
        {signIn.isError && <InlineAlert title={refusal(signIn.error)} />}
        <Button type="submit" disabled={signIn.isPending}>
          {signIn.isPending ? uk.association.signInPending : uk.association.signIn}
        </Button>
      </form>
    </div>
  );
}
