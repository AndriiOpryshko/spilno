import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRootRoute, createRoute, createRouter, RouterProvider } from '@tanstack/react-router';
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { getConfirmDecisionSlotUrl, getGetProtocolQueryKey } from '@/api/gen/endpoints/governance/governance';
import type { BoardMember, CaseDocument, DecisionSlot, ProtocolState, SlotValue } from '@/api/gen/model';

import { SlotCard, type SlotCardProps } from './slot-card';

const associationId = '00000000-0000-7000-8000-000000000002';
const protocolId = '00000000-0000-7000-8000-00000000a001';
const documentId = '00000000-0000-7000-8000-00000000d001';
const memberId = '00000000-0000-7000-8000-00000000b001';

const value = (over: Partial<SlotValue>): SlotValue => ({
  id: 'v1',
  origin: 'ai',
  amount_kopiyky: null,
  currency: null,
  text_value: null,
  date_value: null,
  date_end_value: null,
  person_member_id: null,
  source_document_id: null,
  source_fragment: null,
  assistant_turn_id: null,
  author_member_id: null,
  created_at: '2026-12-01T10:00:00Z',
  ...over,
});

const proposed = value({
  id: 'v-new',
  amount_kopiyky: 18450000,
  currency: 'UAH',
  source_document_id: documentId,
  source_fragment: 'Всього до сплати 184 500 грн',
});
const older = value({ id: 'v-old', origin: 'human', amount_kopiyky: 100000, currency: 'EUR' });
const slot: DecisionSlot = { id: 's1', kind: 'amount', status: 'unconfirmed', values: [proposed, older] };

const documents = [{ id: documentId, file: { original_name: 'Пропозиція.pdf' } }] as CaseDocument[];
const members = [{ id: memberId, full_name: 'Тестовий Голова Правління' }] as BoardMember[];

const problem = (status: number, code: string) =>
  new Response(JSON.stringify({ type: 'about:blank', title: 'SERVER TITLE', status, detail: 'SERVER DETAIL', code }), {
    status,
    headers: { 'Content-Type': 'application/problem+json' },
  });

let respond: () => Response;
const fetchMock = vi.fn(() => Promise.resolve(respond()));
let client: QueryClient;

beforeEach(() => {
  respond = () => new Response('{}', { status: 200, headers: { 'Content-Type': 'application/json' } });
  fetchMock.mockClear();
  vi.stubGlobal('fetch', fetchMock);
  client = new QueryClient();
});
afterEach(() => vi.unstubAllGlobals());

const card = (props: Partial<SlotCardProps> = {}) => (
  <SlotCard
    associationId={associationId}
    protocolId={protocolId}
    revision={7}
    state="draft"
    slot={slot}
    documents={documents}
    members={members}
    {...props}
  />
);
const show = (props: Partial<SlotCardProps> = {}) => render(<QueryClientProvider client={client}>{card(props)}</QueryClientProvider>);

const current = () => screen.getByRole('group', { name: 'Поточне значення' });
const others = () => screen.getByRole('list', { name: 'Інші значення' });

describe('SlotCard', () => {
  it('shows the kind, status, current value, document and fragment, and lists the other values', () => {
    show();
    expect(screen.getByRole('heading', { name: 'Сума' })).toBeInTheDocument();
    expect(screen.getByText('Не підтверджено')).toBeInTheDocument();
    expect(current()).toHaveTextContent('184 500,00 грн');
    expect(current()).toHaveTextContent('Пропозиція.pdf');
    expect(current()).toHaveTextContent('Всього до сплати 184 500 грн');
    expect(within(others()).getByRole('listitem')).toHaveTextContent('000,00 EUR');
  });

  it('shows the confirmed value as current, not the newer one (AC-28b)', () => {
    show({
      slot: { ...slot, status: 'needs_review', confirmation: { slot_value_id: 'v-old', protocol_revision: 3, confirmed_by_member_id: memberId, created_at: '2026-12-02T10:00:00Z' } },
    });
    expect(current()).toHaveTextContent('EUR');
    expect(within(others()).getByRole('listitem')).toHaveTextContent('184 500,00 грн');
    // A value that needs review can be confirmed again.
    expect(within(current()).getByRole('button', { name: /Підтвердити/ })).toBeInTheDocument();
  });

  it('offers no confirmation of the already confirmed value', () => {
    show({
      slot: { ...slot, status: 'confirmed', confirmation: { slot_value_id: 'v-new', protocol_revision: 3, confirmed_by_member_id: memberId, created_at: '2026-12-02T10:00:00Z' } },
    });
    expect(within(current()).queryByRole('button')).not.toBeInTheDocument();
    expect(within(others()).getByRole('button', { name: /Підтвердити/ })).toBeInTheDocument();
  });

  it.each([
    ['counterparty', { text_value: 'ТОВ «Дах»' }, 'ТОВ «Дах»'],
    ['date', { date_value: '2026-12-05' }, '05.12.2026'],
    ['term', { date_value: '2026-12-05', date_end_value: '2027-01-31' }, '05.12.2026 – 31.01.2027'],
    ['person', { person_member_id: memberId }, 'Тестовий Голова Правління'],
  ] as const)('writes a %s value', (kind, over, text) => {
    show({ slot: { id: 's1', kind, status: 'unconfirmed', values: [value(over)] } });
    expect(current()).toHaveTextContent(text);
  });

  it('confirms an alternative with the shown revision and refreshes the protocol', async () => {
    const invalidate = vi.spyOn(client, 'invalidateQueries');
    show();
    fireEvent.click(within(others()).getByRole('button', { name: /Підтвердити/ }));
    await waitFor(() => expect(invalidate).toHaveBeenCalledWith({ queryKey: getGetProtocolQueryKey(associationId, protocolId) }));
    const [url, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit];
    expect(url).toBe(getConfirmDecisionSlotUrl(associationId, protocolId, 's1'));
    expect(JSON.parse(init.body as string)).toEqual({ protocol_revision: 7, slot_value_id: 'v-old' });
  });

  it.each(['ready_for_vote', 'ready_for_signing', 'signed', 'withdrawn'] as ProtocolState[])('is read-only in %s', (state) => {
    show({ state, actions: <button>Виправити</button> });
    expect(screen.queryByRole('button')).not.toBeInTheDocument();
    expect(current()).toHaveTextContent('184 500,00 грн');
  });

  it('shows the actions of the parent in a чернетка', () => {
    show({ actions: <button>Виправити</button> });
    expect(screen.getByRole('button', { name: 'Виправити' })).toBeInTheDocument();
  });

  it('says the draft was changed on a revision conflict and offers to reload it', async () => {
    respond = () => problem(409, 'governance.draft_revision_conflict');
    const invalidate = vi.spyOn(client, 'invalidateQueries');
    show();
    fireEvent.click(within(current()).getByRole('button', { name: /Підтвердити/ }));
    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('Чернетку змінено');
    expect(alert).not.toHaveTextContent('SERVER');
    fireEvent.click(within(alert).getByRole('button', { name: 'Оновити чернетку' }));
    expect(invalidate).toHaveBeenCalledWith({ queryKey: getGetProtocolQueryKey(associationId, protocolId) });
    await waitFor(() => expect(screen.queryByRole('alert')).not.toBeInTheDocument());
  });

  it.each([
    [409, 'governance.protocol_locked', 'Протокол підписано'],
    [409, 'governance.transition_not_allowed', 'Протокол уже не в чернетці'],
    [422, 'governance.slot_value_invalid', 'Не вдалося підтвердити значення'],
    [404, 'governance.not_found', 'Не вдалося підтвердити значення'],
  ])('speaks its own words for %i %s', async (status, code, text) => {
    respond = () => problem(status, code);
    show();
    fireEvent.click(within(current()).getByRole('button', { name: /Підтвердити/ }));
    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent(text);
    expect(alert).not.toHaveTextContent('SERVER');
  });

  it('says why the association is disabled', async () => {
    respond = () => problem(403, 'identity.association_disabled');
    show();
    fireEvent.click(within(current()).getByRole('button', { name: /Підтвердити/ }));
    expect(await screen.findByRole('alert')).toHaveTextContent('Доступ призупинено: SERVER DETAIL');
  });
});

describe('a refusal that ends the access (review T37a)', () => {
  it.each([
    [401, 'identity.session_required', '/sign-in'],
    [403, 'identity.not_current_member', '/no-access'],
  ])('leads %s %s to %s', async (status, code, path) => {
    respond = () => problem(status, code);
    const root = createRootRoute();
    const page = (at: string, component: () => React.ReactNode) => createRoute({ getParentRoute: () => root, path: at, component });
    const router = createRouter({
      routeTree: root.addChildren([page('/', () => card()), page('/sign-in', () => null), page('/no-access', () => null)]),
      history: createMemoryHistory({ initialEntries: ['/'] }),
    });
    render(
      <QueryClientProvider client={client}>
        <RouterProvider router={router} />
      </QueryClientProvider>,
    );
    fireEvent.click(within(await screen.findByRole('group', { name: 'Поточне значення' })).getByRole('button', { name: /Підтвердити/ }));
    await waitFor(() => expect(router.state.location.pathname).toBe(path));
  });
});
