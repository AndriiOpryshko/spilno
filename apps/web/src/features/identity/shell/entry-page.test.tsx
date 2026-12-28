import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRouter, RouterProvider } from '@tanstack/react-router';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';

import { routeTree } from '@/routeTree.gen';
import { Route as ApplicationsRoute } from '@/routes/applications.index';

const association = '00000000-0000-7000-8000-000000000001';
const json = (body: unknown) => new Response(JSON.stringify(body), { status: 200, headers: { 'Content-Type': 'application/json' } });

afterEach(() => vi.unstubAllGlobals());

let accepted: boolean;

// The address changes before the page has loaded: a test that ends then lets the router render after jsdom is gone.
async function landsOn(router: ReturnType<typeof openEntry>, pathname: string) {
  await waitFor(() => {
    expect(router.state.status).toBe('idle');
    expect(router.state.resolvedLocation?.pathname).toBe(pathname);
  });
}

function openEntry() {
  accepted = false;
  vi.stubGlobal(
    'fetch',
    vi.fn((input: string) => {
      if (input.startsWith('/api/identity/session')) {
        return Promise.resolve(json({ account_id: '00000000-0000-7000-8000-00000000a001', email: 'user-1@example.test', is_operator: false }));
      }
      if (input.startsWith('/api/identity/memberships') && accepted) {
        const item = { association_id: association, association_name: 'ОСББ «Липки»', association_state: 'connected', board_member_id: '00000000-0000-7000-8000-00000000b001', position: 'head' };
        return Promise.resolve(json({ items: [item], next_cursor: null }));
      }
      return Promise.resolve(json({ items: [], next_cursor: null }));
    }),
  );
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const router = createRouter({ routeTree, context: { queryClient }, history: createMemoryHistory({ initialEntries: ['/'] }) });
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
  return router;
}

// The cached list of a person whose заявка was approved meanwhile is empty: «Головна» waits for the fresh one.
it('leads a newly accepted person into their association, not back to the заявки', async () => {
  const router = openEntry();
  await landsOn(router, '/applications');

  accepted = true;
  fireEvent.click(await screen.findByRole('link', { name: 'Головна' }));
  await landsOn(router, `/o/${association}/protocols`);
});

// The entry page stays mounted while the next one loads; the frame with «Головна» is not up yet, the address bar is.
it('decides again when the person returns to `/` before the заявки page has loaded', async () => {
  const { options } = ApplicationsRoute;
  options.loader = () => new Promise(() => {});
  try {
    const router = openEntry();
    await waitFor(() => expect(router.state.location.pathname).toBe('/applications'));

    accepted = true;
    void router.navigate({ to: '/' });
    await landsOn(router, `/o/${association}/protocols`);
  } finally {
    delete options.loader;
  }
});
