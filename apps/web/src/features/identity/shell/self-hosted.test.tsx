import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRouter, RouterProvider } from '@tanstack/react-router';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import type { BoardPosition } from '@/api/gen/model';
import { uk } from '@/i18n/uk';
import { routeTree } from '@/routeTree.gen';
import { starsIn } from '@/test/required-marks';

import { rightsOf } from './use-rights';

// An installation that serves one association, and what a reader of it is offered, through the real route tree.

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
let card: { name: string; edrpou: string | null; address: string | null };
let bodies: Record<string, unknown>[];
let requisites: Record<string, unknown>;
let fund: Record<string, unknown>;
const identityRecord = `/api/identity/associations/${association}/requisites`;
const fundRecord = `/api/finance/associations/${association}/fund`;

const amount = { amount_kopiyky: 100, confirmed_by_member_id: null, confirmed_at: null };
const libraryDocument = {
  id: documentId,
  file: { id: 'f1', original_name: 'koshtorys.pdf', media_type: 'application/pdf', size_bytes: 10, sha256: 'x', uploaded_by_member_id: person, created_at: '2027-01-08T10:00:00Z' },
  card: { revision: 1, kind: 'estimate', number: '14', document_date: null, counterparty: null, counterparty_code: null, subject: null, due_text: null, description: null, currency: 'UAH', net: amount, vat: amount, total: { ...amount, amount_kopiyky: 200 }, amounts_state: 'needs_review' },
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
  agenda_items: [{ id: 'i1', position: 1, case_id: null, subject: 'Ліфт', description: null, documents: [{ id: 'l1', document: libraryDocument, changed_amounts: [] }], report_fragments: [], motion_fragments: [], fragments: [], wording_author_member_id: person, wording_revised_at: '2027-01-09T10:00:00Z', slots: [] }],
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
    const sent = JSON.parse(String(init?.body));
    bodies.push(sent);
    if (refusal) return refusal.clone();
    if (path === identityRecord) return json(200, (requisites = { ...requisites, ...sent }));
    if (path === fundRecord) return json(200, (fund = { ...fund, ...sent }));
    const open = path === '/api/identity/associations';
    if (open || path === `/api/identity/associations/${association}`) {
      card = { name: sent.association_name, edrpou: sent.edrpou, address: sent.association_address };
      if (open) position = null;
      return json(open ? 201 : 200, { id: association, ...card });
    }
    if (path === `${gov}/settings`) return json(200, { id: 's1', ...sent, next_number: 1, created_by_member_id: null, created_at: '2027-01-01T00:00:00Z' });
    return json(422, { status: 422, code: 'governance.roster_entry_invalid', errors: [{ pointer: '/position', detail: 'x' }] });
  }
  if (path === identityRecord) return json(200, requisites);
  if (path === fundRecord) return json(200, fund);
  if (path === '/api/identity/session') return json(200, { account_id: person, email: 'user-1@example.test', is_operator: admin, hosted });
  if (path === '/api/identity/memberships') {
    const items = position === undefined ? [] : [{ association_id: association, association_name: card.name, association_state: 'connected', board_member_id: position && person, position }];
    return json(200, { items, next_cursor: null });
  }
  if (path === `/api/identity/associations/${association}`) return json(200, { id: association, ...card, state: 'connected', head_full_name: null, connected_by_hand: false, history: [] });
  if (path.endsWith('/storage-connection')) return json(200, { connected: false, has_files: false, google_account_email: null, connected_by_member_id: null, connected_at: null, move: null, left_files: [], moved_from_account_email: null });
  if (path === `${gov}/board-members`) return json(200, { items: [member(person, 'Перша Особа', 'member'), member(auditor, 'Ревізор Тестовий', 'auditor')], next_cursor: null });
  if (path === `${gov}/protocols`) return json(200, { items: [{ id: protocolId, meeting_id: 'm1', meeting_date: '2027-01-12', state: 'draft', revision: 1, number: null, created_at: '2027-01-09T10:00:00Z', case_titles: [], agenda_subjects: ['Ліфт'] }], next_cursor: null });
  if (path === `${gov}/protocols/${protocolId}`) return json(200, protocol);
  if (path === `${gov}/documents`) return json(200, { items: [libraryDocument], next_cursor: null });
  if (path === `${gov}/documents/${documentId}`) return json(200, { ...libraryDocument, reading_available: true, reading: null, card_reading: null, superseded: false, versions: [{ id: documentId, previous_version_id: null, created_at: '2027-01-08T10:00:00Z' }] });
  if (path === `${gov}/decision-templates`) return json(200, { items: [] });
  if (path === `${gov}/history`) return json(200, { items: [], next_cursor: null });
  if (path === `${gov}/settings`) return json(200, { id: 's1', meeting_form: 'Засідання правління в очній формі', signers: 'Голова правління', register_start_number: 1, next_number: 1, created_by_member_id: person, created_at: '2027-01-01T00:00:00Z' });
  if (path === `${gov}/registry/protocols/${protocolId}`) {
    const facts = { present_member_ids: [], item_votes: [], has_handwritten_corrections: false, corrections_note: null, signed_scan: libraryDocument.file, entered_by_member_id: person, entered_at: '2027-01-13T10:00:00Z' };
    const association = { name: card.name, code: card.edrpou, address: card.address, phone: null, email: null, iban: null, bank: null };
    return json(200, { protocol_id: protocolId, number: 4, paper_number: 4, meeting_date: '2027-01-12', association, board: [], chair_member_id: person, items: [], documents: [], print_copy: { file: libraryDocument.file }, versions: [{ id: 'v1', reason: null, meeting_facts: facts }], poll_history: [] });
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
  card = { name: 'ОСББ «Липки»', edrpou: '12345678', address: 'вул. Тестова, 1' };
  bodies = [];
  requisites = { phone: null, email: null, iban: null, bank_name: null };
  fund = {
    has_managing_company: false,
    company_manages_fund: false,
    name: null,
    iban: null,
    bank_name: null,
    contribution_kopiyky: null,
    service_fee_kopiyky: null,
    agreement_signed_on: null,
    managing_company_name: null,
    managing_company_edrpou: null,
    contract_document_id: null,
    agreement_document_id: null,
    contract_id: null,
  };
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

  it('gives the board both, the ревізор neither, and the admin off the board everything but protocols and documents', () => {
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
  ['a signed protocol', `/registry/${protocolId}`, () => screen.findByRole('heading', { name: uk.registry.signed.title(4) }), [() => link(uk.registry.signed.newDecision), () => button(uk.signedCopy.correct)]],
  [
    'the settings',
    '/settings',
    () => screen.findByLabelText(uk.settings.meetingForm),
    [
      // Three of the tabs are hidden at a time: `hidden` looks inside them too.
      ...[uk.settings.title, uk.requisites.title, uk.fund.title].map((name) => () => within(screen.getByRole('form', { name, hidden: true })).queryByRole('button', { name: uk.settings.save, hidden: true })),
      () => (screen.getByLabelText(uk.settings.meetingForm).matches(':disabled') ? null : 'an open field')],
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
  ['the settings', '/settings?tab=protocols', uk.settings.meetingForm],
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
    await screen.findByLabelText(uk.settings.meetingForm);
    // Two bars only where the settings area holds more than the settings.
    expect(Boolean(screen.queryByRole('navigation', { name: uk.shell.settingsTabs }))).toBe(value);
    expect(Boolean(screen.queryByRole('tablist'))).toBe(!value);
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

  it('`/` offers the admin to open the association', async () => {
    admin = true;
    position = undefined;
    const router = open('/');
    expect(await screen.findByRole('heading', { name: uk.associationData.openTitle })).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/');
  });

  it('`/` sends anybody else without a membership to no-access', async () => {
    position = undefined;
    const router = open('/');
    await waitFor(() => expect(router.state.location.pathname).toBe('/no-access'));
  });
});

const data = uk.associationData;
const dataForm = async () => within(await screen.findByRole('form', { name: data.title }));
const field = (form: ReturnType<typeof within>, name: string) => form.getByLabelText(name);
const typeIn = (form: ReturnType<typeof within>, name: string, value: string) => fireEvent.change(field(form, name), { target: { value } });
const problem = (status: number, code?: string, pointers: string[] = []) =>
  json(status, { status, ...(code ? { code } : {}), detail: 'server text', errors: pointers.map((pointer) => ({ pointer, detail: 'server text' })) });
const broken = ['/association_name', '/edrpou', '/association_address'];
const messages = () => broken.map((p) => uk.applications.filing.fieldErrors[p.slice(1)]!);

describe('the first run', () => {
  beforeEach(() => {
    admin = true;
    position = undefined;
  });

  const submit = async () => {
    const router = open('/');
    const form = within(await screen.findByRole('form', { name: data.openTitle }));
    typeIn(form, data.name, 'ОСББ «Нове»');
    typeIn(form, data.edrpou, '87654321');
    typeIn(form, data.address, 'вул. Нова, 2');
    const element = screen.getByRole('form', { name: data.openTitle });
    fireEvent.click(form.getByRole('button', { name: data.open }));
    return { router, form, element };
  };

  it('asks for the three values only, lets one sign out, opens and lands in the settings', async () => {
    const { router, form, element } = await submit();
    expect(starsIn(element)).toBe(3);
    expect(within(element).getByText(uk.requiredNote)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: uk.shell.signOut })).toBeInTheDocument();
    expect(form.getAllByRole('textbox')).toHaveLength(3);
    await waitFor(() => expect(router.state.location.pathname).toBe(at('/settings')));
    expect(await screen.findByRole('heading', { level: 1, name: uk.nav.settings })).toBeInTheDocument();
    expect(field(await dataForm(), data.name)).toHaveValue('ОСББ «Нове»');
    expect(calls).toContain('POST /api/identity/associations');
    expect(bodies).toEqual([{ association_name: 'ОСББ «Нове»', edrpou: '87654321', association_address: 'вул. Нова, 2' }]);
  });

  it('leads into the association somebody opened meanwhile', async () => {
    refusal = problem(409, 'identity.association_already_connected');
    const { router } = await submit();
    position = null;
    await waitFor(() => expect(router.state.location.pathname).toBe(at('/protocols')));
  });

  it.each([undefined, 'identity.application_invalid'])('puts a 422 (code %s) at the fields', async (code) => {
    refusal = problem(422, code, broken);
    await submit();
    for (const message of messages()) expect(await screen.findByText(message)).toBeInTheDocument();
    expect(screen.queryByText('server text')).toBeNull();
  });

  it.each([
    [403, 'identity.not_operator', '/no-access'],
    [401, 'identity.session_required', '/sign-in'],
  ])('leaves the page on %s', async (status, code, path) => {
    refusal = problem(status, code);
    const { router } = await submit();
    await waitFor(() => expect(router.state.location.pathname).toBe(path));
  });

  it('keeps the typed values when the request does not get through', async () => {
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      if (init?.method === 'POST') throw new TypeError('network');
      return fakeApi(input, init);
    }));
    const { form } = await submit();
    expect(await screen.findByText(data.openFailed)).toBeInTheDocument();
    expect(field(form, data.name)).toHaveValue('ОСББ «Нове»');
  });
});

describe('the settings of a self-hosted installation', () => {
  const save = async () => {
    const form = await dataForm();
    await waitFor(() => expect(form.getByRole('button', { name: data.save })).toBeEnabled());
    fireEvent.click(form.getByRole('button', { name: data.save }));
    return form;
  };

  const tab = (name: keyof typeof uk.settingsTabs) => screen.getByRole('tab', { name: uk.settingsTabs[name] });
  const selected = () => screen.getAllByRole('tab').filter((x) => x.getAttribute('aria-selected') === 'true').map((x) => x.textContent);
  // Radix selects on the press, not on the click.
  const choose = (name: keyof typeof uk.settingsTabs) => fireEvent.mouseDown(tab(name), { button: 0 });
  const headings = () => screen.queryAllByRole('heading', { level: 2 }).map((h) => h.textContent);

  it('has one h1 and five tabs, the first one open and with no second bar', async () => {
    const router = open(at('/settings'));
    await dataForm();
    expect(screen.queryByRole('navigation', { name: uk.shell.settingsTabs })).toBeNull();
    expect(screen.getAllByRole('tab').map((x) => x.textContent)).toEqual(Object.values(uk.settingsTabs));
    expect(selected()).toEqual([uk.settingsTabs.association]);
    expect(screen.getAllByRole('heading', { level: 1 }).map((h) => h.textContent)).toEqual([uk.nav.settings]);
    expect(headings()).toEqual([uk.associationData.title, uk.requisites.title]);
    expect(screen.getAllByRole('tabpanel')).toHaveLength(1);
    expect(router.state.location.search).toEqual({});
  });

  it.each([
    ['company', () => screen.findByRole('form', { name: uk.fund.title }), []],
    ['protocols', () => screen.findByRole('form', { name: uk.settings.title }), [uk.decisionTemplates.title]],
    ['storage', () => screen.findByText(uk.storage.lineNotConnected), []],
    ['history', () => screen.findByText(uk.history.empty), [uk.history.title]],
  ] as const)('opens the tab of the address: %s', async (name, content, titles) => {
    open(at(`/settings?tab=${name}`));
    await content();
    expect(selected()).toEqual([uk.settingsTabs[name]]);
    expect(screen.getByRole('tabpanel', { name: uk.settingsTabs[name] })).toBeVisible();
    expect(screen.queryByRole('form', { name: data.title })).toBeNull();
    expect(headings()).toEqual(titles);
  });

  it('reads the history only when its tab is open, and again on every return', async () => {
    const reads = () => calls.filter((c) => c === `GET ${gov}/history`).length;
    open(at('/settings'));
    await dataForm();
    expect(reads()).toBe(0);
    choose('history');
    await screen.findByText(uk.history.empty);
    expect(reads()).toBe(1);
    choose('company');
    await screen.findByRole('form', { name: uk.fund.title });
    choose('history');
    await waitFor(() => expect(reads()).toBe(2));
  });

  it('takes an unknown tab for the first one', async () => {
    open(at('/settings?tab=money'));
    await dataForm();
    expect(selected()).toEqual([uk.settingsTabs.association]);
  });

  it('keeps the tab in the address, goes back with the browser and keeps what was typed', async () => {
    const router = open(at('/settings'));
    typeIn(await dataForm(), data.name, 'Не збережено');
    choose('company');
    await waitFor(() => expect(router.state.location.search).toEqual({ tab: 'company' }));
    expect(router.state.location.pathname).toBe(at('/settings'));
    // Hidden from a screen reader too, not only from sight.
    expect(screen.queryByRole('form', { name: data.title })).toBeNull();
    typeIn(within(await screen.findByRole('form', { name: uk.fund.title })), uk.fund.name, 'Теж не збережено');
    router.history.back();
    await waitFor(() => expect(selected()).toEqual([uk.settingsTabs.association]));
    expect(router.state.location.search).toEqual({});
    expect(field(await dataForm(), data.name)).toHaveValue('Не збережено');
    choose('company');
    expect(await screen.findByDisplayValue('Теж не збережено')).toBeVisible();
  });

  it('stays on the tab the browser went back to when the other one is focused', async () => {
    const router = open(at('/settings'));
    await dataForm();
    choose('company');
    await waitFor(() => expect(router.state.location.search).toEqual({ tab: 'company' }));
    router.history.back();
    await waitFor(() => expect(selected()).toEqual([uk.settingsTabs.association]));
    // What the browser does on a return to the window: the focus is still on the tab pressed last.
    fireEvent.focus(tab('company'));
    await expect(waitFor(() => expect(router.state.location.search).toEqual({ tab: 'company' }), { timeout: 300 })).rejects.toThrow();
    expect(selected()).toEqual([uk.settingsTabs.association]);
  });

  it('moves between the tabs with the arrow keys', async () => {
    const router = open(at('/settings'));
    await dataForm();
    tab('association').focus();
    fireEvent.keyDown(tab('association'), { key: 'ArrowRight' });
    await waitFor(() => expect(tab('company')).toHaveFocus());
    expect(router.state.location.search).toEqual({});
    fireEvent.keyDown(tab('company'), { key: 'Enter' });
    await waitFor(() => expect(router.state.location.search).toEqual({ tab: 'company' }));
  });

  it('corrects the data, says so and renames the association in the header', async () => {
    open(at('/settings'));
    typeIn(await dataForm(), data.name, 'ОСББ «Виправлене»');
    const form = await save();
    expect(await form.findByText(data.saved)).toBeInTheDocument();
    expect(await screen.findByText('ОСББ «Виправлене»', { selector: 'header p' })).toBeInTheDocument();
    expect(bodies[0]).toEqual({ association_name: 'ОСББ «Виправлене»', edrpou: '12345678', association_address: 'вул. Тестова, 1' });
  });

  it('shows empty fields for what the card does not have', async () => {
    card = { name: 'ОСББ «Липки»', edrpou: null, address: null };
    open(at('/settings'));
    const form = await dataForm();
    expect(field(form, data.edrpou)).toHaveValue('');
    expect(field(form, data.address)).toHaveValue('');
  });

  it('gives the ревізор the same fields off and no button', async () => {
    position = 'auditor';
    open(at('/settings'));
    const form = await dataForm();
    for (const name of [data.name, data.edrpou, data.address]) expect(field(form, name)).toBeDisabled();
    expect(form.queryByRole('button')).toBeNull();
  });

  it.each([
    ['board_only', () => problem(403, 'identity.board_only'), [uk.association.boardOnly]],
    ['a taken code', () => problem(409, 'identity.association_already_connected'), [data.edrpouTaken]],
    ['a 422', () => problem(422, undefined, broken), messages()],
    ['a disabled association', () => problem(403, 'identity.association_disabled'), [uk.association.disabled('server text')]],
  ])('words the refusal of a save: %s', async (_, answer, texts) => {
    refusal = answer();
    open(at('/settings'));
    await save();
    for (const text of texts) expect(await screen.findByText(text)).toBeInTheDocument();
  });

  it('leaves for sign-in on a 401', async () => {
    refusal = problem(401, 'identity.session_required');
    const router = open(at('/settings'));
    await save();
    await waitFor(() => expect(router.state.location.pathname).toBe('/sign-in'));
  });

  it('lets the admin off the board save the protocol settings', async () => {
    admin = true;
    position = null;
    open(at('/settings?tab=protocols'));
    const form = within(await screen.findByRole('form', { name: uk.settings.title }));
    await waitFor(() => expect(form.getByLabelText(uk.settings.meetingForm)).toBeEnabled());
    fireEvent.click(form.getByRole('button', { name: uk.settings.save }));
    expect(await form.findByText(uk.settings.saved)).toBeInTheDocument();
  });

  it('leads from the refusal of a new protocol to the tab of its settings', async () => {
    refusal = problem(409, 'governance.settings_missing', ['/meeting_form']);
    open(at('/protocols'));
    fireEvent.click(await screen.findByRole('button', { name: uk.protocols.new }));
    fireEvent.change(screen.getByLabelText(uk.protocols.dialog.date), { target: { value: '2027-01-13' } });
    const create = within(screen.getByRole('dialog')).getByRole('button', { name: uk.protocols.dialog.submit });
    await waitFor(() => expect(create).toBeEnabled()); // the check of the date
    fireEvent.click(create);
    expect(await screen.findByRole('link', { name: uk.protocols.dialog.settingsLink })).toHaveAttribute('href', at('/settings?tab=protocols'));
  });

  it('is only the protocol settings on a hosted installation', async () => {
    hosted = true;
    // The tab of the history does not exist there, so its address reads nothing.
    open(at('/settings?tab=history'));
    await screen.findByLabelText(uk.settings.meetingForm);
    expect(calls.filter((c) => c.endsWith('/history'))).toEqual([]);
    expect(screen.getByRole('heading', { level: 1, name: uk.settings.title })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: uk.settings.title })).toBeInTheDocument();
    expect(screen.getByText(uk.settings.intro)).toBeInTheDocument();
    expect(screen.getAllByRole('heading', { level: 2 }).map((h) => h.textContent)).toEqual([uk.decisionTemplates.title]);
    expect(screen.queryByRole('tablist')).toBeNull();
    expect(screen.queryByRole('form', { name: data.title })).toBeNull();
    // The storage is read by the layout's notice of a move only (AC-62); nothing of the other settings.
    expect(calls.filter((c) => /identity\/associations\//.test(c) && !c.endsWith('/storage-connection'))).toEqual([]);
  });
});

describe('the requisites and the fund in the settings', () => {
  const r = uk.requisites;
  const f = uk.fund;
  const formOf = async (name: string) => within(await screen.findByRole('form', { name }));
  const save = (form: ReturnType<typeof within>) => fireEvent.click(form.getByRole('button', { name: uk.settings.save }));
  const groupOf = (form: ReturnType<typeof within>, name: string) => within(form.getByRole('group', { name }));
  const openFund = async () => {
    open(at('/settings?tab=company'));
    return formOf(f.title);
  };
  const flag = (form: ReturnType<typeof within>, name: string) => form.getByRole('checkbox', { name });
  const stored = {
    has_managing_company: true,
    company_manages_fund: true,
    name: 'Фонд «Тест»',
    iban: 'UA983000000000000000000000001',
    bank_name: 'Тестовий банк',
    contribution_kopiyky: 750,
    service_fee_kopiyky: 123450000,
    agreement_signed_on: '2027-01-12',
    managing_company_name: 'ТОВ «Тестова компанія»',
    managing_company_edrpou: '12345678',
    contract_document_id: documentId,
    agreement_document_id: null,
  };

  it('saves the requisites as typed, blank ones as null, and shows what the server made of them', async () => {
    requisites = { phone: null, email: 'old@example.test', iban: null, bank_name: null };
    open(at('/settings'));
    const form = await formOf(r.title);
    typeIn(form, r.phone, '0000000000');
    typeIn(form, r.email, '');
    save(form);
    expect(await form.findByText(r.saved)).toBeInTheDocument();
    expect(bodies[0]).toEqual({ phone: '0000000000', email: null, iban: null, bank_name: null });
  });

  it('saves the fund with the money in kopiyky', async () => {
    const form = await openFund();
    typeIn(form, f.name, stored.name);
    typeIn(form, f.iban, stored.iban);
    typeIn(form, f.bank, stored.bank_name);
    typeIn(form, f.contribution, '7,5');
    fireEvent.click(flag(form, f.hasCompany));
    fireEvent.click(flag(form, f.companyManagesFund));
    typeIn(form, f.companyName, stored.managing_company_name);
    typeIn(form, f.edrpou, stored.managing_company_edrpou);
    typeIn(form, f.signedOn, stored.agreement_signed_on);
    typeIn(form, f.serviceFee, '1 234 500');
    fireEvent.click(groupOf(form, f.contractDocument).getByRole('button', { name: f.pick }));
    fireEvent.click(await within(screen.getByRole('dialog')).findByRole('button', { name: /Кошторис № 14/ }));
    expect(screen.queryByRole('dialog')).toBeNull();
    expect(await form.findByRole('link', { name: 'Кошторис № 14' })).toHaveAttribute('href', at(`/documents/${documentId}`));
    save(form);
    expect(await form.findByText(f.saved)).toBeInTheDocument();
    expect(bodies).toEqual([stored]);
    // The answer replaces the typed text.
    expect(field(form, f.contribution)).toHaveValue('7,50');
  });

  it('sends null for what was cleared or removed', async () => {
    fund = { ...stored, contract_id: 'c1' };
    const form = await openFund();
    fireEvent.click(groupOf(form, f.contractDocument).getByRole('button', { name: f.remove }));
    for (const name of [f.name, f.contribution, f.signedOn, f.serviceFee]) typeIn(form, name, '');
    save(form);
    expect(await form.findByText(f.saved)).toBeInTheDocument();
    expect(bodies[0]).toEqual({ ...stored, name: null, contribution_kopiyky: null, agreement_signed_on: null, service_fee_kopiyky: null, contract_document_id: null });
  });

  it('sends nothing while a sum is not an amount or a date is partly typed', async () => {
    fund = { ...fund, has_managing_company: true, company_manages_fund: true };
    const form = await openFund();
    typeIn(form, f.contribution, '7,555');
    typeIn(form, f.serviceFee, 'тисяча');
    Object.defineProperty(field(form, f.signedOn), 'validity', { value: { badInput: true } });
    save(form);
    expect(await form.findByText(f.fieldErrors.contribution_kopiyky)).toBeInTheDocument();
    expect(form.getByText(f.fieldErrors.service_fee_kopiyky)).toBeInTheDocument();
    expect(form.getByText(uk.partialDate)).toBeInTheDocument();
    expect(bodies).toEqual([]);
  });

  it.each([
    [r.title, r.iban, r.fieldErrors, 'identity.application_invalid'],
    [f.title, f.iban, f.fieldErrors, undefined],
  ] as const)('keeps the typed values of «%s» after a 422 and words every field', async (title, label, texts, code) => {
    refusal = problem(422, code, Object.keys(texts).map((name) => `/${name}`));
    fund = { ...fund, has_managing_company: true, company_manages_fund: true };
    open(at(`/settings${title === f.title ? '?tab=company' : ''}`));
    const form = await formOf(title);
    typeIn(form, label, 'UA00');
    save(form);
    for (const text of Object.values(texts)) expect((await form.findAllByText(text)).length).toBeGreaterThan(0);
    expect(field(form, label)).toHaveValue('UA00');
    expect(screen.queryByText('server text')).toBeNull();
  });

  it('says so when a stored document cannot be read', async () => {
    fund = { ...fund, has_managing_company: true, company_manages_fund: true, agreement_document_id: '00000000-0000-7000-8000-00000000d999' };
    const form = await openFund();
    expect(await groupOf(form, f.agreementDocument).findByText(f.unreadableDocument)).toBeInTheDocument();
  });

  const companyFields = [f.companyName, f.edrpou];
  const fundFields = [f.signedOn, f.serviceFee];
  const always = [f.name, f.iban, f.bank, f.contribution];
  const nothing = { has_managing_company: false, company_manages_fund: false, name: null, iban: null, bank_name: null, contribution_kopiyky: null, service_fee_kopiyky: null, agreement_signed_on: null, managing_company_name: null, managing_company_edrpou: null, contract_document_id: null, agreement_document_id: null };
  const sent = async (form: ReturnType<typeof within>) => {
    const before = bodies.length;
    await waitFor(() => expect(form.getByRole('button', { name: uk.settings.save })).toBeEnabled());
    save(form);
    await waitFor(() => expect(bodies).toHaveLength(before + 1));
    return bodies[before];
  };
  const shown = (form: ReturnType<typeof within>, names: string[]) => names.map((name) => form.queryByLabelText(name) !== null);
  const dialog = () => screen.queryByRole('dialog');

  it('shows and sends only what each flag allows', async () => {
    const form = await openFund();
    expect(shown(form, always)).toEqual([true, true, true, true]);
    expect(shown(form, [...companyFields, ...fundFields])).toEqual([false, false, false, false]);
    expect(form.queryByRole('group', { name: f.contractDocument })).toBeNull();
    expect(form.queryByRole('checkbox', { name: f.companyManagesFund })).toBeNull();
    expect(await sent(form)).toEqual(nothing);

    fireEvent.click(flag(form, f.hasCompany));
    expect(shown(form, [...companyFields, ...fundFields])).toEqual([true, true, false, false]);
    expect(form.getByRole('group', { name: f.contractDocument })).toBeInTheDocument();
    expect(form.queryByRole('group', { name: f.agreementDocument })).toBeNull();
    typeIn(form, f.companyName, stored.managing_company_name);
    expect(await sent(form)).toEqual({ ...nothing, has_managing_company: true, managing_company_name: stored.managing_company_name });

    fireEvent.click(flag(form, f.companyManagesFund));
    expect(shown(form, fundFields)).toEqual([true, true]);
    expect(form.getByRole('group', { name: f.agreementDocument })).toBeInTheDocument();
    typeIn(form, f.signedOn, stored.agreement_signed_on);
    typeIn(form, f.serviceFee, '10');
    expect(await sent(form)).toEqual({ ...nothing, has_managing_company: true, company_manages_fund: true, managing_company_name: stored.managing_company_name, agreement_signed_on: stored.agreement_signed_on, service_fee_kopiyky: 1000 });
  });

  it('sends a fee of 0 for the server to refuse, not as no fee', async () => {
    fund = { ...fund, has_managing_company: true, company_manages_fund: true };
    const form = await openFund();
    typeIn(form, f.serviceFee, '0');
    expect(await sent(form)).toMatchObject({ service_fee_kopiyky: 0 });
  });

  it('switches a part with nothing in it off at once', async () => {
    fund = { ...fund, has_managing_company: true, company_manages_fund: true };
    const form = await openFund();
    fireEvent.click(flag(form, f.companyManagesFund));
    fireEvent.click(flag(form, f.hasCompany));
    expect(dialog()).toBeNull();
    expect(flag(form, f.hasCompany)).not.toBeChecked();
  });

  it('lets a flag ticked and unticked again follow the next read', async () => {
    const router = open(at('/settings?tab=company'));
    const form = await formOf(f.title);
    await waitFor(() => expect(flag(form, f.hasCompany)).toBeEnabled());
    fireEvent.click(flag(form, f.hasCompany));
    fireEvent.click(flag(form, f.hasCompany));
    // Somebody else saves a company meanwhile.
    fund = { ...stored, contract_id: 'c1' };
    await router.options.context.queryClient.refetchQueries();
    await waitFor(() => expect(flag(form, f.hasCompany)).toBeChecked());
    expect(field(form, f.companyName)).toHaveValue(stored.managing_company_name);
    expect(await sent(form)).toEqual(stored);
  });

  it('keeps a value typed back to the old one while the save is in flight', async () => {
    requisites = { phone: null, email: 'old@example.test', iban: null, bank_name: null };
    let answer = () => {};
    const held = new Promise<void>((resolve) => (answer = resolve));
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      if (init?.method === 'PUT') await held;
      return fakeApi(input, init);
    }));
    open(at('/settings'));
    const form = await formOf(r.title);
    typeIn(form, r.email, 'new@example.test');
    save(form);
    await waitFor(() => expect(form.getByRole('button', { name: uk.settings.save })).toBeDisabled());
    typeIn(form, r.email, 'old@example.test');
    answer();
    expect(await form.findByText(r.saved)).toBeInTheDocument();
    expect(field(form, r.email)).toHaveValue('old@example.test');
  });

  // Somebody else's save, as the next read brings it.
  const foreign = async (router: ReturnType<typeof open>, change: () => void) => {
    change();
    await router.options.context.queryClient.refetchQueries();
  };

  it('forgets what was typed under a flag switched off after a question', async () => {
    const router = open(at('/settings?tab=company'));
    const form = await formOf(f.title);
    await waitFor(() => expect(flag(form, f.hasCompany)).toBeEnabled());
    fireEvent.click(flag(form, f.hasCompany));
    typeIn(form, f.companyName, 'ТОВ «Чернетка»');
    fireEvent.click(flag(form, f.hasCompany));
    fireEvent.click(within(dialog()!).getByRole('button', { name: f.off }));
    await foreign(router, () => (fund = { ...stored, contract_id: 'c1' }));
    await waitFor(() => expect(field(form, f.companyName)).toHaveValue(stored.managing_company_name));
    expect(await sent(form)).toEqual(stored);
  });

  it('forgets the fund flag when the company is switched off without a question', async () => {
    const router = open(at('/settings?tab=company'));
    const form = await formOf(f.title);
    await waitFor(() => expect(flag(form, f.hasCompany)).toBeEnabled());
    fireEvent.click(flag(form, f.hasCompany));
    fireEvent.click(flag(form, f.companyManagesFund));
    fireEvent.click(flag(form, f.hasCompany));
    expect(dialog()).toBeNull();
    await foreign(router, () => (fund = { ...fund, has_managing_company: true, managing_company_name: stored.managing_company_name }));
    await waitFor(() => expect(flag(form, f.hasCompany)).toBeChecked());
    expect(flag(form, f.companyManagesFund)).not.toBeChecked();
    expect(await sent(form)).toMatchObject({ company_manages_fund: false });
  });

  it('takes a fee of only spaces for nothing to ask about', async () => {
    fund = { ...fund, has_managing_company: true, company_manages_fund: true };
    const form = await openFund();
    typeIn(form, f.serviceFee, '  ');
    fireEvent.click(flag(form, f.companyManagesFund));
    expect(dialog()).toBeNull();
    expect(flag(form, f.companyManagesFund)).not.toBeChecked();
  });

  it('lets a value typed back during a save that fails follow the next read', async () => {
    requisites = { phone: null, email: 'old@example.test', iban: null, bank_name: null };
    let answer = () => {};
    const held = new Promise<void>((resolve) => (answer = resolve));
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      if (init?.method === 'PUT') await held;
      return fakeApi(input, init);
    }));
    refusal = problem(500);
    const router = open(at('/settings'));
    const form = await formOf(r.title);
    typeIn(form, r.email, 'new@example.test');
    save(form);
    await waitFor(() => expect(form.getByRole('button', { name: uk.settings.save })).toBeDisabled());
    typeIn(form, r.email, 'old@example.test');
    answer();
    expect(await form.findByText(r.failed)).toBeInTheDocument();
    await foreign(router, () => (requisites = { ...requisites, email: 'foreign@example.test' }));
    await waitFor(() => expect(field(form, r.email)).toHaveValue('foreign@example.test'));
  });

  it('asks before clearing the fund part, keeps everything on cancel and until the save', async () => {
    fund = { ...stored, contract_id: 'c1' };
    const form = await openFund();
    const fee = (field(form, f.serviceFee) as HTMLInputElement).value;
    fireEvent.click(flag(form, f.companyManagesFund));
    expect(screen.getByRole('dialog', { name: f.offFundTitle })).toHaveAccessibleDescription(`${f.offCleared([f.signedOn, f.serviceFee].join(', '))} ${f.offFeeRecord}`);
    fireEvent.click(within(dialog()!).getByRole('button', { name: uk.protocolPage.cancel }));
    expect(dialog()).toBeNull();
    expect(flag(form, f.companyManagesFund)).toBeChecked();
    await waitFor(() => expect(flag(form, f.companyManagesFund)).toHaveFocus());

    fireEvent.click(flag(form, f.companyManagesFund));
    fireEvent.click(within(dialog()!).getByRole('button', { name: f.off }));
    expect(shown(form, fundFields)).toEqual([false, false]);
    expect(bodies).toEqual([]);
    fireEvent.click(flag(form, f.companyManagesFund));
    expect(field(form, f.signedOn)).toHaveValue(stored.agreement_signed_on);
    expect(field(form, f.serviceFee)).toHaveValue(fee);
  });

  it('clears everything of the company for good, unreadable hidden text included', async () => {
    fund = { ...stored, contract_id: 'c1' };
    const form = await openFund();
    typeIn(form, f.serviceFee, 'тисяча');
    fireEvent.click(flag(form, f.hasCompany));
    expect(screen.getByRole('dialog', { name: f.offCompanyTitle })).toHaveAccessibleDescription(
      `${f.offCleared([f.companyName, f.edrpou, f.contractDocument, f.signedOn, f.serviceFee].join(', '))} ${f.offFeeRecord} ${f.offFiles}`,
    );
    fireEvent.click(within(dialog()!).getByRole('button', { name: f.off }));
    const { name, iban, bank_name, contribution_kopiyky } = stored;
    expect(await sent(form)).toEqual({ ...nothing, name, iban, bank_name, contribution_kopiyky });
    expect(await form.findByText(f.saved)).toBeInTheDocument();
    fireEvent.click(flag(form, f.hasCompany));
    expect(field(form, f.companyName)).toHaveValue('');
    expect(flag(form, f.companyManagesFund)).not.toBeChecked();
    expect(dialog()).toBeNull();
  });

  it('asks about a value only typed, and says nothing of a record that does not exist', async () => {
    fund = { ...fund, has_managing_company: true };
    const form = await openFund();
    typeIn(form, f.edrpou, '12345678');
    fireEvent.click(flag(form, f.hasCompany));
    expect(screen.getByRole('dialog')).toHaveAccessibleDescription(f.offCleared(f.edrpou));
  });

  it('words a refusal of a flag', async () => {
    fund = { ...fund, has_managing_company: true };
    refusal = problem(422, undefined, ['/company_manages_fund']);
    const form = await openFund();
    save(form);
    expect(await form.findByText(f.fieldErrors.company_manages_fund)).toBeInTheDocument();
  });

  it('gives the ревізор the flags off', async () => {
    position = 'auditor';
    fund = { ...stored, contract_id: 'c1' };
    const form = await openFund();
    for (const name of [f.hasCompany, f.companyManagesFund]) expect(flag(form, name)).toBeDisabled();
    await waitFor(() => expect(note().length).toBeGreaterThan(0));
    const element = screen.getByRole('form', { name: f.title });
    expect(element.querySelector('[aria-required]')).toBeNull();
    expect(starsIn(element)).toBe(0);
  });

  const marked = (form: ReturnType<typeof within>, names: string[]) => names.map((name) => form.getByLabelText(name).getAttribute('aria-required') === 'true');

  it.each([
    [data.title, '/settings', [data.name, data.edrpou, data.address]],
    [uk.settings.title, '/settings?tab=protocols', [uk.settings.meetingForm, uk.settings.signers, uk.settings.registerStart]],
  ])('marks the required fields of «%s» for the board and nothing for the ревізор', async (title, path, names) => {
    open(at(path));
    const element = await screen.findByRole('form', { name: title });
    const form = within(element);
    await waitFor(() => expect(marked(form, names)).toEqual(names.map(() => true)));
    expect(starsIn(element)).toBe(names.length);
    expect(form.getByText(uk.requiredNote)).toBeInTheDocument();
    cleanup();
    position = 'auditor';
    open(at(path));
    const read = within(await screen.findByRole('form', { name: title }));
    await waitFor(() => expect(read.getByLabelText(names[0]!)).toBeDisabled());
    expect(marked(read, names)).toEqual(names.map(() => false));
    expect(starsIn(screen.getByRole('form', { name: title }))).toBe(0);
    expect(read.queryByText(uk.requiredNote)).toBeNull();
  });

  it('marks nothing among the requisites', async () => {
    open(at('/settings'));
    const element = await screen.findByRole('form', { name: r.title });
    await waitFor(() => expect(within(element).getByRole('button', { name: uk.settings.save })).toBeEnabled());
    expect(element.querySelector('[aria-required]')).toBeNull();
    expect(within(element).queryByText(uk.requiredNote)).toBeNull();
  });

  it('marks the company name, and the date and fee each once the other is entered', async () => {
    const form = await openFund();
    await waitFor(() => expect(flag(form, f.hasCompany)).toBeEnabled());
    expect(form.queryByText(uk.requiredNote)).toBeNull();
    fireEvent.click(flag(form, f.hasCompany));
    expect(marked(form, [f.companyName, f.edrpou])).toEqual([true, false]);
    expect(form.getByText(uk.requiredNote)).toBeInTheDocument();
    fireEvent.click(flag(form, f.companyManagesFund));
    expect(marked(form, fundFields)).toEqual([false, false]);
    // Only spaces are not a fee.
    typeIn(form, f.serviceFee, '  ');
    expect(marked(form, fundFields)).toEqual([false, false]);
    typeIn(form, f.serviceFee, '10');
    expect(marked(form, fundFields)).toEqual([true, false]);
    typeIn(form, f.signedOn, stored.agreement_signed_on);
    expect(marked(form, fundFields)).toEqual([true, true]);
    typeIn(form, f.serviceFee, '');
    expect(marked(form, fundFields)).toEqual([false, true]);
    typeIn(form, f.signedOn, '');
    expect(marked(form, fundFields)).toEqual([false, false]);
    fireEvent.click(flag(form, f.hasCompany));
    expect(form.queryByText(uk.requiredNote)).toBeNull();
  });

  it('shows neither on a hosted installation and reads neither', async () => {
    hosted = true;
    open(at('/settings'));
    await screen.findByLabelText(uk.settings.meetingForm);
    expect(screen.queryByRole('form', { name: r.title })).toBeNull();
    expect(screen.queryByRole('form', { name: f.title })).toBeNull();
    expect(calls.filter((c) => /requisites|fund/.test(c))).toEqual([]);
  });
});
