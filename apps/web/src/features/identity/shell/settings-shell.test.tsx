import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRouter, RouterProvider } from '@tanstack/react-router';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { routeTree } from '@/routeTree.gen';

// The settings area through the real route tree: the tabs per person, the active tab per address and the
// association the person came from, which lives in the address as `from` (AC-04d).

const lypky = '00000000-0000-7000-8000-000000000001';
const sonyachnyi = '00000000-0000-7000-8000-000000000002';
const foreign = '00000000-0000-7000-8000-000000000009';
const appId = '00000000-0000-7000-8000-0000000000a1';
const names: Record<string, string> = { [lypky]: 'ОСББ «Липки»', [sonyachnyi]: 'ОСББ «Сонячний»' };
const application = {
  id: appId, kind: 'connection', edrpou: '12345678', association_id: null, association_name: 'ОСББ «Тест»', state: 'pending',
  filed_at: '2026-11-10', rejection_reason: null, created_at: '2026-11-10T10:00:00Z',
};

let rosters: string[];
let isOperator: boolean;
let session: Promise<void>;
let memberships: number;
let list: unknown[];
let filing: () => Response | Promise<Response>;

const json = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': status >= 400 ? 'application/problem+json' : 'application/json' } });

async function fakeApi(input: RequestInfo | URL, init?: RequestInit) {
  const path = new URL(String(input), 'http://localhost').pathname.replace(/^\/api/, '');
  if (path === '/identity/applications' && init?.method === 'POST') return filing();
  if (path === '/identity/session') {
    await session;
    return json(200, { account_id: '00000000-0000-7000-8000-00000000a001', email: 'user-1@example.test', is_operator: isOperator });
  }
  if (path === '/identity/memberships') {
    if (memberships >= 400) return json(memberships, { status: memberships });
    const items = rosters.map((id) => ({ association_id: id, association_name: names[id], association_state: 'connected', board_member_id: '00000000-0000-7000-8000-00000000b001', position: 'member' }));
    return json(200, { items, next_cursor: null });
  }
  if (path === '/identity/applications') return json(200, { items: list, next_cursor: null });
  if (path === `/identity/applications/${appId}`) return json(200, { application, filings: [], decisions: [] });
  if (path === '/identity/operator/applications') return json(200, { items: [], next_cursor: null });
  if (path === '/identity/operator/associations') return json(200, { items: [], next_cursor: null });
  if (path.startsWith('/governance/')) return json(200, { items: [], next_cursor: null });
  return json(404, {});
}

function open(initial: string) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  const router = createRouter({ routeTree, context: { queryClient }, history: createMemoryHistory({ initialEntries: [initial] }) });
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
  return router;
}

const tabs = async () => within(await screen.findByRole('navigation', { name: 'Розділи налаштувань' }));
const tabNames = async () => (await tabs()).getAllByRole('link').map((l) => l.textContent);
const current = async () => (await tabs()).getAllByRole('link').filter((l) => l.getAttribute('aria-current') === 'page').map((l) => l.textContent);
const protocolTab = 'Налаштування протоколу';

beforeEach(() => {
  rosters = [lypky];
  isOperator = false;
  session = Promise.resolve();
  memberships = 200;
  list = [application];
  filing = () => json(201, application);
  vi.stubGlobal('fetch', vi.fn(fakeApi));
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe('the tabs per person', () => {
  it.each([
    ['a member of one association', [lypky], false, [protocolTab, 'Мої заявки', 'Заявка на підключення']],
    ['a member of several with no `from`', [lypky, sonyachnyi], false, ['Мої заявки', 'Заявка на підключення']],
    ['a person on no roster', [], false, ['Мої заявки', 'Заявка на підключення']],
    ['the оператор on no roster', [], true, ['Мої заявки', 'Заявка на підключення', 'Оператор']],
    ['the оператор', [lypky], true, [protocolTab, 'Мої заявки', 'Заявка на підключення', 'Оператор']],
  ])('%s', async (_who, roster, operator, expected) => {
    rosters = roster;
    isOperator = operator;
    open('/applications');
    await waitFor(async () => expect(await tabNames()).toEqual(expected));
  });

  it('keeps the page and only shows fewer links when the memberships fail', async () => {
    memberships = 500;
    open(`/applications?from=${lypky}`);
    expect(await screen.findByRole('link', { name: 'ОСББ «Тест»' })).toBeInTheDocument();
    expect(await tabNames()).toEqual(['Мої заявки', 'Заявка на підключення']);
    expect(screen.getByRole('link', { name: 'Головна' })).toHaveAttribute('href', '/');
    expect(screen.queryByRole('alert')).toBeNull();
  });
});

describe('the active tab', () => {
  it.each([
    [`/o/${lypky}/settings`, protocolTab],
    ['/applications', 'Мої заявки'],
    [`/applications/${appId}`, 'Мої заявки'],
    ['/applications/new?kind=transfer', 'Мої заявки'],
    ['/applications/new?kind=connection', 'Заявка на підключення'],
    [`/applications/new?kind=connection&from=${lypky}`, 'Заявка на підключення'],
    ['/operator/applications', 'Оператор'],
    [`/operator/applications/${appId}`, 'Оператор'],
    ['/operator/associations', 'Оператор'],
  ])('on %s is «%s» alone', async (url, name) => {
    isOperator = true;
    open(url);
    await waitFor(async () => expect(await current()).toEqual([name]));
  });
});

describe('the way back and `from`', () => {
  const back = (name: string) => screen.findByRole('link', { name });

  it('leads back to the protocols of the association in `from` and names it', async () => {
    rosters = [lypky, sonyachnyi];
    open(`/applications?from=${sonyachnyi}`);
    expect(await back('До протоколів')).toHaveAttribute('href', `/o/${sonyachnyi}/protocols`);
    expect(screen.getByText('ОСББ «Сонячний»')).toBeInTheDocument();
    expect((await tabs()).getByRole('link', { name: protocolTab })).toHaveAttribute('href', `/o/${sonyachnyi}/settings`);
  });

  it('does the same on the settings of an association', async () => {
    rosters = [lypky, sonyachnyi];
    open(`/o/${lypky}/settings`);
    expect(await back('До протоколів')).toHaveAttribute('href', `/o/${lypky}/protocols`);
    expect(screen.getByRole('heading', { level: 1, name: protocolTab })).toBeInTheDocument();
    expect((await tabs()).getByRole('link', { name: 'Мої заявки' })).toHaveAttribute('href', `/applications?from=${lypky}`);
  });

  it.each([
    ['absent', ''],
    ['foreign', `?from=${foreign}`],
    ['garbage', '?from=%7B%22a%22%3A1%7D'],
  ])('leads home when `from` is %s', async (_what, query) => {
    rosters = [lypky, sonyachnyi];
    open(`/applications${query}`);
    await screen.findByRole('link', { name: 'ОСББ «Тест»' });
    expect(await back('Головна')).toHaveAttribute('href', '/');
    expect(screen.queryByRole('link', { name: 'До протоколів' })).toBeNull();
    expect((await tabs()).queryByRole('link', { name: protocolTab })).toBeNull();
    expect(screen.queryByText(/Липки|Сонячний/)).toBeNull();
  });

  it('keeps `from` across the tabs, into a record and back', async () => {
    rosters = [lypky, sonyachnyi];
    isOperator = true;
    const router = open(`/applications?from=${lypky}`);
    const from = () => (router.state.location.search as { from?: string }).from;
    const click = async (name: string) => fireEvent.click(await screen.findByRole('link', { name }));
    const at = async (path: string) => {
      await waitFor(() => expect(router.state.resolvedLocation?.pathname.replace(/\/$/, '')).toBe(path));
      expect(from()).toBe(lypky);
    };

    await click('ОСББ «Тест»');
    await at(`/applications/${appId}`);
    await click('Назад');
    await at('/applications');
    await click('Подати заявку на підключення');
    await at('/applications/new');
    await click('Мої заявки');
    await at('/applications');
    await click('Оператор');
    await at('/operator/applications');
    await click('ОСББ');
    await at('/operator/associations');
    await click('Заявка на підключення');
    await at('/applications/new');
    await click(protocolTab);
    await waitFor(() => expect(router.state.location.pathname).toBe(`/o/${lypky}/settings`));
    expect(await back('До протоколів')).toBeInTheDocument();
  });

  it('keeps `from` through the /operator redirect', async () => {
    isOperator = true;
    const router = open(`/operator?from=${lypky}`);
    await waitFor(() => expect(router.state.location.pathname).toBe('/operator/applications'));
    expect(router.state.location.search).toEqual({ from: lypky });
    expect(await back('До протоколів')).toBeInTheDocument();
  });
});

describe('the frame around the content', () => {
  it('does not remount it when the session arrives: what was typed stays', async () => {
    let arrive: () => void = () => undefined;
    session = new Promise((resolve) => (arrive = resolve));
    open('/applications/new?kind=connection');
    const field = await screen.findByLabelText('Назва ОСББ');
    fireEvent.change(field, { target: { value: 'ОСББ «Набране»' } });
    expect(screen.queryByRole('banner')).toBeNull();
    arrive();
    expect(await screen.findByRole('banner')).toBeInTheDocument();
    expect(screen.getByLabelText('Назва ОСББ')).toBe(field);
    expect(field).toHaveValue('ОСББ «Набране»');
  });
});

describe('a change of `kind` on /applications/new', () => {
  const name = () => screen.getByLabelText('Назва ОСББ');
  const file = () => screen.getByLabelText<HTMLInputElement>(/Витяг/);
  const fillAndSubmit = async (button: string) => {
    fireEvent.change(await screen.findByLabelText('Назва ОСББ'), { target: { value: 'ОСББ «Набране»' } });
    fireEvent.change(file(), { target: { files: [new File(['%PDF-1.7'], 'extract.pdf', { type: 'application/pdf' })] } });
    fireEvent.click(screen.getByRole('button', { name: button }));
  };
  const toConnection = async () => {
    fireEvent.click((await tabs()).getByRole('link', { name: 'Заявка на підключення' }));
    await screen.findByRole('button', { name: 'Подати заявку' });
  };

  it('drops the outcome and the file of the other kind and keeps the typed text', async () => {
    open('/applications/new?kind=transfer');
    await fillAndSubmit('Подати запит');
    await screen.findByRole('status');
    const chosen = file();
    await toConnection();
    expect(screen.queryByRole('status')).toBeNull();
    expect(file()).not.toBe(chosen);
    expect(name()).toHaveValue('ОСББ «Набране»');
  });

  it('drops a refusal when its link is followed', async () => {
    filing = () => json(409, { type: 'about:blank', title: 'x', status: 409, code: 'identity.association_already_connected' });
    open('/applications/new?kind=connection');
    await fillAndSubmit('Подати заявку');
    fireEvent.click(await screen.findByRole('link', { name: 'Подати запит на передачу' }));
    await screen.findByRole('button', { name: 'Подати запит' });
    expect(screen.queryByRole('alert')).toBeNull();
    expect(name()).toHaveValue('ОСББ «Набране»');
  });

  it('does not show the late answer of the other kind', async () => {
    let answer: () => void = () => undefined;
    filing = () => new Promise((resolve) => (answer = () => resolve(json(201, application))));
    open('/applications/new?kind=transfer');
    await fillAndSubmit('Подати запит');
    await waitFor(() => expect(screen.getByRole('button', { name: 'Подати запит' })).toBeDisabled());
    await toConnection();
    expect(screen.getByRole('button', { name: 'Подати заявку' })).toBeEnabled();
    answer();
    await new Promise((resolve) => setTimeout(resolve, 50));
    expect(screen.queryByRole('status')).toBeNull();
  });
});

describe('a person approved while the list of their memberships is cached empty', () => {
  const approved = { ...application, state: 'approved', association_id: lypky };
  const follow = async () => {
    rosters = [];
    list = [approved];
    const router = open('/applications');
    await screen.findByRole('link', { name: 'Перейти до ОСББ ОСББ «Тест»' });
    await screen.findByRole('link', { name: 'Заявка на підключення' });
    await new Promise((resolve) => setTimeout(resolve, 50));
    return router;
  };
  const click = () => fireEvent.click(screen.getByRole('link', { name: 'Перейти до ОСББ ОСББ «Тест»' }));

  it('lands in the association', async () => {
    const router = await follow();
    rosters = [lypky];
    click();
    expect(await screen.findByRole('complementary')).toBeInTheDocument();
    expect(router.state.location.pathname).toMatch(new RegExp(`^/o/${lypky}`));
  });

  it.each([
    ['answers with no membership', 200],
    ['fails', 500],
  ])('is still refused when the refresh %s', async (_what, status) => {
    const router = await follow();
    memberships = status;
    click();
    await waitFor(() => expect(router.state.location.pathname).toBe('/no-access'));
  });
});
