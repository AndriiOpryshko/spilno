import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRootRoute, createRoute, createRouter, Outlet, RouterProvider } from '@tanstack/react-router';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { getAddDecisionSlotUrl, getDownloadFileUrl, getGetProtocolUrl } from '@/api/gen/endpoints/governance/governance';
import type { BoardMember, DecisionSlot, Protocol } from '@/api/gen/model';
import { formatDate, uk } from '@/i18n/uk';

import { DraftView } from './draft-view';

const associationId = '00000000-0000-7000-8000-000000000002';
const protocolId = '00000000-0000-7000-8000-00000000a001';
const itemId = '00000000-0000-7000-8000-00000000a101';
const bareItemId = '00000000-0000-7000-8000-00000000a102';
const memberId = '00000000-0000-7000-8000-00000000b001';
const fileId = '00000000-0000-7000-8000-000000000701';

const slot: DecisionSlot = {
  id: 's1',
  kind: 'counterparty',
  status: 'unconfirmed',
  values: [
    {
      id: 'v1',
      origin: 'human',
      amount_kopiyky: null,
      currency: null,
      text_value: 'ТОВ Тест Покрівля',
      date_value: null,
      date_end_value: null,
      person_member_id: null,
      source_document_id: null,
      source_fragment: null,
      assistant_turn_id: null,
      author_member_id: memberId,
      created_at: '2026-12-01T10:00:00Z',
    },
  ],
};
const item = { case_id: null, wording_author_member_id: null, wording_revised_at: '2026-12-01T10:00:00Z' };
const base: Protocol = {
  id: protocolId,
  meeting: { id: 'm1', held_at: '2026-11-05T16:00:00Z', meeting_date: '2026-11-05', chair_board_member_id: memberId },
  state: 'draft',
  revision: 7,
  number: null,
  copied_from_protocol_id: null,
  created_by_member_id: memberId,
  created_at: '2026-12-01T10:00:00Z',
  roster_in_force: [{ id: memberId, full_name: 'Тестовий Голова Правління' } as BoardMember],
  agenda_items: [
    { ...item, id: bareItemId, position: 2, subject: 'Друге питання', fragments: [], slots: [] },
    { ...item, id: itemId, position: 1, subject: 'Про покрівлю', fragments: [{ text: 'Затвердити договір з ' }, { slot: 's1' }], slots: [slot] },
  ],
  documents: [{ id: 'd1', case_id: 'c1', file: { id: fileId, original_name: 'rakhunok.pdf' } }] as Protocol['documents'],
  poll_rounds: [],
  print_copies: [],
  transitions: [],
};

let protocol: Protocol;
let failure: Response | undefined;
let calls: string[];

const json = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': status >= 400 ? 'application/problem+json' : 'application/json' } });
const problem = (status: number, code: string) => json(status, { type: 'about:blank', title: 'SERVER TITLE', status, code, detail: 'SERVER DETAIL' });

function fakeApi(input: RequestInfo | URL, init?: RequestInit) {
  const path = new URL(String(input), 'http://localhost').pathname;
  calls.push(`${init?.method ?? 'GET'} ${path}`);
  if (path.endsWith('/identity/memberships')) return Promise.resolve(json(200, { items: [], next_cursor: null }));
  if (init?.method === 'POST' && path === getAddDecisionSlotUrl(associationId, protocolId, itemId)) return Promise.resolve(json(201, {}));
  if (path === getGetProtocolUrl(associationId, protocolId)) return Promise.resolve(failure?.clone() ?? json(200, protocol));
  return Promise.resolve(json(404, {}));
}

function open() {
  const root = createRootRoute({ component: Outlet });
  const at = (path: string, component: () => React.ReactNode) => createRoute({ getParentRoute: () => root, path, component });
  const router = createRouter({
    routeTree: root.addChildren([
      at('/', () => <DraftView associationId={associationId} protocolId={protocolId} />),
      at('/sign-in', () => <p>сторінка входу</p>),
      at('/no-access', () => <p>сторінка без доступу</p>),
    ]),
    history: createMemoryHistory({ initialEntries: ['/'] }),
  });
  render(
    <QueryClientProvider client={new QueryClient()}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
  return router;
}
const loaded = () => screen.findByRole('heading', { level: 1, name: uk.draft.title });

beforeEach(() => {
  protocol = base;
  failure = undefined;
  calls = [];
  vi.stubGlobal('fetch', vi.fn(fakeApi));
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe('the draft page (B6)', () => {
  it('shows state, missing number, meeting date, chair, roster and documents', async () => {
    open();
    await loaded();
    expect(screen.getByText(uk.protocol.state.draft)).toBeInTheDocument();
    expect(screen.getByText(uk.draft.noNumber)).toBeInTheDocument();
    expect(screen.getByText(formatDate('2026-11-05'))).toBeInTheDocument();
    expect(screen.getByRole('group', { name: uk.draft.chair })).toHaveTextContent('Тестовий Голова Правління');
    expect(within(screen.getByRole('list', { name: uk.draft.board })).getByText('Тестовий Голова Правління')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: uk.draft.download('rakhunok.pdf') })).toHaveAttribute('href', getDownloadFileUrl(associationId, fileId));
  });

  it('shows the number, and says when there is no chair, board, agenda or document', async () => {
    protocol = { ...base, number: 14, meeting: { ...base.meeting, chair_board_member_id: null }, roster_in_force: [], agenda_items: [], documents: [] };
    open();
    await loaded();
    expect(screen.getByText(uk.draft.number(14))).toBeInTheDocument();
    expect(screen.getByRole('group', { name: uk.draft.chair })).toHaveTextContent(uk.draft.noChair);
    for (const text of [uk.draft.boardEmpty, uk.draft.agendaEmpty, uk.draft.noDocuments]) expect(screen.getByText(text)).toBeInTheDocument();
  });

  it('lists the items by position with their wording; an item without one says so', async () => {
    open();
    await loaded();
    const [first, second] = screen.getAllByRole('article');
    expect(first).toHaveTextContent('Про покрівлю');
    expect(first).toHaveTextContent('Затвердити договір з ТОВ Тест Покрівля');
    expect(first).not.toHaveTextContent(uk.draft.noWording);
    expect(second).toHaveTextContent('Друге питання');
    expect(second).toHaveTextContent(uk.draft.noWording);
  });
});

describe('the slots (B8)', () => {
  it('lists the slots of each item and opens the form to add one', async () => {
    open();
    await loaded();
    const [first, second] = screen.getAllByRole('article');
    expect(within(first!).getByRole('region', { name: uk.decisionSlot.kind.counterparty })).toBeInTheDocument();
    expect(within(second!).getByText(uk.draft.noSlots)).toBeInTheDocument();

    fireEvent.click(screen.getByRole('button', { name: uk.draft.addSlotTo(1) }));
    const dialog = await screen.findByRole('dialog', { name: uk.decisionSlot.form.addTitle });
    fireEvent.change(within(dialog).getByLabelText(uk.decisionSlot.form.amount), { target: { value: '100' } });
    fireEvent.click(within(dialog).getByRole('button', { name: uk.decisionSlot.form.save }));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(calls).toContain(`POST ${getAddDecisionSlotUrl(associationId, protocolId, itemId)}`);
  });

  it('opens the form to correct a slot', async () => {
    open();
    await loaded();
    fireEvent.click(screen.getByRole('button', { name: uk.draft.correctKind(uk.decisionSlot.kind.counterparty) }));
    const dialog = await screen.findByRole('dialog', { name: uk.decisionSlot.form.correctTitle(uk.decisionSlot.kind.counterparty) });
    expect(within(dialog).getByLabelText(uk.decisionSlot.form.text)).toHaveValue('ТОВ Тест Покрівля');
  });

  it('offers no add or correct outside a чернетка', async () => {
    protocol = { ...base, state: 'ready_for_signing' };
    open();
    await loaded();
    expect(screen.queryByRole('button')).toBeNull();
  });
});

describe('refusals of the read', () => {
  it.each([
    [401, 'identity.session_required', 'сторінка входу', '/sign-in'],
    [403, 'identity.not_current_member', 'сторінка без доступу', '/no-access'],
  ])('%i %s leaves the page', async (status, code, text, path) => {
    failure = problem(status, code);
    const router = open();
    expect(await screen.findByText(text)).toBeInTheDocument();
    expect(router.state.location.pathname).toBe(path);
  });

  it.each([
    [404, 'governance.not_found', uk.draft.notFound],
    [403, 'identity.association_disabled', uk.association.disabled('SERVER DETAIL')],
    [500, 'system.internal', uk.association.requestFailed],
  ])('%i %s has its own text and no other server text', async (status, code, text) => {
    failure = problem(status, code);
    open();
    expect(await screen.findByRole('alert')).toHaveTextContent(text);
    expect(document.body).not.toHaveTextContent('SERVER TITLE');
    if (code !== 'identity.association_disabled') expect(document.body).not.toHaveTextContent('SERVER DETAIL');
  });
});
