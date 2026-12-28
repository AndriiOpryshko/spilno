import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRouter, RouterProvider } from '@tanstack/react-router';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { uk } from '@/i18n/uk';
import { routeTree } from '@/routeTree.gen';
import { starsIn } from '@/test/required-marks';

// «Протоколи» and «Новий протокол» (T46, AC-55, AC-66) through the real route tree over a fake API.
const t = uk.protocols;
const d = uk.protocols.dialog;
const association = '00000000-0000-7000-8000-000000000001';
const other = '00000000-0000-7000-8000-000000000002';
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

let pages: (cursor: string | null, params: URLSearchParams) => Response | Promise<Response>;
// The signed-in person belongs to a second ОСББ too.
let second: boolean;
let createAnswer: () => Response | Promise<Response>;
let disabled: boolean;
let position: string | null;
// The renumbering as the server computes it now, and its answer to the acceptance.
let changes: unknown[];
let outOfOrder: boolean;
let readFails: boolean;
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
    return Promise.resolve(json(200, { items: [{ association_id: association, association_name: 'ОСББ «Липки»', association_state: disabled ? 'disabled' : 'connected', board_member_id: position && chairId, position }, ...(second ? [{ association_id: other, association_name: 'ОСББ «Друге»', association_state: 'connected', board_member_id: chairId, position }] : [])], next_cursor: null }));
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
  if (path === `${base}/protocols/renumbering` && readFails) return Promise.resolve(problem(500, 'system.internal'));
  if (path === `${base}/protocols/renumbering`) return Promise.resolve(json(200, { items: changes, out_of_order: outOfOrder }));
  if (path === `${base}/protocols`) return Promise.resolve(pages(url.searchParams.get('cursor'), url.searchParams));
  if (path === `${base}/registry/decisions`) return Promise.resolve(json(200, { items: [], next_cursor: null }));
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
  readFails = false;
  applyAnswer = () => json(200, { items: changes, out_of_order: false });
  second = false;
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

  it('shows a withdrawn protocol with its meeting alone, no number and no separator', async () => {
    pages = items([summary(1, 'withdrawn', ['Знятий'])]);
    open();
    const link = within(await list()).getByRole('link');
    expect(link).toHaveTextContent(uk.protocols.meeting('11.01.2027'));
    expect(link.textContent).not.toMatch(/[№·]/);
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
  const change = (n: number, old_number: number, new_number: number) => ({ protocol_id: id(n), protocol_revision: n + 4, meeting_date: `2027-01-1${n}`, old_number, new_number, signed: false, paper_number: null as number | null });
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

  it('stays when a filter finds nothing, and is not on «Підписані рішення»', async () => {
    pages = (_, params) => items(params.has('state') ? [] : [summary(1, 'ready_for_signing', ['Ліфт'], { number: 5 })])();
    open();
    await waitFor(async () => expect(await button()).toBeEnabled());
    fireEvent.change(screen.getByLabelText(uk.registry.filters.state), { target: { value: 'signed' } });
    fireEvent.click(screen.getByRole('button', { name: uk.registry.filters.submit }));
    expect(await screen.findByText(uk.registry.noMatch)).toBeInTheDocument();
    expect(await button()).toBeEnabled();
    fireEvent.mouseDown(screen.getByRole('tab', { name: t.tabs.signed }));
    fireEvent.click(screen.getByRole('tab', { name: t.tabs.signed }));
    await screen.findByText(uk.registry.empty);
    expect(screen.queryByRole('button', { name: r.action })).toBeNull();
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

  it('names the signed ones apart, with the warning about their paper (AC-138)', async () => {
    changes = [change(2, 5, 4), { ...change(1, 4, 5), signed: true, paper_number: 3 }];
    open();
    const d = await openDialog();
    expect(d).toHaveTextContent(r.warning);
    expect(rows(d)).toEqual([`${r.row(5, 4)}${t.meeting('12.01.2027')}`]);
    const signed = within(d).getByRole('region', { name: r.signedList });
    expect(signed).toHaveTextContent(r.signedWarning);
    expect(signed).toHaveTextContent(`${r.row(4, 5)}${uk.registry.paper(3)}`);
  });

  it('warns only about the paper when every one is signed', async () => {
    changes = [{ ...change(1, 4, 5), signed: true, paper_number: 4 }];
    open();
    const d = await openDialog();
    expect(d).toHaveTextContent(r.signedWarning);
    expect(d).not.toHaveTextContent(r.warning);
    expect(d).not.toHaveTextContent(uk.registry.paper(4));
  });

  it('shows the current number first and the paper one only when it differs (AC-139)', async () => {
    pages = items([summary(1, 'signed', ['Ліфт'], { number: 15, paper_number: 14 }), summary(2, 'signed', ['Насос'], { number: 3, paper_number: 3 })]);
    open();
    expect((await list()) && screen.getByRole('link', { name: /Ліфт/ })).toHaveTextContent('№ 15 · на папері № 14');
    expect(screen.getByRole('link', { name: /Насос/ })).not.toHaveTextContent('на папері');
  });

  it('shows the new list when it changed, and accepts that one', async () => {
    open();
    const d = await openDialog();
    applyAnswer = () => {
      changes = [change(3, 7, 6)];
      return problem(409, 'governance.renumbering_changed');
    };
    calls = [];
    fireEvent.click(within(d).getByRole('button', { name: r.confirm }));
    expect(await within(d).findByRole('alert')).toHaveTextContent(r.changed);
    expect(calls.filter((c) => c === `GET ${base}/protocols/renumbering`)).toHaveLength(1);
    expect(rows(d)).toEqual([`${r.row(7, 6)}${t.meeting('13.01.2027')}`]);
    applyAnswer = () => json(200, { items: changes, out_of_order: false });
    fireEvent.click(within(d).getByRole('button', { name: r.confirm }));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(bodies[1]).toEqual({ items: [{ protocol_id: id(3), protocol_revision: 7, new_number: 6 }] });
  });

  it('words a renumbering refused because the files are being moved', async () => {
    open();
    const d = await openDialog();
    applyAnswer = () => problem(409, 'governance.storage_moving');
    fireEvent.click(within(d).getByRole('button', { name: r.confirm }));
    expect(await within(d).findByRole('alert')).toHaveTextContent(uk.protocolPage.refusal['governance.storage_moving']!);
  });

  it.each([
    ['the list changed', () => problem(409, 'governance.renumbering_changed')],
    ['the connection was lost', () => Promise.reject(new TypeError('Failed to fetch'))],
  ])('never offers the old list again when %s and the new one cannot be read', async (_, answer) => {
    open();
    const d = await openDialog();
    applyAnswer = () => {
      changes = [change(3, 7, 6)];
      readFails = true;
      return answer();
    };
    fireEvent.click(within(d).getByRole('button', { name: r.confirm }));
    expect(await within(d).findByRole('alert')).toHaveTextContent(r.loadError);
    expect(within(d).queryByRole('list', { name: r.list })).toBeNull();
    expect(within(d).queryByRole('button', { name: r.confirm })).toBeNull();
    expect(within(d).queryByText(r.nothingLeft)).toBeNull();
    fireEvent.click(within(d).getByRole('button', { name: r.close }));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(await button()).toBeDisabled();
    expect(await button()).toHaveAccessibleDescription(r.loadError);
    readFails = false;
    fireEvent.click(screen.getByRole('button', { name: uk.association.retry }));
    expect(rows(await openDialog())).toEqual([`${r.row(7, 6)}${t.meeting('13.01.2027')}`]);
  });

  it('reads the list again from inside the window', async () => {
    open();
    const d = await openDialog();
    applyAnswer = () => {
      changes = [change(3, 7, 6)];
      readFails = true;
      return problem(409, 'governance.renumbering_changed');
    };
    fireEvent.click(within(d).getByRole('button', { name: r.confirm }));
    const retry = await within(d).findByRole('button', { name: uk.association.retry });
    readFails = false;
    fireEvent.click(retry);
    expect(await within(d).findByRole('button', { name: r.confirm })).toBeEnabled();
    expect(rows(d)).toEqual([`${r.row(7, 6)}${t.meeting('13.01.2027')}`]);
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
  // The button waits for the check of a picked date.
  const submit = async () => {
    const button = screen.getByRole('button', { name: d.submit });
    await waitFor(() => expect(button).toBeEnabled());
    fireEvent.click(button);
  };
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
    await submit();
    await waitFor(() => expect(router.state.location.pathname).toBe(`${listPath}/${createdId}`));
    expect(bodies).toEqual([{ meeting_date: '2027-02-01', chair_board_member_id: chairId }]);
  });

  it('sends no chair when none is chosen, and asks for the chair again for another date', async () => {
    open();
    await openDialog();
    date('2027-02-01');
    await chair();
    date('2027-02-02');
    await submit();
    await waitFor(() => expect(bodies).toEqual([{ meeting_date: '2027-02-02', chair_board_member_id: null }]));
  });

  it('asks for the date before anything is sent', async () => {
    open();
    await openDialog();
    await submit();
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
    expect(await box.findByText(d.sameDate)).toBeInTheDocument();
    expect(box.getByRole('link', { name: d.sameDateOpen }).getAttribute('href')).toBe(`${listPath}/${id(1)}`);
    await submit();
    await waitFor(() => expect(bodies).toHaveLength(1));
  });

  const dateCalls = () => calls.filter((c) => c.startsWith(`GET ${base}/protocols?`) && c.includes('date_from='));

  it('asks for the protocols of the chosen date, so an old open one is still found', async () => {
    // Older than every page of the list: only the request by date answers with it.
    pages = (_, params) => items(params.get('date_from') === '2027-02-01' ? [summary(1, 'draft', [], { meeting_date: '2027-02-01' })] : [], 'older')();
    open();
    const box = await openDialog();
    // A half-typed date reads as ''.
    date('');
    expect(dateCalls()).toEqual([]);
    date('2027-02-01');
    expect(await box.findByRole('link', { name: d.sameDateOpen })).toHaveAttribute('href', `${listPath}/${id(1)}`);
    expect(dateCalls()).toEqual([`GET ${base}/protocols?date_from=2027-02-01&date_to=2027-02-01&limit=100`]);
  });

  it('says that the date could not be checked, offers a retry, and still creates', async () => {
    let fail = true;
    pages = (_, params) => (params.has('date_from') && fail ? problem(500) : items([])());
    open();
    const box = await openDialog();
    date('2027-02-01');
    expect(await box.findByRole('alert')).toHaveTextContent(d.sameDateFailed);
    fail = false;
    fireEvent.click(box.getByRole('button', { name: uk.association.retry }));
    await waitFor(() => expect(box.queryByRole('alert')).toBeNull());
    fail = true;
    date('2027-02-02');
    expect(await box.findByRole('alert')).toHaveTextContent(d.sameDateFailed);
    await submit();
    await waitFor(() => expect(bodies).toEqual([{ meeting_date: '2027-02-02', chair_board_member_id: null }]));
  });

  it('holds the submit button while the date is being checked', async () => {
    let answer: (response: Response) => void = () => {};
    pages = (_, params) => (params.has('date_from') ? new Promise<Response>((resolve) => (answer = resolve)) : items([])());
    open();
    const box = await openDialog();
    expect(box.getByRole('button', { name: d.submit })).toBeEnabled();
    date('2027-02-01');
    await waitFor(() => expect(box.getByRole('button', { name: d.submit })).toBeDisabled());
    answer(items([])());
    await waitFor(() => expect(box.getByRole('button', { name: d.submit })).toBeEnabled());
  });

  it('names the missing settings with a link to them', async () => {
    createAnswer = () => problem(409, 'governance.settings_missing', ['/meeting_form', '/signers']);
    open();
    const box = await openDialog();
    date('2027-02-01');
    await submit();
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
    await submit();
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
    await submit();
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
    await submit();
    await waitFor(() => expect(router.state.location.pathname).toBe(path));
  });
});

describe('the tabs and the search of «Протоколи»', () => {
  const f = uk.registry.filters;
  const tab = (name: string) => screen.getByRole('tab', { name });
  const pick = (name: string) => fireEvent.mouseDown(tab(name));
  const field = (label: string) => screen.getByLabelText(label);
  const type = (label: string, value: string) => fireEvent.change(field(label), { target: { value } });
  const find = () => fireEvent.click(screen.getByRole('button', { name: f.submit }));
  // The layout asks for one protocol of its own; the list asks for a hundred.
  const listCalls = () => calls.filter((c) => c.startsWith(`GET ${base}/protocols?limit=100`));
  const registryCalls = () => calls.filter((c) => c.startsWith(`GET ${base}/registry/decisions`));
  const lastParams = () => Object.fromEntries(new URL(listCalls().at(-1)!.slice(4), 'http://localhost').searchParams);
  const settled = (router: ReturnType<typeof open>, href: string) => waitFor(() => expect(router.state.resolvedLocation?.href).toBe(href));
  const found = items([summary(1, 'draft', ['Знайдений'])]);
  const none = items([]);

  it('keeps the tab in the address, «Усі» without it, and reads only the open one', async () => {
    const router = open();
    await screen.findByText(t.empty);
    expect(tab(t.tabs.all)).toHaveAttribute('aria-selected', 'true');
    expect(screen.getByRole('form', { name: f.label })).toBeInTheDocument();
    expect(registryCalls()).toEqual([]);
    const before = listCalls().length;
    pick(t.tabs.signed);
    expect(await screen.findByText(uk.registry.empty)).toBeInTheDocument();
    await settled(router, `${listPath}?tab=signed`);
    expect(screen.getByRole('form', { name: f.label })).toBeInTheDocument();
    expect(listCalls()).toHaveLength(before);
    pick(t.tabs.all);
    await screen.findByText(t.empty);
    await settled(router, listPath);
  });

  it('sends the filled filters under the contract’s names', async () => {
    open();
    await screen.findByText(t.empty);
    expect(listCalls()).toEqual([`GET ${base}/protocols?limit=100`]);
    type(f.counterparty, ' Покрівля ');
    type(f.subject, 'ремонт');
    type(f.amountFrom, '100');
    type(f.amountTo, '200.5');
    type(f.dateFrom, '2026-01-01');
    type(f.dateTo, '2026-12-31');
    find();
    await waitFor(() =>
      expect(lastParams()).toEqual({ limit: '100', counterparty: 'Покрівля', subject: 'ремонт', amount_from_kopiyky: '10000', amount_to_kopiyky: '20050', date_from: '2026-01-01', date_to: '2026-12-31' }),
    );
    expect(await screen.findByText(uk.registry.noMatch)).toBeInTheDocument();
    expect(screen.queryByText(t.empty)).toBeNull();
    expect(screen.getByRole('button', { name: t.new })).toBeInTheDocument();
  });

  it('keeps the applied search and the typed text across a switch of tabs, neither in the address', async () => {
    pages = (_, params) => (params.has('subject') ? found() : none());
    const router = open();
    await screen.findByText(t.empty);
    type(f.subject, 'ремонт');
    find();
    await screen.findByRole('link', { name: /Знайдений/ });
    type(f.counterparty, 'ще не шукали');
    pick(t.tabs.signed);
    await screen.findByText(uk.registry.noMatch);
    expect(field(f.subject)).toHaveValue('ремонт');
    expect(field(f.counterparty)).toHaveValue('ще не шукали');
    expect(registryCalls().at(-1)).toContain('subject=');
    expect(registryCalls().join()).not.toContain('counterparty=');
    await settled(router, `${listPath}?tab=signed`);
    pick(t.tabs.all);
    expect(await screen.findByRole('link', { name: /Знайдений/ })).toBeInTheDocument();
    expect(field(f.subject)).toHaveValue('ремонт');
    expect(field(f.counterparty)).toHaveValue('ще не шукали');
    expect(lastParams()).not.toHaveProperty('counterparty');
    await settled(router, listPath);
  });

  it('forgets the search for another association', async () => {
    second = true;
    const router = open();
    await screen.findByText(t.empty);
    type(f.subject, 'ремонт');
    await router.navigate({ to: '/o/$associationId/protocols', params: { associationId: other } });
    await waitFor(() => expect(field(f.subject)).toHaveValue(''));
    await settled(router, `/o/${other}/protocols`);
  });

  it('marks a refused range and keeps what was typed', async () => {
    pages = (_, params) => (params.has('amount_from_kopiyky') ? problem(422, 'governance.search_invalid', ['/query/amount_from_kopiyky']) : none());
    open();
    await screen.findByText(t.empty);
    type(f.amountFrom, '300');
    type(f.amountTo, '10');
    find();
    await waitFor(() => expect(field(f.amountFrom)).toHaveAttribute('aria-invalid', 'true'));
    expect(screen.getByRole('alert')).toHaveTextContent(f.invalidTitle);
    expect(screen.queryByText(uk.association.requestFailed)).toBeNull();
    expect(field(f.amountFrom)).toHaveDisplayValue('300');
    expect(field(f.amountTo)).toHaveDisplayValue('10');
    expect(field(f.amountTo)).not.toHaveAttribute('aria-invalid');
    expect(screen.getByRole('button', { name: t.new })).toBeInTheDocument();
  });

  it('carries the filter to the next page', async () => {
    pages = (cursor) => (cursor ? items([summary(1, 'draft', ['Друга'])])() : items([summary(2, 'draft', ['Перша'])], 'c2')());
    open();
    await screen.findByRole('link', { name: /Перша/ });
    type(f.subject, 'ремонт');
    find();
    await waitFor(() => expect(lastParams()).toHaveProperty('subject', 'ремонт'));
    fireEvent.click(await screen.findByRole('button', { name: t.more }));
    await screen.findByRole('link', { name: /Друга/ });
    expect(lastParams()).toEqual({ limit: '100', subject: 'ремонт', cursor: 'c2' });
  });

  const offered = () => within(field(f.state)).getAllByRole('option').map((o) => [(o as HTMLOptionElement).value, o.textContent]);

  it('offers every status that a protocol can have, all of them first', async () => {
    open();
    await screen.findByText(t.empty);
    expect(offered()).toEqual([
      ['', f.anyState],
      ['draft', 'Формування'],
      ['ready_for_vote', 'Голосування'],
      ['ready_for_signing', 'Готовий до підпису'],
      ['signed', 'Підписаний'],
      ['withdrawn', 'Знятий з розгляду'],
    ]);
  });

  it('sends the status on «Знайти», with the text and to the next page; alone it counts as a filter', async () => {
    pages = (cursor, params) => {
      if (!params.has('state')) return none();
      if (!params.has('subject')) return none();
      return cursor ? items([summary(1, 'draft', ['Друга'])])() : items([summary(2, 'draft', ['Перша'])], 'c2')();
    };
    open();
    await screen.findByText(t.empty);
    type(f.state, 'draft');
    expect(listCalls()).toHaveLength(1);
    find();
    expect(await screen.findByText(uk.registry.noMatch)).toBeInTheDocument();
    expect(lastParams()).toEqual({ limit: '100', state: 'draft' });
    type(f.subject, 'ремонт');
    find();
    fireEvent.click(await screen.findByRole('button', { name: t.more }));
    await screen.findByRole('link', { name: /Друга/ });
    expect(lastParams()).toEqual({ limit: '100', state: 'draft', subject: 'ремонт', cursor: 'c2' });
  });

  it('keeps the status across a switch of tabs; the signed decisions neither show, send nor count it', async () => {
    open();
    await screen.findByText(t.empty);
    type(f.state, 'withdrawn');
    find();
    await screen.findByText(uk.registry.noMatch);
    pick(t.tabs.signed);
    expect(await screen.findByText(uk.registry.empty)).toBeInTheDocument();
    expect(screen.queryByLabelText(f.state)).toBeNull();
    // A search from this tab keeps the status for the other one.
    type(f.subject, 'ремонт');
    find();
    await screen.findByText(uk.registry.noMatch);
    expect(registryCalls().join()).not.toContain('state=');
    pick(t.tabs.all);
    await screen.findByText(uk.registry.noMatch);
    expect(field(f.state)).toHaveValue('withdrawn');
    expect(lastParams()).toEqual({ limit: '100', state: 'withdrawn', subject: 'ремонт' });
  });

  it('still warns about the date of an open protocol that the filter hides', async () => {
    pages = (_, params) => (params.has('subject') ? none() : items([summary(1, 'draft', [], { meeting_date: '2027-02-01' })])());
    open();
    await screen.findByRole('list', { name: t.list });
    type(f.subject, 'немає');
    type(f.state, 'signed');
    find();
    await screen.findByText(uk.registry.noMatch);
    fireEvent.click(screen.getByRole('button', { name: t.new }));
    fireEvent.change(await screen.findByLabelText(d.date), { target: { value: '2027-02-01' } });
    expect(await screen.findByText(d.sameDate)).toBeInTheDocument();
  });

  it('keeps both tabs in a вимкнене ОСББ: «Усі» holds nothing, the signed decisions work', async () => {
    disabled = true;
    vi.stubGlobal('fetch', vi.fn((input: RequestInfo | URL, init?: RequestInit) =>
      new URL(String(input), 'http://localhost').pathname === `${base}/registry/decisions`
        ? Promise.resolve(json(200, { items: [], next_cursor: null }))
        : fakeApi(input, init),
    ));
    const router = open();
    await waitFor(() => expect(screen.getByRole('alert')).toHaveTextContent('Доступ призупинено'));
    await waitFor(() => expect(screen.queryByRole('form', { name: f.label })).toBeNull());
    expect(tab(t.tabs.all)).toHaveAttribute('aria-selected', 'true');
    expect(screen.getAllByRole('alert')).toHaveLength(1);
    pick(t.tabs.signed);
    expect(await screen.findByText(uk.registry.empty)).toBeInTheDocument();
    expect(screen.getByRole('form', { name: f.label })).toBeInTheDocument();
    await settled(router, `${listPath}?tab=signed`);
  });

  it('gives a ревізор both tabs with the search, and no «Новий протокол»', async () => {
    position = 'auditor';
    pages = found;
    open();
    await screen.findByRole('link', { name: /Знайдений/ });
    expect(screen.getByRole('form', { name: f.label })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: t.new })).toBeNull();
    pick(t.tabs.signed);
    await screen.findByText(uk.registry.empty);
    expect(screen.getByRole('form', { name: f.label })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: t.new })).toBeNull();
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
