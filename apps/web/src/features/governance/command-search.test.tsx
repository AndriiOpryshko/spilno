import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRouter, RouterProvider } from '@tanstack/react-router';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';

import { uk } from '@/i18n/uk';
import { routeTree } from '@/routeTree.gen';


const association = '00000000-0000-7000-8000-000000000001';
const person = '00000000-0000-7000-8000-00000000b001';
const protocolId = '00000000-0000-7000-8000-00000000a001';
const documentId = '00000000-0000-7000-8000-00000000d001';
const at = (path: string) => `/o/${association}${path}`;
const gov = `/api/governance/associations/${association}`;
const amount = { amount_kopiyky: null, confirmed_by_member_id: null, confirmed_at: null };
const pump = {
  id: documentId,
  file: { id: 'f1', original_name: 'nasos.pdf', media_type: 'application/pdf', size_bytes: 10, sha256: 'x', uploaded_by_member_id: person, created_at: '2027-01-08T10:00:00Z' },
  card: { revision: 1, kind: 'estimate', number: '14', document_date: null, counterparty: 'ТОВ Насос', counterparty_code: null, subject: null, due_text: null, description: null, currency: 'UAH', net: amount, vat: amount, total: amount, amounts_state: 'needs_review' },
  used_in: [],
  created_by_member_id: person,
  created_at: '2027-01-08T10:00:00Z',
};

let position: 'member' | 'auditor';
let documentsStatus: number;
let searches: string[];
let protocolState: 'draft' | 'withdrawn' | 'signed';
let numbers: { number: number | null; paper_number: number | null };

const json = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': status >= 400 ? 'application/problem+json' : 'application/json' } });

function fakeApi(input: RequestInfo | URL): Response {
  const url = new URL(String(input), 'http://localhost');
  const path = url.pathname;
  if (path === '/api/identity/session') return json(200, { account_id: person, email: 'user-1@example.test', is_operator: false, hosted: false });
  if (path === '/api/identity/memberships')
    return json(200, { items: [{ association_id: association, association_name: 'ОСББ «Липки»', association_state: 'connected', board_member_id: person, position }], next_cursor: null });
  if (path === `${gov}/protocols`)
    return json(200, { items: [{ id: protocolId, meeting_id: 'm1', meeting_date: '2027-01-12', state: protocolState, revision: 1, ...numbers, created_at: '2027-01-09T10:00:00Z', case_titles: [], agenda_subjects: ['Ремонт ліфта'] }], next_cursor: null });
  if (path === `${gov}/documents`) {
    const q = url.searchParams.get('q');
    if (q) searches.push(q);
    if (q && documentsStatus !== 200) return json(documentsStatus, { status: documentsStatus });
    return json(200, { items: !q || q === 'насос' ? [pump] : [], next_cursor: null });
  }
  return json(404, {});
}

async function open() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  const router = createRouter({ routeTree, context: { queryClient }, history: createMemoryHistory({ initialEntries: [at('/roster')] }) });
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
  await screen.findAllByRole('button', { name: uk.app.search });
  return router;
}

// A Ukrainian layout: the key types «л», its place on the keyboard is K.
const pressK = () => fireEvent.keyDown(window, { key: 'л', code: 'KeyK', ctrlKey: true });
const type = (value: string) => fireEvent.change(screen.getByRole('searchbox', { name: uk.app.search }), { target: { value } });
const dialog = () => within(screen.getByRole('dialog'));

beforeEach(() => {
  position = 'member';
  protocolState = 'draft';
  numbers = { number: null, paper_number: null };
  documentsStatus = 200;
  searches = [];
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => fakeApi(input)));
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

it('opens from the menu and by the shortcut on any layout, and closes by it', async () => {
  await open();
  fireEvent.click(screen.getAllByRole('button', { name: uk.app.search })[0]!);
  expect(screen.getByRole('dialog', { name: uk.app.search })).toBeInTheDocument();
  pressK();
  expect(screen.queryByRole('dialog')).toBeNull();
  pressK();
  expect(dialog().getByRole('link', { name: uk.nav.roster })).toBeInTheDocument();
  // The реєстр is a tab of «Протоколи», not a page of its own.
  expect(dialog().queryByRole('link', { name: /реєстр/i })).toBeNull();
});

it('finds a protocol by its subject and Enter opens it', async () => {
  const router = await open();
  pressK();
  type('ЛІФТ');
  expect(await dialog().findByRole('link', { name: /Ремонт ліфта/ })).toBeInTheDocument();
  fireEvent.keyDown(screen.getByRole('searchbox', { name: uk.app.search }), { key: 'Enter' });
  await waitFor(() => expect(router.state.location.pathname).toBe(at(`/protocols/${protocolId}`)));
  expect(screen.queryByRole('dialog')).toBeNull();
});

it('asks the server for documents once the text settles, and the arrows reach the answer', async () => {
  await open();
  pressK();
  type('нас');
  type('насос');
  const found = await dialog().findByRole('link', { name: /Кошторис № 14/ });
  expect(found).toHaveAttribute('href', at(`/documents/${documentId}`));
  expect(searches).toEqual(['насос']);
  const box = screen.getByRole('searchbox', { name: uk.app.search });
  fireEvent.keyDown(box, { key: 'ArrowDown' });
  expect(found).toHaveFocus();
  fireEvent.keyDown(found, { key: 'ArrowUp' });
  expect(box).toHaveFocus();
});

it('says when nothing matches, and when the search failed instead of «nothing»', async () => {
  await open();
  pressK();
  type('щось інше');
  expect(await dialog().findByText(uk.search.nothing)).toBeInTheDocument();
  documentsStatus = 500;
  type('ще інше');
  expect(await dialog().findByText(uk.search.failed)).toBeInTheDocument();
  expect(dialog().queryByText(uk.search.nothing)).toBeNull();
});

it('starts a new protocol for the board, and offers it to no ревізор', async () => {
  await open();
  pressK();
  fireEvent.click(await dialog().findByRole('button', { name: uk.protocols.new }));
  expect(await screen.findByLabelText(uk.protocols.dialog.date)).toBeInTheDocument();
  // The shortcut does not open over a window with typed values.
  pressK();
  expect(screen.queryByRole('searchbox', { name: uk.app.search })).toBeNull();
  cleanup();
  position = 'auditor';
  await open();
  pressK();
  expect(dialog().getByRole('link', { name: uk.nav.protocols })).toBeInTheDocument();
  expect(dialog().queryByRole('button', { name: uk.protocols.new })).toBeNull();
});

it('finds a withdrawn protocol by its name and shows it with the meeting alone', async () => {
  protocolState = 'withdrawn';
  await open();
  pressK();
  type('ліфта');
  const link = await dialog().findByRole('link', { name: /Ремонт ліфта/ });
  expect(link).toHaveTextContent(uk.protocols.meeting('12.01.2027'));
  expect(link.textContent).not.toMatch(/[№·]/);
});

it('finds a renumbered protocol by either number and shows both, the current one first (AC-139)', async () => {
  protocolState = 'signed';
  numbers = { number: 15, paper_number: 14 };
  await open();
  pressK();
  for (const typed of ['№ 15', '№ 14']) {
    type(typed);
    expect(await dialog().findByRole('link', { name: /Ремонт ліфта/ })).toHaveTextContent('№ 15 · на папері № 14');
  }
});
