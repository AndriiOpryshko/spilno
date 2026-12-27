import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRouter, RouterProvider } from '@tanstack/react-router';
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { routeTree } from '@/routeTree.gen';

import { SignOutButton } from './sign-out-button';
import { hasSiteHeader } from './site-header';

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
    open('/no-access');
    const nav = await screen.findByRole('navigation', { name: 'Навігація сайту' });
    expect(within(nav).getByRole('link', { name: 'Головна' })).toHaveAttribute('href', '/');
    expect(within(nav).getByRole('link', { name: 'Мої заявки' })).toHaveAttribute('href', '/applications');
    expect(within(nav).queryByRole('link', { name: 'Оператор' })).toBeNull();
  });

  it('gives the оператор the way to the section', async () => {
    open('/no-access', { operator: true });
    const nav = await screen.findByRole('navigation', { name: 'Навігація сайту' });
    expect(within(nav).getByRole('link', { name: 'Оператор' })).toHaveAttribute('href', '/operator');
  });

  it('stays on an unknown address, so a signed-in person has a way out', async () => {
    open('/nope');
    const nav = await screen.findByRole('navigation', { name: 'Навігація сайту' });
    expect(within(nav).getByRole('link', { name: 'Головна' })).toHaveAttribute('href', '/');
  });

  it('is absent on the sign-in page', async () => {
    open('/sign-in');
    await screen.findByRole('link', { name: 'Увійти' });
    expect(screen.queryByRole('banner')).toBeNull();
  });

  it('shows a signed-out person the form with no header and no tabs', async () => {
    open('/applications/new', { signedIn: false });
    expect(await screen.findByRole('heading', { name: 'Заявка на підключення' })).toBeInTheDocument();
    await new Promise((resolve) => setTimeout(resolve, 50));
    expect(screen.queryByRole('banner')).toBeNull();
    expect(screen.queryByRole('navigation')).toBeNull();
  });

  it.each([204, 401])('signs out on a %i and loads the sign-in page anew, so no page or cache is left', async (signOut) => {
    const replace = vi.fn();
    vi.stubGlobal('location', { href: 'http://localhost/', origin: 'http://localhost', replace });
    const { calls } = open('/applications', { signOut });
    fireEvent.click(await screen.findByRole('button', { name: 'Вийти' }));
    await waitFor(() => expect(replace).toHaveBeenCalledWith('/sign-in'));
    expect(calls).toContain('POST /api/identity/sign-out');
  });

  it('still leaves when the button is gone before the answer', async () => {
    const replace = vi.fn();
    vi.stubGlobal('location', { href: 'http://localhost/', origin: 'http://localhost', replace });
    let answer: (response: Response) => void = () => undefined;
    const pending = new Promise<Response>((resolve) => (answer = resolve));
    vi.stubGlobal('fetch', vi.fn(() => pending));
    const { unmount } = render(
      <QueryClientProvider client={new QueryClient()}>
        <SignOutButton />
      </QueryClientProvider>,
    );
    fireEvent.click(screen.getByRole('button', { name: 'Вийти' }));
    await waitFor(() => expect(fetch).toHaveBeenCalled());
    unmount();
    answer(new Response(null, { status: 204 }));
    await waitFor(() => expect(replace).toHaveBeenCalledWith('/sign-in'));
  });

  it('stays and says so when the sign-out failed', async () => {
    const { router } = open('/applications', { signOut: 500 });
    fireEvent.click(await screen.findByRole('button', { name: 'Вийти' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('Не вдалося виконати запит');
    expect(router.state.location.pathname).toBe('/applications');
  });

  it('shows only where neither the sidebar nor the settings frame is', () => {
    expect(hasSiteHeader('/')).toBe(true);
    expect(hasSiteHeader('/no-access')).toBe(true);
    expect(hasSiteHeader('/nope')).toBe(true);
    expect(hasSiteHeader('/applications')).toBe(false);
    expect(hasSiteHeader('/operator')).toBe(false);
    expect(hasSiteHeader('/o/1/cases')).toBe(false);
  });
});
