import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRootRoute, createRoute, createRouter, Outlet, RouterProvider } from '@tanstack/react-router';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import type { ReactElement } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { uk } from '@/i18n/uk';
import { membershipsOf } from '@/test/memberships';
import { StorageCallback, StorageCallbackLost, StorageLine } from './storage-line';

const associationId = '00000000-0000-7000-8000-000000000002';
const address = 'osbb-storage@example.test';

const json = (status: number, body: unknown, type = 'application/json') =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': type } });

const connected = { connected: true, has_files: false, move: null, left_files: [], moved_from_account_email: null, google_account_email: address, connected_by_member_id: '00000000-0000-7000-8000-0000000000b1', connected_at: '2026-11-10T10:00:00Z' };
const notConnected = { connected: false, has_files: false, move: null, left_files: [], moved_from_account_email: null, google_account_email: null, connected_by_member_id: null, connected_at: null };

// The core API may still answer 501: every test runs against a stubbed fetch.
// Who is looking is answered here unless the test serves the memberships itself.
function stubApi(handler: (url: string, init?: RequestInit) => Response, ownMemberships = false, hosted = true, position = 'member') {
  const fetchMock = vi.fn(async (url: string, init?: RequestInit) => {
    if (url.endsWith('/identity/session')) return json(200, { account_id: 'a1', email: 'user-1@example.test', is_operator: false, hosted });
    if (ownMemberships || !url.endsWith('/identity/memberships')) return handler(String(url), init);
    const own = membershipsOf(associationId);
    return json(200, { ...own, items: own.items.map((m) => ({ ...m, position })) });
  });
  vi.stubGlobal('fetch', fetchMock);
  return fetchMock;
}

function renderRoutes(initial: string, callback: () => ReactElement) {
  const root = createRootRoute({
    component: () => (
      <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } })}>
        <Outlet />
      </QueryClientProvider>
    ),
  });
  const card = createRoute({ getParentRoute: () => root, path: '/o/$associationId/association', component: () => <StorageLine associationId={associationId} /> });
  const settings = createRoute({ getParentRoute: () => root, path: '/o/$associationId/settings', component: () => <StorageLine associationId={associationId} fromSettings /> });
  const cb = createRoute({ getParentRoute: () => root, path: '/storage/callback', component: callback });
  const router = createRouter({ routeTree: root.addChildren([card, settings, cb]), history: createMemoryHistory({ initialEntries: [initial] }) });
  render(<RouterProvider router={router} />);
  return router;
}

afterEach(() => {
  vi.unstubAllGlobals();
  sessionStorage.clear();
});

describe('StorageLine (AC-27, AC-09)', () => {
  it('shows the account address when the storage is connected', async () => {
    stubApi(() => json(200, connected));
    renderRoutes(`/o/${associationId}/association`, () => <></>);
    expect(await screen.findByText(`Сховище документів: ${address}`)).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'Підключити сховище' })).not.toBeInTheDocument();
  });

  it('says the storage is not connected and offers to connect it through the start endpoint (AC-09)', async () => {
    stubApi(() => json(200, notConnected));
    renderRoutes(`/o/${associationId}/association`, () => <></>);
    expect(await screen.findByText('сховище не підключене')).toBeInTheDocument();
    const connect = screen.getByRole('link', { name: 'Підключити сховище' });
    expect(connect.getAttribute('href')).toBe(`/api/identity/associations/${associationId}/storage-connection/authorization`);
  });
});

describe('a storage status that is refused', () => {
  const problem = (status: number, code?: string) => json(status, { type: 'about:blank', title: 'x', status, code, detail: 'server text' }, 'application/problem+json');

  // The skeleton is on screen while the request is sent, so its removal means the answer was rendered.
  const answered = async (status: number, code?: string) => {
    const fetchMock = stubApi(() => problem(status, code));
    renderRoutes(`/o/${associationId}/association`, () => <></>);
    await waitFor(() => expect(fetchMock.mock.calls.some(([url]) => url.endsWith('/storage-connection'))).toBe(true));
    await waitFor(() => expect(document.querySelector('[data-slot="skeleton"]')).toBeNull());
  };

  it('shows nothing for a disabled association: the layout owns the notice', async () => {
    await answered(403, 'identity.association_disabled');
    expect(document.body.textContent).toBe('');
  });

  it('says in one line, with no retry, that Google is not configured', async () => {
    await answered(501);
    expect(screen.getByText(uk.storage.unavailable)).toBeInTheDocument();
    expect(screen.queryByRole('button')).toBeNull();
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it('can read again after any other failure', async () => {
    await answered(500);
    expect(screen.getByRole('button', { name: uk.association.retry })).toBeInTheDocument();
  });
});

describe('reconnecting, where one association is served', () => {
  const card = `/o/${associationId}/association`;
  const reconnect = () => screen.queryByRole('link', { name: /Підключити/ });

  it.each([false, true])('with files: %s offers to reconnect or change the account (AC-33, AC-60)', async (has_files) => {
    const label = uk.storage.reconnectOrChange;
    stubApi(() => json(200, { ...connected, has_files }), false, false);
    renderRoutes(card, () => <></>);
    const link = await screen.findByRole('link', { name: label });
    expect(link.getAttribute('href')).toBe(`/api/identity/associations/${associationId}/storage-connection/authorization`);
    sessionStorage.clear();
    fireEvent.click(link);
    expect(sessionStorage.getItem('storage-flow-association-id')).toBe(associationId);
    expect(screen.getByText(uk.storage.reconnectHint)).toBeInTheDocument();
  });

  it.each([
    ['a ревізор', false, 'auditor', uk.storage.reconnectHint],
    ['a board member of a hosted installation', true, 'member', uk.storage.hint],
  ])('offers %s none', async (_, hosted, position, hint) => {
    stubApi(() => json(200, connected), false, hosted, position);
    renderRoutes(card, () => <></>);
    expect(await screen.findByText(hint)).toBeInTheDocument();
    expect(reconnect()).toBeNull();
  });
});

describe('StorageCallback (AC-27, AC-28b)', () => {
  it('posts the code and state, returns to the card and shows the account address', async () => {
    let done = false;
    const fetchMock = stubApi((_url, init) => {
      if (init?.method === 'POST') {
        done = true;
        return json(201, connected);
      }
      return json(200, done ? connected : notConnected);
    });
    const router = renderRoutes('/storage/callback', () => <StorageCallback associationId={associationId} code="auth-code" state="auth-state" />);
    expect(await screen.findByText(`Сховище документів: ${address}`)).toBeInTheDocument();
    expect(router.state.location.pathname).toBe(`/o/${associationId}/association`);
    const post = (fetchMock.mock.calls as unknown as [string, RequestInit][]).find(([, init]) => init?.method === 'POST');
    expect(post?.[0]).toBe(`/api/identity/associations/${associationId}/storage-connection`);
    expect(JSON.parse(post![1].body as string)).toEqual({ code: 'auth-code', state: 'auth-state' });
  });

  it('shows the personal-account refusal and leaves the storage not connected', async () => {
    stubApi((_url, init) =>
      init?.method === 'POST'
        ? json(409, { type: 'about:blank', title: 'x', status: 409, code: 'identity.storage_account_personal', detail: 'personal' }, 'application/problem+json')
        : json(200, notConnected),
    );
    renderRoutes('/storage/callback', () => <StorageCallback associationId={associationId} code="auth-code" state="auth-state" />);
    expect(await screen.findByText('Це особистий акаунт члена правління або ревізора — підключіть акаунт ОСББ')).toBeInTheDocument();
    expect(await screen.findByText('сховище не підключене')).toBeInTheDocument();
    expect(screen.queryByText(/Сховище документів:/)).not.toBeInTheDocument();
  });

  it('says that only the old or the new account can be connected during a move (AC-68)', async () => {
    stubApi((_url, init) =>
      init?.method === 'POST'
        ? json(409, { type: 'about:blank', title: 'Conflict', status: 409, code: 'identity.storage_move_running', detail: 'x' }, 'application/problem+json')
        : json(200, connected),
    );
    renderRoutes('/storage/callback', () => <StorageCallback associationId={associationId} code="auth-code" state="auth-state" />);
    expect(await screen.findByRole('alert')).toHaveTextContent(uk.storage.move.running);
    expect(screen.getByRole('link', { name: uk.storage.callbackToCard })).toHaveAttribute('href', `/o/${associationId}/association`);
  });

  it.each([
    ['one association: the storage tab of the settings', false, `/o/${associationId}/settings`, { tab: 'storage' }],
    ['a hosted installation, which has no such tab: the card', true, `/o/${associationId}/association`, {}],
  ])('leads a proposal started on the card to %s (AC-60)', async (_, hosted, pathname, search) => {
    const proposed = { ...connected, has_files: true, move: { state: 'proposed', problem: null, google_account_email: 'new@example.test', files_total: 1, bytes_total: 1, files_copied: 0, bytes_copied: 0, unreadable_files: [] } };
    stubApi((_url, init) => json(init?.method === 'POST' ? 201 : 200, proposed), false, hosted);
    const router = renderRoutes('/storage/callback', () => <StorageCallback associationId={associationId} code="c" state="s" />);
    await waitFor(() => expect(router.state.location.pathname).toBe(pathname));
    expect(router.state.location.search).toEqual(search);
  });
});

describe('StorageCallbackLost without an association id (T119, R06)', () => {
  it('offers the card of the twenty-first association: every page of memberships is read', async () => {
    const ids = Array.from({ length: 21 }, (_, i) => `00000000-0000-7000-8000-0000000d${String(i).padStart(4, '0')}`);
    const membership = (id: string) => ({ association_id: id, association_name: `ОСББ ${id.slice(-4)}`, association_state: 'connected', board_member_id: '00000000-0000-7000-8000-00000000b001', position: 'member' });
    stubApi((url) => {
      if (!url.includes('/identity/memberships')) return json(404, {});
      const second = new URL(url, 'http://localhost').searchParams.get('cursor') === 'm-2';
      return json(200, { items: (second ? ids.slice(20) : ids.slice(0, 20)).map(membership), next_cursor: second ? null : 'm-2' });
    }, true);
    renderRoutes('/storage/callback', () => <StorageCallbackLost associationId={null} />);
    const link = await screen.findByRole('link', { name: 'ОСББ 0020' });
    expect(link.getAttribute('href')).toBe(`/o/${ids[20]}/association`);
  });
});

describe('the way back from the consent', () => {
  const card = `/o/${associationId}/association`;
  const settings = `/o/${associationId}/settings`;
  const places = [
    [card, card, {}, uk.storage.callbackToCard, uk.storage.callbackNotCompleted],
    [`${settings}?tab=storage`, settings, { tab: 'storage' }, uk.storage.callbackToSettings, uk.storage.callbackNotCompletedSettings],
  ] as const;

  // Pressing the link stashes the place; the other place's stash is left behind first, as an abandoned consent would.
  const start = async (from: string) => {
    for (const path of [from === card ? settings : card, from]) {
      renderRoutes(path, () => <></>);
      fireEvent.click(await screen.findByRole('link', { name: uk.storage.connect }));
      cleanup();
    }
  };
  const flow = () => <StorageCallback associationId={associationId} code="c" state="s" />;

  it.each(places)('returns to %s after success', async (from, pathname, search) => {
    stubApi((_url, init) => (init?.method === 'POST' ? json(201, connected) : json(200, notConnected)));
    await start(from);
    const router = renderRoutes('/storage/callback', flow);
    await waitFor(() => expect(router.state.location.pathname).toBe(pathname));
    expect(router.state.location.search).toEqual(search);
  });

  it.each(places)('leads back to %s after a refusal', async (from, _pathname, _search, label, title) => {
    stubApi((_url, init) => (init?.method === 'POST' ? json(409, { status: 409, code: 'identity.storage_state_invalid' }, 'application/problem+json') : json(200, notConnected)));
    await start(from);
    renderRoutes('/storage/callback', flow);
    expect(await screen.findByText(title)).toBeInTheDocument();
    expect(screen.getByRole('link', { name: label })).toHaveAttribute('href', from);
  });

  it('leads back to the settings when the consent page lost what it needs', async () => {
    stubApi(() => json(200, notConnected));
    await start(`${settings}?tab=storage`);
    renderRoutes('/storage/callback', () => <StorageCallbackLost associationId={associationId} />);
    expect(await screen.findByRole('link', { name: uk.storage.callbackBack })).toHaveAttribute('href', `${settings}?tab=storage`);
  });
});
