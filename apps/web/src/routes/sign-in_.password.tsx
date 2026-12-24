import { createFileRoute, useNavigate } from '@tanstack/react-router';

import { PasswordSignInPage } from '@/features/identity/shell/password-sign-in-page';

export const Route = createFileRoute('/sign-in_/password')({
  component: PasswordSignInRoute,
});

function PasswordSignInRoute() {
  const navigate = useNavigate();
  return <PasswordSignInPage onSignedIn={() => void navigate({ to: '/', replace: true })} />;
}
