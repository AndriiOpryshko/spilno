// What the stories of the settings records share: a router, a query client and a stubbed API.
import type { Decorator } from '@storybook/react-vite';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRootRoute, createRouter, RouterProvider } from '@tanstack/react-router';

import { getGetSessionQueryKey, getListMembershipsQueryKey } from '@/api/gen/endpoints/identity/identity';

import { membershipsOf } from './memberships';

export const recordDecorator: Decorator = (Story) => {
  const router = createRouter({ routeTree: createRootRoute({ component: () => <Story /> }), history: createMemoryHistory({ initialEntries: ['/'] }) });
  return (
    <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  );
};

const json = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': status >= 400 ? 'application/problem+json' : 'application/json' } });

// Replaces the global fetch for one story; the returned cleanup restores it.
export const stubRecord = (associationId: string, position: 'member' | 'auditor', record: unknown, refused: string[] = []) => () => {
  const original = globalThis.fetch;
  globalThis.fetch = (input, init) => {
    const url = String(input);
    const own = membershipsOf(associationId);
    if (url.endsWith(getGetSessionQueryKey()[0])) return Promise.resolve(json(200, { account_id: 'a1', email: 'user-1@example.test', is_operator: false, hosted: false }));
    if (url.endsWith(getListMembershipsQueryKey()[0])) return Promise.resolve(json(200, { ...own, items: own.items.map((m) => ({ ...m, position })) }));
    if (url.includes('/documents/')) return Promise.resolve(json(200, { card: { kind: null, number: null }, file: { original_name: 'contract.pdf' } }));
    if (init?.method === 'PUT') return Promise.resolve(json(422, { status: 422, errors: refused.map((pointer) => ({ pointer, detail: 'x' })) }));
    return Promise.resolve(json(200, record));
  };
  return () => {
    globalThis.fetch = original;
  };
};
