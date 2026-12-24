import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRouter, RouterProvider } from '@tanstack/react-router';
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { routeTree } from '@/routeTree.gen';

import { hasSiteHeader, parentOf } from './site-header';

const json = (body: unknown, status = 200) => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });

function open(path: string, { operator = false, signOut = 204, signedIn = true } = {}) {
  const calls: string[] = [];
  vi.stubGlobal(
    'fetch',
    vi.fn((input: string, init?: RequestInit) => {
      calls.push(`${init?.method ?? 'GET'} ${input}`);
      if (input.startsWith('/api/identity/session')) {
        return Promise.resolve(
          signedIn ? json({ account_id: '00000000-0000-7000-8000-00000000a001', email: 'user-1@example.test', is_operator: operator }) : json({ status: 401 }, 401),
        );
      }
      if (input.startsWith('/api/identity/sign-out')) return Promise.resolve(signOut === 204 ? new Response(null, { status: 204 }) : json({ status: signOut }, signOut));
      return Promise.resolve(json({ items: [], next_cursor: null }));
    }),
  );
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const router = createRouter({ routeTree, context: { queryClient }, history: createMemoryHistory({ initialEntries: [path] }) });
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
  return { router, calls };
}

afterEach(() => vi.unstubAllGlobals());

describe('SiteHeader', () => {
  it('leads home and to the заявки, and hides the operator entry from others', async () => {
    open('/applications');
    const nav = await screen.findByRole('navigation', { name: 'Навігація сайту' });
    expect(within(nav).getByRole('link', { name: 'Головна' })).toHaveAttribute('href', '/');
    expect(within(nav).getByRole('link', { name: 'Мої заявки' })).toHaveAttribute('href', '/applications');
    expect(within(nav).queryByRole('link', { name: 'Оператор' })).toBeNull();
    expect(within(nav).queryByRole('link', { name: 'Назад' })).toBeNull();
  });

  it('gives the оператор the way back to the section', async () => {
    open('/applications/new', { operator: true });
    const nav = await screen.findByRole('navigation', { name: 'Навігація сайту' });
    expect(within(nav).getByRole('link', { name: 'Оператор' })).toHaveAttribute('href', '/operator');
    expect(within(nav).getByRole('link', { name: 'Назад' })).toHaveAttribute('href', '/applications');
  });

  it('is absent on the sign-in page', async () => {
    open('/sign-in');
    await screen.findByRole('link', { name: 'Увійти' });
    expect(screen.queryByRole('banner')).toBeNull();
  });

  it.each([204, 401])('signs out on a %i and leaves for the sign-in page', async (signOut) => {
    const { router, calls } = open('/applications', { signOut });
    fireEvent.click(await screen.findByRole('button', { name: 'Вийти' }));
    await waitFor(() => expect(router.state.location.pathname).toBe('/sign-in'));
    expect(calls).toContain('POST /api/identity/sign-out');
  });

  it('stays and says so when the sign-out failed', async () => {
    const { router } = open('/applications', { signOut: 500 });
    fireEvent.click(await screen.findByRole('button', { name: 'Вийти' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('Не вдалося виконати запит');
    expect(router.state.location.pathname).toBe('/applications');
  });

  it('knows the parent of a record and the pages without a header', () => {
    expect(parentOf('/applications')).toBeUndefined();
    expect(parentOf('/applications/1')).toBe('/applications');
    expect(parentOf('/operator/applications/1')).toBe('/operator/applications');
    expect(hasSiteHeader('/o/1/cases')).toBe(false);
    expect(hasSiteHeader('/operator')).toBe(true);
  });
});
