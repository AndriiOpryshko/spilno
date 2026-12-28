import { createFileRoute, redirect } from '@tanstack/react-router';

// The old address of the реєстр leads to its tab of «Протоколи».
export const Route = createFileRoute('/o/$associationId/registry/')({
  beforeLoad: ({ params }) => {
    throw redirect({ to: '/o/$associationId/protocols', params: { associationId: params.associationId }, search: { tab: 'signed' } });
  },
});
