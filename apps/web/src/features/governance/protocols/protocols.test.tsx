import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRouter, RouterProvider } from '@tanstack/react-router';
import { cleanup, configure, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { uk } from '@/i18n/uk';
import { routeTree } from '@/routeTree.gen';
import { starsIn } from '@/test/required-marks';

// «Протоколи» and «Новий протокол» (T46, AC-55, AC-66) through the real route tree over a fake API.
const t = uk.protocols;
const d = uk.protocols.dialog;
configure({ asyncUtilTimeout: 5000 });
const association = '00000000-0000-7000-8000-000000000001';
const chairId = '00000000-0000-7000-8000-00000000b001';
const createdId = '00000000-0000-7000-8000-00000000a009';
const base = `/api/governance/associations/${association}`;
const listPath = `/o/${association}/protocols`;
const id = (n: number) => `00000000-0000-7000-8000-00000000090${n}`;

const summary = (n: number, state: string, names: string[], over: Record<string, unknown> = {}) => ({
  id: id(n), meeting_id: '00000000-0000-7000-8000-000000000f01', meeting_date: `2027-01-1${n}`,
  state, revision: 1, number: null, created_at: `2026-12-2${n}T10:00:00Z`, case_titles: [], agenda_subjects: names, ...over,
});

const json = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': status >= 400 ? 'application/problem+json' : 'application/json' } });
const problem = (status: number, code?: string, pointers: string[] = []) =>
  json(status, { type: 'about:blank', title: 'SERVER TITLE', status, code, detail: 'SERVER DETAIL', errors: pointers.map((pointer) => ({ pointer, detail: 'SERVER FIELD' })) });

let pages: (cursor: string | null) => Response;
let createAnswer: () => Response | Promise<Response>;
let disabled: boolean;
let position: string | null;
// The renumbering as the server computes it now, and its answer to the acceptance.
let changes: unknown[];
let outOfOrder: boolean;
let applyAnswer: () => Response | Promise<Response>;
let calls: string[];
let bodies: unknown[];

function fakeApi(input: RequestInfo | URL, init?: RequestInit) {
  const url = new URL(String(input), 'http://localhost');
  const path = url.pathname;
  const method = init?.method ?? 'GET';
  calls.push(`${method} ${path}${url.search}`);
  if (path.endsWith('/identity/session')) return Promise.resolve(json(200, { account_id: chairId, email: 'user-1@example.test', is_operator: false }));
  if (path.endsWith('/identity/memberships')) {
    return Promise.resolve(json(200, { items: [{ association_id: association, association_name: 'ОСББ «Липки»', association_state: disabled ? 'disabled' : 'connected', board_member_id: position && chairId, position }], next_cursor: null }));
  }
  if (path.includes('/identity/associations/')) return Promise.resolve(disabled ? problem(403, 'identity.association_disabled') : json(404, {}));
  if (disabled) return Promise.resolve(problem(403, 'identity.association_disabled'));
  if (path === `${base}/board-members`) return Promise.resolve(json(200, { items: [{ id: chairId, full_name: 'Тестовий Голова' }], next_cursor: null }));
  if (path === `${base}/protocols` && method === 'POST') {
    bodies.push(JSON.parse(String(init?.body)));
    return Promise.resolve(createAnswer());
  }
  if (path === `${base}/protocols/renumbering` && method === 'POST') {
    bodies.push(JSON.parse(String(init?.body)));
    return Promise.resolve(applyAnswer());
  }
  if (path === `${base}/protocols/renumbering`) return Promise.resolve(json(200, { items: changes, out_of_order: outOfOrder }));
  if (path === `${base}/protocols`) return Promise.resolve(pages(url.searchParams.get('cursor')));
  return Promise.resolve(problem(404, 'governance.not_found'));
}

const items = (list: unknown[], next: string | null = null) => () => json(200, { items: list, next_cursor: next });

function open(initial = listPath) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  const router = createRouter({ routeTree, context: { queryClient }, history: createMemoryHistory({ initialEntries: [initial] }) });
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
  return router;
}

beforeEach(() => {
  pages = items([]);
  createAnswer = () => json(201, { id: createdId });
  disabled = false;
  position = 'member';
  changes = [];
  outOfOrder = false;
  applyAnswer = () => json(200, { items: changes, out_of_order: false });
  calls = [];
  bodies = [];
  vi.stubGlobal('fetch', vi.fn(fakeApi));
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const list = () => screen.findByRole('list', { name: t.list });

describe('the list of protocols (AC-66)', () => {
  it('lists every protocol as the API orders them, with names, meeting date and state, each opening its page', async () => {
    pages = items([summary(3, 'signed', ['Ліфт', 'Покрівля'], { number: 4 }), summary(2, 'ready_for_signing', ['Під’їзд']), summary(1, 'draft', [])]);
    open();
    const links = within(await list()).getAllByRole('link');
    expect(links.map((a) => a.getAttribute('href'))).toEqual([3, 2, 1].map((n) => `${listPath}/${id(n)}`));
    expect(links[0]).toHaveTextContent('Ліфт · Покрівля');
    expect(links[0]).toHaveTextContent('13.01.2027');
    expect(links[0]).toHaveTextContent(uk.protocol.state.signed);
    expect(links[1]).toHaveTextContent(uk.protocol.state.ready_for_signing);
    expect(links[2]).toHaveTextContent(t.untitled);
    expect(calls).toContain(`GET ${base}/protocols?limit=100`);
    expect(calls.some((c) => c.includes('state='))).toBe(false);
    // Only a protocol that is not finished can be asked to be deleted.
    expect(screen.getAllByRole('button', { name: new RegExp(uk.protocolPage.remove.action) })).toHaveLength(2);
  });

  it('invites to «Новий протокол» when there is none', async () => {
    open();
    expect(await screen.findByText(t.empty)).toBeInTheDocument();
    expect(screen.getByText(t.emptyHint)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: t.new })).toBeEnabled();
  });

  it('reads the next page on «Показати ще»', async () => {
    pages = (cursor) => (cursor === 'c2' ? items([summary(1, 'draft', ['Друга'])])() : items([summary(2, 'draft', ['Перша'])], 'c2')());
    open();
    fireEvent.click(await screen.findByRole('button', { name: t.more }));
    expect(await screen.findByRole('link', { name: /Друга/ })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: /Перша/ })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: t.more })).toBeNull();
  });

  it('shows only the suspended notice for a вимкнене ОСББ', async () => {
    disabled = true;
    open();
    await waitFor(() => expect(screen.getByRole('alert')).toHaveTextContent('Доступ призупинено'));
    expect(screen.queryByText(uk.association.requestFailed)).toBeNull();
    expect(screen.queryByRole('button', { name: t.new })).toBeNull();
  });
});

describe('«Перенумерувати за датами» (AC-117, AC-118)', () => {
  const r = uk.protocolPage.renumber;
  const change = (n: number, old_number: number, new_number: number) => ({ protocol_id: id(n), protocol_revision: n + 4, meeting_date: `2027-01-1${n}`, old_number, new_number });
  const button = () => screen.findByRole('button', { name: r.action });
  const openDialog = async () => {
    await waitFor(async () => expect(await button()).toBeEnabled());
    fireEvent.click(await button());
    return screen.findByRole('dialog', { name: r.title });
  };
  const rows = (d: HTMLElement) => within(within(d).getByRole('list', { name: r.list })).getAllByRole('listitem').map((li) => li.textContent);

  beforeEach(() => {
    pages = items([summary(1, 'ready_for_signing', ['Ліфт'], { number: 5 })]);
    changes = [change(2, 5, 4), change(1, 4, 5)];
  });

  it('is off with the reason when nothing would change', async () => {
    changes = [];
    open();
    await waitFor(async () => expect(await button()).toHaveAccessibleDescription(r.nothing));
    expect(await button()).toBeDisabled();
  });

  it('stays on for a gap alone', async () => {
    changes = [change(1, 34, 31)];
    open();
    await waitFor(async () => expect(await button()).toBeEnabled());
  });

  it.each(['auditor', null])('has no button for %s', async (who) => {
    position = who;
    open();
    await list();
    await waitFor(() => expect(screen.queryByRole('button', { name: t.new })).toBeNull());
    expect(screen.queryByRole('button', { name: r.action })).toBeNull();
  });

  it('shows old and new numbers and accepts exactly that list', async () => {
    open();
    const d = await openDialog();
    expect(d).toHaveTextContent(r.warning);
    expect(rows(d)).toEqual([`${r.row(5, 4)}${t.meeting('12.01.2027')}`, `${r.row(4, 5)}${t.meeting('11.01.2027')}`]);
    applyAnswer = () => {
      const applied = changes;
      changes = [];
      return json(200, { items: applied, out_of_order: false });
    };
    fireEvent.click(within(d).getByRole('button', { name: r.confirm }));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(bodies).toEqual([{ items: [{ protocol_id: id(2), protocol_revision: 6, new_number: 4 }, { protocol_id: id(1), protocol_revision: 5, new_number: 5 }] }]);
    await waitFor(async () => expect(await button()).toHaveAccessibleDescription(r.nothing));
  });

  it('shows the new list when it changed, and accepts that one', async () => {
    open();
    const d = await openDialog();
    applyAnswer = () => {
      changes = [change(3, 7, 6)];
      return problem(409, 'governance.renumbering_changed');
    };
    fireEvent.click(within(d).getByRole('button', { name: r.confirm }));
    expect(await within(d).findByRole('alert')).toHaveTextContent(r.changed);
    expect(rows(d)).toEqual([`${r.row(7, 6)}${t.meeting('13.01.2027')}`]);
    applyAnswer = () => json(200, { items: changes, out_of_order: false });
    fireEvent.click(within(d).getByRole('button', { name: r.confirm }));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(bodies[1]).toEqual({ items: [{ protocol_id: id(3), protocol_revision: 7, new_number: 6 }] });
  });

  it('says that there is nothing left to change', async () => {
    open();
    const d = await openDialog();
    applyAnswer = () => {
      changes = [];
      return problem(409, 'governance.renumbering_changed');
    };
    fireEvent.click(within(d).getByRole('button', { name: r.confirm }));
    expect(await within(d).findByText(r.nothingLeft)).toBeInTheDocument();
    expect(within(d).queryByRole('button', { name: r.confirm })).toBeNull();
    expect(within(d).getByRole('button', { name: r.close })).toBeInTheDocument();
  });

  it.each([
    [409, 'governance.drive_not_connected', uk.storage.notConnected],
    [503, 'governance.storage_unavailable', uk.protocolPage.refusal['governance.storage_unavailable']!],
    [422, undefined, r.refusal.failed!],
  ])('words the refusal %i %s', async (status, code, text) => {
    applyAnswer = () => problem(status, code);
    open();
    const d = await openDialog();
    fireEvent.click(within(d).getByRole('button', { name: r.confirm }));
    expect(await within(d).findByRole('alert')).toHaveTextContent(text);
    expect(document.body).not.toHaveTextContent('SERVER');
  });
});

describe('«Новий протокол» (AC-55)', () => {
  const dialog = () => screen.findByRole('dialog', { name: t.new });
  const openDialog = async () => {
    fireEvent.click(await screen.findByRole('button', { name: t.new }));
    return within(await dialog());
  };
  const submit = () => fireEvent.click(screen.getByRole('button', { name: d.submit }));
  const date = (value: string) => fireEvent.change(screen.getByLabelText(d.date), { target: { value } });
  const chair = async () => {
    await screen.findByRole('option', { name: 'Тестовий Голова' });
    fireEvent.change(screen.getByLabelText(d.chair), { target: { value: chairId } });
  };

  it('marks the meeting date alone', async () => {
    open();
    await openDialog();
    const form = screen.getByRole('dialog');
    expect(Array.from(form.querySelectorAll('[aria-required]'), (c) => c.id)).toEqual(['new-protocol-meeting_date']);
    expect(starsIn(form)).toBe(1);
    expect(within(form).getByText(uk.requiredNote)).toBeInTheDocument();
  });

  it('creates from the date and the chair of the board on that date, then opens the protocol', async () => {
    const router = open();
    await openDialog();
    date('2027-02-01');
    await chair();
    expect(calls.some((c) => c.includes('/board-members?') && c.includes('on=2027-02-01'))).toBe(true);
    submit();
    await waitFor(() => expect(router.state.location.pathname).toBe(`${listPath}/${createdId}`));
    expect(bodies).toEqual([{ meeting_date: '2027-02-01', chair_board_member_id: chairId }]);
  });

  it('sends no chair when none is chosen, and asks for the chair again for another date', async () => {
    open();
    await openDialog();
    date('2027-02-01');
    await chair();
    date('2027-02-02');
    submit();
    await waitFor(() => expect(bodies).toEqual([{ meeting_date: '2027-02-02', chair_board_member_id: null }]));
  });

  it('asks for the date before anything is sent', async () => {
    open();
    await openDialog();
    submit();
    expect(screen.getByLabelText(d.date)).toHaveAccessibleDescription(d.fieldErrors.meeting_date);
    expect(screen.getByLabelText(d.date)).toHaveAttribute('aria-invalid', 'true');
    expect(bodies).toEqual([]);
  });

  it('says with a link that another open protocol has the date, and does not stop', async () => {
    pages = items([summary(1, 'draft', [], { meeting_date: '2027-02-01' }), summary(2, 'signed', [], { meeting_date: '2027-02-02' })]);
    open();
    const box = await openDialog();
    date('2027-02-02');
    expect(box.queryByText(d.sameDate)).toBeNull();
    date('2027-02-01');
    expect(box.getByText(d.sameDate)).toBeInTheDocument();
    expect(box.getByRole('link', { name: d.sameDateOpen }).getAttribute('href')).toBe(`${listPath}/${id(1)}`);
    submit();
    await waitFor(() => expect(bodies).toHaveLength(1));
  });

  it('names the missing settings with a link to them', async () => {
    createAnswer = () => problem(409, 'governance.settings_missing', ['/meeting_form', '/signers']);
    open();
    const box = await openDialog();
    date('2027-02-01');
    submit();
    expect(await box.findByRole('alert')).toHaveTextContent(d.settingsMissing('форма засідання, підписанти'));
    expect(box.getByRole('link', { name: d.settingsLink }).getAttribute('href')).toBe(`/o/${association}/settings`);
    expect(screen.getByLabelText(d.date)).toHaveValue('2027-02-01');
  });

  it('shows a refused chair and date at their fields and keeps what was typed', async () => {
    createAnswer = () => problem(422, undefined, ['/chair_board_member_id', '/meeting_date']);
    open();
    await openDialog();
    date('2027-02-01');
    await chair();
    submit();
    await waitFor(() => expect(screen.getByLabelText(d.chair)).toHaveAccessibleDescription(d.fieldErrors.chair_board_member_id));
    expect(screen.getByLabelText(d.date)).toHaveAccessibleDescription(d.fieldErrors.meeting_date);
    expect(screen.getByLabelText(d.chair)).toHaveValue(chairId);
    expect(screen.getByLabelText(d.date)).toHaveValue('2027-02-01');
    expect(document.body).not.toHaveTextContent('SERVER');
  });

  it.each([
    ['a network error', () => Promise.reject(new TypeError('Failed to fetch')), d.failed],
    ['a 500', () => problem(500), d.failed],
    ['a вимкнене ОСББ', () => problem(403, 'identity.association_disabled'), uk.association.disabled('SERVER DETAIL')],
  ])('keeps the typed date after %s', async (_name, answer, text) => {
    createAnswer = answer;
    open();
    const box = await openDialog();
    date('2027-02-01');
    submit();
    expect(await box.findByRole('alert')).toHaveTextContent(text);
    expect(screen.getByLabelText(d.date)).toHaveValue('2027-02-01');
  });

  it.each([
    [401, 'identity.session_required', '/sign-in'],
    [403, 'identity.not_current_member', '/no-access'],
  ])('leaves on a %i %s', async (status, code, path) => {
    createAnswer = () => problem(status, code);
    const router = open();
    await openDialog();
    date('2027-02-01');
    submit();
    await waitFor(() => expect(router.state.location.pathname).toBe(path));
  });
});

describe('the menu and the landing page', () => {
  it('has «Протоколи» first and no «Справи»', async () => {
    open();
    const nav = await screen.findByRole('complementary');
    const links = within(within(nav).getByRole('navigation')).getAllByRole('link');
    expect(links[0]).toHaveTextContent(t.title);
    expect(links[0]?.getAttribute('href')).toBe(listPath);
    expect(within(nav).queryByRole('link', { name: /Справи/ })).toBeNull();
  });

  it('is where a signed-in person lands', async () => {
    const router = open('/');
    await waitFor(() => expect(router.state.location.pathname).toBe(listPath));
  });
});

describe('the old addresses of «Справи» lead to «Документи» (AC-66)', () => {
  it.each([
    `/o/${association}/cases`,
    `/o/${association}/cases/c-101`,
    `/o/${association}/cases/c-101/protocol`,
    '/cases',
    '/cases/c-101/protocol',
  ])('%s', async (path) => {
    const router = open(path);
    await waitFor(() => expect(router.state.location.pathname).toBe(`/o/${association}/documents`));
  });
});
