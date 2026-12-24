import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRootRoute, createRoute, createRouter, RouterProvider } from '@tanstack/react-router';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { getAddDecisionSlotUrl, getCorrectDecisionSlotUrl, getGetProtocolQueryKey } from '@/api/gen/endpoints/governance/governance';
import type { BoardMember, CaseDocument, DecisionSlot, SlotKind, SlotValue } from '@/api/gen/model';

import { SlotForm } from './slot-form';

const associationId = '00000000-0000-7000-8000-000000000002';
const protocolId = '00000000-0000-7000-8000-00000000a001';
const agendaItemId = '00000000-0000-7000-8000-00000000a101';
const documentId = '00000000-0000-7000-8000-00000000d001';
const memberId = '00000000-0000-7000-8000-00000000b001';

const current: SlotValue = {
  id: 'v1',
  origin: 'ai',
  amount_kopiyky: 18450050,
  currency: 'EUR',
  text_value: null,
  date_value: null,
  date_end_value: null,
  person_member_id: null,
  source_document_id: documentId,
  source_fragment: null,
  assistant_turn_id: null,
  author_member_id: null,
  created_at: '2026-12-01T10:00:00Z',
};
const slot: DecisionSlot = { id: 's1', kind: 'amount', status: 'unconfirmed', values: [current] };
const documents = [{ id: documentId, file: { original_name: 'Пропозиція.pdf' } }] as CaseDocument[];
const members = [{ id: memberId, full_name: 'Тестовий Голова Правління' }] as BoardMember[];

const ok = (status: number) => () => new Response('{}', { status, headers: { 'Content-Type': 'application/json' } });
const problem = (status: number, code: string | undefined, pointers: string[] = []) => () =>
  new Response(
    JSON.stringify({
      type: 'about:blank',
      title: 'SERVER TITLE',
      status,
      detail: 'SERVER DETAIL',
      ...(code ? { code } : {}),
      errors: pointers.map((pointer) => ({ pointer, detail: 'SERVER FIELD DETAIL' })),
    }),
    { status, headers: { 'Content-Type': 'application/problem+json' } },
  );

let respond: () => Response;
const fetchMock = vi.fn(() => Promise.resolve(respond()));
let client: QueryClient;
const onClose = vi.fn();

beforeEach(() => {
  respond = ok(200);
  fetchMock.mockClear();
  onClose.mockClear();
  vi.stubGlobal('fetch', fetchMock);
  client = new QueryClient();
});
afterEach(() => vi.unstubAllGlobals());

const form = (target: { slot: DecisionSlot } | { agendaItemId: string } = { agendaItemId }, revision = 7) => (
  <SlotForm
    associationId={associationId}
    protocolId={protocolId}
    revision={revision}
    documents={documents}
    members={members}
    onClose={onClose}
    {...target}
  />
);
const show = (...args: Parameters<typeof form>) => render(<QueryClientProvider client={client}>{form(...args)}</QueryClientProvider>);

const field = (label: string) => screen.getByLabelText(label);
const type = (label: string, value: string) => fireEvent.change(field(label), { target: { value } });
const save = () => fireEvent.click(screen.getByRole('button', { name: 'Зберегти' }));
const sent = () => {
  const [url, init] = fetchMock.mock.calls.at(-1) as unknown as [string, RequestInit];
  return { url, body: JSON.parse(init.body as string) as unknown };
};

describe('SlotForm', () => {
  it('adds an amount slot in kopiyky and closes after the protocol is refreshed', async () => {
    respond = ok(201);
    const invalidate = vi.spyOn(client, 'invalidateQueries');
    show();
    type('Сума', '184 500,5');
    type('Документ-джерело (необов’язково)', documentId);
    save();
    await waitFor(() => expect(onClose).toHaveBeenCalled());
    expect(invalidate).toHaveBeenCalledWith({ queryKey: getGetProtocolQueryKey(associationId, protocolId) });
    expect(sent()).toEqual({
      url: getAddDecisionSlotUrl(associationId, protocolId, agendaItemId),
      body: { protocol_revision: 7, kind: 'amount', value: { amount_kopiyky: 18450050, currency: 'UAH', source_document_id: documentId } },
    });
  });

  it('corrects a slot, starting from its current value', async () => {
    respond = ok(201);
    show({ slot });
    expect(screen.queryByLabelText('Тип')).not.toBeInTheDocument();
    expect(field('Сума')).toHaveValue('184500,50');
    expect(field('Валюта')).toHaveValue('EUR');
    save();
    await waitFor(() => expect(onClose).toHaveBeenCalled());
    expect(sent()).toEqual({
      url: getCorrectDecisionSlotUrl(associationId, protocolId, 's1'),
      body: { protocol_revision: 7, value: { amount_kopiyky: 18450050, currency: 'EUR' } },
    });
  });

  it.each([
    ['counterparty', { 'Значення': 'ТОВ «Дах»' }, { text_value: 'ТОВ «Дах»' }],
    ['date', { 'Дата': '2026-12-05' }, { date_value: '2026-12-05' }],
    ['term', { 'Початок строку': '2026-12-05', 'Кінець строку': '2027-01-31' }, { date_value: '2026-12-05', date_end_value: '2027-01-31' }],
    ['person', { 'Особа': memberId }, { person_member_id: memberId }],
  ] as [SlotKind, Record<string, string>, object][])('sends only the fields of a %s', async (kind, typed, value) => {
    show();
    type('Тип', kind);
    for (const [label, text] of Object.entries(typed)) type(label, text);
    save();
    await waitFor(() => expect(onClose).toHaveBeenCalled());
    expect(sent().body).toEqual({ protocol_revision: 7, kind, value });
  });

  it('marks an amount it cannot read and sends nothing', () => {
    show();
    type('Сума', '12,345');
    save();
    expect(field('Сума')).toHaveAttribute('aria-invalid', 'true');
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it.each(['governance.slot_value_invalid', undefined])('marks every field a 422 names (code %s)', async (code) => {
    respond = problem(422, code, ['/value/amount_kopiyky', '/value/currency', '/value/source_document_id']);
    show();
    save();
    await waitFor(() => expect(field('Сума')).toHaveAttribute('aria-invalid', 'true'));
    expect(field('Валюта')).toHaveAttribute('aria-invalid', 'true');
    expect(field('Документ-джерело (необов’язково)')).toHaveAttribute('aria-invalid', 'true');
    expect(field('Сума')).toHaveAccessibleDescription('Вкажіть суму, більшу за нуль');
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(document.body).not.toHaveTextContent('SERVER');
    expect(onClose).not.toHaveBeenCalled();
  });

  it('marks the kind for /kind', async () => {
    respond = problem(422, 'governance.slot_value_invalid', ['/kind']);
    show();
    save();
    await waitFor(() => expect(field('Тип')).toHaveAttribute('aria-invalid', 'true'));
  });

  it.each([
    [422, ['/value/text_value']],
    [422, []],
    [404, []],
  ])('says a general message when no field matches (%i %j)', async (status, pointers) => {
    respond = problem(status, undefined, pointers);
    show();
    save();
    expect(await screen.findByRole('alert')).toHaveTextContent('Не вдалося зберегти значення');
    expect(document.body).not.toHaveTextContent('SERVER');
  });

  it.each([
    ['governance.protocol_locked', 'Протокол підписано'],
    ['governance.transition_not_allowed', 'Протокол уже не в чернетці'],
  ])('speaks its own words for %s', async (code, text) => {
    respond = problem(409, code);
    show();
    save();
    expect(await screen.findByRole('alert')).toHaveTextContent(text);
  });

  it('offers to reload a changed draft and keeps what was typed', async () => {
    respond = problem(409, 'governance.draft_revision_conflict');
    const invalidate = vi.spyOn(client, 'invalidateQueries');
    show();
    type('Сума', '10');
    save();
    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('Чернетку змінено');
    fireEvent.click(screen.getByRole('button', { name: 'Оновити чернетку' }));
    expect(invalidate).toHaveBeenCalledWith({ queryKey: getGetProtocolQueryKey(associationId, protocolId) });
    await waitFor(() => expect(screen.queryByRole('alert')).not.toBeInTheDocument());
    expect(field('Сума')).toHaveValue('10');
    expect(onClose).not.toHaveBeenCalled();
  });

  it('says why the association is disabled', async () => {
    respond = problem(403, 'identity.association_disabled');
    show();
    save();
    expect(await screen.findByRole('alert')).toHaveTextContent('Доступ призупинено: SERVER DETAIL');
  });
});

describe('a conflict (review T37a)', () => {
  it('tells the parent to take the fresh protocol once it has been read again', async () => {
    respond = problem(409, 'governance.draft_revision_conflict');
    const onReload = vi.fn();
    render(
      <QueryClientProvider client={client}>
        <SlotForm
          associationId={associationId}
          protocolId={protocolId}
          revision={7}
          documents={documents}
          members={members}
          onClose={onClose}
          onReload={onReload}
          slot={slot}
        />
      </QueryClientProvider>,
    );
    save();
    fireEvent.click(await screen.findByRole('button', { name: 'Оновити чернетку' }));
    await waitFor(() => expect(onReload).toHaveBeenCalledTimes(1));
  });
});

describe('a refusal that ends the access (review T37a)', () => {
  it.each([
    [401, 'identity.session_required', '/sign-in'],
    [403, 'identity.not_current_member', '/no-access'],
  ])('leads %s %s to %s', async (status, code, path) => {
    respond = problem(status, code);
    const root = createRootRoute();
    const page = (at: string, component: () => React.ReactNode) => createRoute({ getParentRoute: () => root, path: at, component });
    const router = createRouter({
      routeTree: root.addChildren([page('/', () => form()), page('/sign-in', () => null), page('/no-access', () => null)]),
      history: createMemoryHistory({ initialEntries: ['/'] }),
    });
    render(
      <QueryClientProvider client={client}>
        <RouterProvider router={router} />
      </QueryClientProvider>,
    );
    fireEvent.click(await screen.findByRole('button', { name: 'Зберегти' }));
    await waitFor(() => expect(router.state.location.pathname).toBe(path));
  });
});
