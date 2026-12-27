import { createFileRoute, redirect } from '@tanstack/react-router';

// Every old address of «Справи» (the list, one справа, its protocol) leads to «Документи» (AC-66).
export const Route = createFileRoute('/o/$associationId/cases/$')({
  beforeLoad: ({ params }) => {
    throw redirect({ to: '/o/$associationId/documents', params: { associationId: params.associationId } });
  },
});
