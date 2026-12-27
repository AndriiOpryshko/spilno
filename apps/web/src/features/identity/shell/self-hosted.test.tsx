import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRouter, RouterProvider } from '@tanstack/react-router';
import { cleanup, configure, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import type { BoardPosition } from '@/api/gen/model';
import { uk } from '@/i18n/uk';
import { routeTree } from '@/routeTree.gen';

import { rightsOf } from './use-rights';

// An installation that serves one association, and what a reader of it is offered, through the real route tree.
configure({ asyncUtilTimeout: 5000 });

const association = '00000000-0000-7000-8000-000000000001';
const person = '00000000-0000-7000-8000-00000000b001';
const auditor = '00000000-0000-7000-8000-00000000b002';
const protocolId = '00000000-0000-7000-8000-00000000a001';
const documentId = '00000000-0000-7000-8000-00000000d001';
const at = (path: string) => `/o/${association}${path}`;
const gov = `/api/governance/associations/${association}`;

let hosted: boolean;
let admin: boolean;
// The position of the signed-in person; null for the admin off the roster; undefined for no membership.
let position: BoardPosition | null | undefined;
let refusal: Response | undefined;
let calls: string[];
let bodies: Record<string, unknown>[];

const amount = { amount_kopiyky: 100, confirmed_by_member_id: null, confirmed_at: null };
const libraryDocument = {
  id: documentId,
  file: { id: 'f1', original_name: 'koshtorys.pdf', media_type: 'application/pdf', size_bytes: 10, sha256: 'x', uploaded_by_member_id: person, created_at: '2027-01-08T10:00:00Z' },
  card: { revision: 1, kind: 'estimate', number: '14', document_date: null, counterparty: null, subject: null, due_text: null, description: null, currency: 'UAH', net: amount, vat: amount, total: { ...amount, amount_kopiyky: 200 }, amounts_state: 'needs_review' },
  used_in: [],
  created_by_member_id: person,
  created_at: '2027-01-08T10:00:00Z',
};
const protocol = {
  id: protocolId,
  meeting: { id: 'm1', held_at: '2027-01-12T10:00:00Z', meeting_date: '2027-01-12', chair_board_member_id: null },
  state: 'draft',
  revision: 1,
  number: null,
  copied_from_protocol_id: null,
  created_by_member_id: person,
  created_at: '2027-01-09T10:00:00Z',
  roster_in_force: [],
  agenda_items: [{ id: 'i1', position: 1, case_id: null, subject: 'Ліфт', description: null, documents: [{ id: 'l1', document: libraryDocument, changed_amounts: [] }], fragments: [], wording_author_member_id: person, wording_revised_at: '2027-01-09T10:00:00Z', slots: [] }],
  documents: [],
  before_pdf: [],
  poll_rounds: [],
  print_copies: [],
  transitions: [],
};
const member = (id: string, full_name: string, role: BoardPosition) => ({ id, full_name, sign_in_email: null, term_start: '2025-01-01', term_end: null, revised_by_member_id: null, revised_at: '2025-01-01T00:00:00Z', position: role, decision_id: null, decision_effect: null });

const json = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': status >= 400 ? 'application/problem+json' : 'application/json' } });

function fakeApi(input: RequestInfo | URL, init?: RequestInit): Response {
  const path = new URL(String(input), 'http://localhost').pathname;
  const method = init?.method ?? 'GET';
  calls.push(`${method} ${path}`);
  if (method !== 'GET') {
    bodies.push(JSON.parse(String(init?.body)));
    if (refusal) return refusal.clone();
    return json(422, { status: 422, code: 'governance.roster_entry_invalid', errors: [{ pointer: '/position', detail: 'x' }] });
  }
  if (path === '/api/identity/session') return json(200, { account_id: person, email: 'user-1@example.test', is_operator: admin, hosted });
  if (path === '/api/identity/memberships') {
    const items = position === undefined ? [] : [{ association_id: association, association_name: 'ОСББ «Липки»', association_state: 'connected', board_member_id: position && person, position }];
    return json(200, { items, next_cursor: null });
  }
  if (path === `/api/identity/associations/${association}`) return json(200, { id: association, name: 'ОСББ «Липки»', edrpou: '12345678', address: 'вул. Тестова, 1', state: 'connected', head_full_name: null, connected_by_hand: false, history: [] });
  if (path.endsWith('/storage-connection')) return json(200, { connected: false, google_account_email: null, connected_by_member_id: null, connected_at: null });
  if (path === `${gov}/board-members`) return json(200, { items: [member(person, 'Перша Особа', 'member'), member(auditor, 'Ревізор Тестовий', 'auditor')], next_cursor: null });
  if (path === `${gov}/protocols`) return json(200, { items: [{ id: protocolId, meeting_id: 'm1', meeting_date: '2027-01-12', state: 'draft', revision: 1, number: null, created_at: '2027-01-09T10:00:00Z', case_titles: [], agenda_subjects: ['Ліфт'] }], next_cursor: null });
  if (path === `${gov}/protocols/${protocolId}`) return json(200, protocol);
  if (path === `${gov}/documents`) return json(200, { items: [libraryDocument], next_cursor: null });
  if (path === `${gov}/documents/${documentId}`) return json(200, { ...libraryDocument, reading_available: true, reading: null, card_reading: null, superseded: false, versions: [{ id: documentId, previous_version_id: null, created_at: '2027-01-08T10:00:00Z' }] });
  if (path === `${gov}/settings`) return json(200, { id: 's1', meeting_form: 'Засідання правління в очній формі', signers: 'Голова правління', register_start_number: 1, next_number: 1, created_by_member_id: person, created_at: '2027-01-01T00:00:00Z' });
  if (path === `${gov}/registry/protocols/${protocolId}`) {
    const facts = { present_member_ids: [], item_votes: [], has_handwritten_corrections: false, corrections_note: null, signed_scan: libraryDocument.file };
    return json(200, { ...protocol, number: 4, meeting_date: '2027-01-12', agenda_items: [], meeting_facts: facts, print_copy: { file: libraryDocument.file }, poll_history: [] });
  }
  return json(404, {});
}

function open(path: string) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  const router = createRouter({ routeTree, context: { queryClient }, history: createMemoryHistory({ initialEntries: [path] }) });
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
  return router;
}

beforeEach(() => {
  hosted = false;
  admin = false;
  position = 'member';
  refusal = undefined;
  calls = [];
  bodies = [];
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => fakeApi(input, init)));
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const button = (name: string | RegExp) => screen.queryByRole('button', { name });
const link = (name: string | RegExp) => screen.queryByRole('link', { name });
// Twice in the DOM: the sidebar and the closed mobile menu, one of them hidden by CSS.
const note = () => screen.queryAllByText(uk.shell.viewOnly);

describe('rightsOf', () => {
  const session = (is_operator: boolean, hostedOne: boolean) => ({ account_id: person, email: 'a@example.test', is_operator, hosted: hostedOne });
  const seat = (role: BoardPosition | null) => ({ association_id: association, association_name: 'x', association_state: 'connected' as const, board_member_id: role && person, position: role });

  it('gives the board both, the ревізор neither, and the admin off the board the roster and storage only', () => {
    expect(rightsOf(session(false, false), seat('head'))).toEqual({ canEdit: true, canManage: true });
    expect(rightsOf(session(false, false), seat('member'))).toEqual({ canEdit: true, canManage: true });
    expect(rightsOf(session(false, false), seat('auditor'))).toEqual({ canEdit: false, canManage: false });
    expect(rightsOf(session(true, false), seat('auditor'))).toEqual({ canEdit: false, canManage: true });
    expect(rightsOf(session(true, false), seat(null))).toEqual({ canEdit: false, canManage: true });
    expect(rightsOf(session(true, true), seat(null))).toEqual({ canEdit: false, canManage: false });
  });

  it('gives nothing until the membership is read', () => {
    expect(rightsOf(session(true, false), undefined)).toEqual({ canEdit: false, canManage: false });
  });
});

// Each page: what marks it as loaded, and the write controls it offers the board.
const surfaces: [string, string, () => Promise<unknown>, (() => unknown)[]][] = [
  ['the list of protocols', '/protocols', () => screen.findByRole('link', { name: /Ліфт/ }), [() => button(uk.protocols.new), () => button(uk.protocolPage.remove.of('Ліфт'))]],
  [
    'the protocol page',
    `/protocols/${protocolId}`,
    () => screen.findByRole('heading', { level: 2, name: /Пункт 1/ }),
    [
      () => button(uk.protocolPage.changeMeeting),
      () => button(uk.protocolPage.remove.action),
      () => button(uk.protocolPage.addItem),
      () => button(uk.protocolPage.removeItemLabel(1)),
      () => button(uk.protocolPage.saveItem(1)),
      () => button(uk.documents.upload),
      () => button(uk.protocolPage.pick),
      () => button(/^Прибрати/),
      () => screen.queryByLabelText(uk.protocolPage.subject),
    ],
  ],
  ['the library', '/documents', () => screen.findByRole('link', { name: /Кошторис № 14/ }), [() => button(uk.documents.upload), () => button(uk.documents.deleteLabel('Кошторис № 14'))]],
  [
    'the document card',
    `/documents/${documentId}`,
    () => screen.findByLabelText(uk.documents.fields.number),
    [
      () => button(uk.documents.save),
      () => button(uk.documents.confirm),
      () => button(uk.documents.delete),
      () => button(uk.documents.uploadVersion),
      () => (screen.getByLabelText(uk.documents.fields.number).matches(':disabled') ? null : 'an open field'),
      () => (screen.getByLabelText(uk.documents.fields.description).matches(':disabled') ? null : 'an open field'),
    ],
  ],
  ['a signed protocol', `/registry/${protocolId}`, () => screen.findByRole('heading', { name: uk.registry.signed.title(4) }), [() => link(uk.registry.signed.newDecision)]],
  [
    'the settings',
    '/settings',
    () => screen.findByLabelText(uk.settings.meetingForm),
    [() => button(uk.settings.save), () => (screen.getByLabelText(uk.settings.meetingForm).matches(':disabled') ? null : 'an open field')],
  ],
];

describe.each(surfaces)('%s', (_, path, loaded, controls) => {
  it('offers a member of the board every write', async () => {
    open(at(path));
    await loaded();
    await waitFor(() => controls.forEach((control) => expect(control()).toBeTruthy()));
    expect(note()).toHaveLength(0);
  });

  it('offers a ревізор none and says the access is view-only, without sending anything', async () => {
    position = 'auditor';
    open(at(path));
    await loaded();
    await waitFor(() => expect(note().length).toBeGreaterThan(0));
    controls.forEach((control) => expect(control()).toBeNull());
    expect(calls.filter((c) => !c.startsWith('GET'))).toEqual([]);
  });
});

describe.each([
  ['the settings', '/settings', uk.settings.meetingForm],
  ['the document card', `/documents/${documentId}`, uk.documents.fields.number],
])('the form of %s', (_, path, label) => {
  const controls = async () => {
    const form = (await screen.findByLabelText(label)).closest('form')!;
    return [...form.querySelectorAll('input, select, textarea, button:not([data-slot="info-hint"])')];
  };

  it('keeps its hints working for a ревізор while every control is off', async () => {
    position = 'auditor';
    open(at(path));
    const all = await controls();
    await waitFor(() => expect(note().length).toBeGreaterThan(0));
    expect(all.length).toBeGreaterThan(0);
    all.forEach((control) => expect(control).toBeDisabled());
    const hints = screen.getByLabelText(label).closest('form')!.querySelectorAll('[data-slot="info-hint"]');
    expect(hints.length).toBeGreaterThan(0);
    hints.forEach((hint) => expect(hint).toBeEnabled());
    fireEvent.click(hints[0]!);
    expect(await screen.findByRole('tooltip')).toBeInTheDocument();
  });

  it('leaves every control on for a member of the board', async () => {
    open(at(path));
    await screen.findByLabelText(label);
    const all = await controls();
    await waitFor(() => all.forEach((control) => expect(control).toBeEnabled()));
  });
});

describe('the roster', () => {
  const t = uk.association.roster;

  it('lets the admin off the board add a person with a position, sends it and words a refusal of it', async () => {
    admin = true;
    position = null;
    open(at('/roster'));
    expect(await screen.findByRole('heading', { level: 1, name: t.people.title })).toBeInTheDocument();
    fireEvent.click(await screen.findByRole('button', { name: t.people.add }));
    const dialog = within(screen.getByRole('dialog'));
    const select = dialog.getByLabelText(t.people.position);
    expect(select).toHaveValue('member');
    fireEvent.change(select, { target: { value: 'auditor' } });
    fireEvent.click(dialog.getByRole('button', { name: t.save }));
    expect(await dialog.findByText(t.fieldErrors.position!)).toBeInTheDocument();
    expect(bodies[0]).toMatchObject({ position: 'auditor' });
    expect(screen.getAllByText(uk.shell.adminViewOnly).length).toBeGreaterThan(0);
  });

  it('says who may change things when the server refuses a write of a page opened earlier', async () => {
    refusal = json(403, { status: 403, code: 'identity.board_only' });
    open(at('/roster'));
    fireEvent.click(await screen.findByRole('button', { name: t.people.add }));
    const dialog = within(screen.getByRole('dialog'));
    fireEvent.click(dialog.getByRole('button', { name: t.save }));
    expect(await dialog.findByText(uk.association.boardOnly)).toBeInTheDocument();
  });

  it('neither shows nor sends a position on a hosted installation', async () => {
    hosted = true;
    open(at('/roster'));
    fireEvent.click(await screen.findByRole('button', { name: t.add }));
    const dialog = within(screen.getByRole('dialog'));
    expect(dialog.queryByLabelText(t.people.position)).toBeNull();
    fireEvent.click(dialog.getByRole('button', { name: t.save }));
    await waitFor(() => expect(bodies).toHaveLength(1));
    expect(bodies[0]).not.toHaveProperty('position');
  });

  it('gives a ревізор the list with nothing to press', async () => {
    position = 'auditor';
    open(at('/roster'));
    expect(await screen.findByText('Ревізор Тестовий')).toBeInTheDocument();
    expect(button(t.people.add)).toBeNull();
    expect(button(/^Змінити/)).toBeNull();
  });
});

describe('the hint for the admin off the board', () => {
  const t = uk.association.adminOffBoard;

  it.each(['/protocols', '/documents'])('on %s names their address and leads to the roster', async (path) => {
    admin = true;
    position = null;
    const router = open(at(path));
    expect(await screen.findByText(t.hint('user-1@example.test'))).toBeInTheDocument();
    fireEvent.click(screen.getByRole('link', { name: t.action }));
    await waitFor(() => expect(router.state.location.pathname).toBe(at('/roster')));
  });

  it.each([
    ['an admin on the board', true, 'member'],
    ['an admin who is the ревізор', true, 'auditor'],
    ['a ревізор', false, 'auditor'],
  ] as const)('is not shown to %s', async (_, isAdmin, seat) => {
    admin = isAdmin;
    position = seat;
    open(at('/protocols'));
    await screen.findByRole('link', { name: /Ліфт/ });
    expect(screen.queryByText(t.title)).toBeNull();
  });
});

it('offers no ревізор as головуючий', async () => {
  open(at('/protocols'));
  fireEvent.click(await screen.findByRole('button', { name: uk.protocols.new }));
  fireEvent.change(screen.getByLabelText(uk.protocols.dialog.date), { target: { value: '2027-01-13' } });
  expect(await screen.findByRole('option', { name: 'Перша Особа' })).toBeInTheDocument();
  expect(screen.queryByRole('option', { name: 'Ревізор Тестовий' })).toBeNull();
});

describe('what only a hosted installation has', () => {
  const filing = uk.applications.filing;

  it.each([true, false])('the card and the settings tabs, hosted: %s', async (value) => {
    hosted = value;
    admin = true;
    open(at('/association'));
    expect(await screen.findByRole('link', { name: uk.storage.connect })).toBeInTheDocument();
    expect(Boolean(link(uk.association.card.fileTransfer))).toBe(value);
    fireEvent.click(screen.getAllByRole('link', { name: uk.nav.settings })[0]!);
    await screen.findByRole('navigation', { name: uk.shell.settingsTabs });
    for (const name of [filing.linkOpen, filing.connectionTitle, uk.operator.entry]) expect(Boolean(link(name))).toBe(value);
  });

  it('offers a ревізор no storage to connect', async () => {
    position = 'auditor';
    open(at('/association'));
    expect(await screen.findByText(uk.storage.lineNotConnected)).toBeInTheDocument();
    expect(link(uk.storage.connect)).toBeNull();
  });

  it.each(['/applications', '/operator/applications', '/operator/associations'])('%s goes to no-access without calling its API', async (path) => {
    admin = true;
    const router = open(path);
    await waitFor(() => expect(router.state.location.pathname).toBe('/no-access'));
    expect(calls.filter((c) => /\/identity\/(applications|operator)/.test(c))).toEqual([]);
    await screen.findByRole('button', { name: uk.shell.signOut });
    expect(link(filing.linkOpen)).toBeNull();
    expect(link(uk.operator.entry)).toBeNull();
  });

  it('`/` opens the only association', async () => {
    const router = open('/');
    await waitFor(() => expect(router.state.location.pathname).toBe(at('/protocols')));
  });

  it('`/` tells the admin the association is not opened yet', async () => {
    admin = true;
    position = undefined;
    const router = open('/');
    expect(await screen.findByRole('heading', { name: uk.association.notOpened })).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/');
  });

  it('`/` sends anybody else without a membership to no-access', async () => {
    position = undefined;
    const router = open('/');
    await waitFor(() => expect(router.state.location.pathname).toBe('/no-access'));
  });
});
