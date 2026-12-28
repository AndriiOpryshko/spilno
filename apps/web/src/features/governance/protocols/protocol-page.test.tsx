import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRouter, RouterProvider } from '@tanstack/react-router';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { getDownloadFileUrl, getGetAssociationSettingsQueryKey, getGetProtocolQueryKey, getGetProtocolRenumberingQueryKey, getListProtocolsQueryKey } from '@/api/gen/endpoints/governance/governance';
import type { AgendaItem, AgendaItemDocument, BeforePdfIssue, BoardMember, DecisionSlot, LibraryDocument, PollChoice, PollRound, PrintCopy, Protocol, ProtocolRenumbering, TextFragment } from '@/api/gen/model';
import { formatDate, formatUah, uk } from '@/i18n/uk';
import { routeTree } from '@/routeTree.gen';
import { starsIn } from '@/test/required-marks';

import { documentTitle } from '../documents/shared';

// «Сторінка протоколу» (T46, US-15) through the real route tree over a fake API.
const t = uk.protocolPage;

const association = '00000000-0000-7000-8000-000000000001';
const protocolId = '00000000-0000-7000-8000-00000000a001';
const itemId = '00000000-0000-7000-8000-00000000a101';
const secondId = '00000000-0000-7000-8000-00000000a102';
const chairId = '00000000-0000-7000-8000-00000000b001';
const otherId = '00000000-0000-7000-8000-00000000b002';
const docId = '00000000-0000-7000-8000-00000000d001';
const linkId = '00000000-0000-7000-8000-00000000e001';
const base = `/api/governance/associations/${association}`;
const protocolPath = `${base}/protocols/${protocolId}`;
const listPath = `/o/${association}/protocols`;

const member = (id: string, full_name: string) => ({ id, full_name }) as BoardMember;
const head = member(chairId, 'Тестовий Голова');
const second = member(otherId, 'Друга Особа');

const amount = (kopiyky: number | null) => ({ amount_kopiyky: kopiyky, confirmed_by_member_id: null, confirmed_at: null });
const libraryDocument = (id: string, number: string, over: Partial<LibraryDocument['card']> = {}): LibraryDocument => ({
  id,
  file: { id: `f-${id}`, original_name: 'koshtorys.pdf', media_type: 'application/pdf', size_bytes: 10, sha256: 'x', uploaded_by_member_id: chairId, created_at: '2027-01-08T10:00:00Z' },
  card: {
    revision: 2,
    kind: 'estimate',
    number,
    document_date: '2027-01-08',
    counterparty: 'ТОВ Тест Сервіс', counterparty_code: null,
    subject: null,
    due_text: null,
    description: null,
    currency: 'UAH',
    net: amount(4000000),
    vat: amount(800000),
    total: amount(5130000),
    amounts_state: 'confirmed',
    reading_id: null,
    ...over,
  },
  used_in: [],
  created_by_member_id: chairId,
  created_at: '2027-01-08T10:00:00Z',
});
const linked = (over: Partial<AgendaItemDocument> = {}): AgendaItemDocument => ({
  id: linkId,
  document: libraryDocument(docId, '14'),
  changed_amounts: [],
  ...over,
});

const item = (over: Partial<AgendaItem> = {}): AgendaItem => ({
  id: itemId,
  position: 1,
  template_id: null,
  case_id: null,
  subject: null,
  description: null,
  documents: [],
  report_fragments: [],
  motion_fragments: [],
  proposal: null,
  outdated_proposal: false,
  fragments: [],
  wording_author_member_id: chairId,
  wording_revised_at: '2027-01-09T10:00:00Z',
  slots: [],
  ...over,
});

const draft = (over: Partial<Protocol> = {}): Protocol => ({
  id: protocolId,
  meeting: { id: 'm1', held_at: '2027-01-12T10:00:00Z', meeting_date: '2027-01-12', chair_board_member_id: chairId },
  state: 'draft',
  proposing_available: false,
  revision: 3,
  number: null,
  layout_id: null,
  copied_from_protocol_id: null,
  created_by_member_id: chairId,
  created_at: '2027-01-09T10:00:00Z',
  roster_in_force: [head],
  agenda_items: [item()],
  documents: [],
  before_pdf: [],
  poll_rounds: [],
  print_copies: [],
  transitions: [],
  ...over,
});

const label = 'Попереднє внутрішнє опитування правління — не є голосуванням засідання і не замінює його' as const;
const copy = (over: Partial<PrintCopy> = {}): PrintCopy => ({
  id: 'c1',
  protocol_revision: 3,
  number: null,
  file: { id: 'pdf1', original_name: 'Проєкт протоколу від 12.01.2027.pdf', media_type: 'application/pdf', size_bytes: 4, sha256: 'x', uploaded_by_member_id: chairId, created_at: '2027-01-10T10:00:00Z' },
  requested_by_member_id: chairId,
  created_at: '2027-01-10T10:00:00Z',
  voided_at: null,
  ...over,
});
const finalCopy = () => copy({ id: 'c2', number: 34, file: { ...copy().file, id: 'pdf2', original_name: 'Протокол № 34.pdf' } });
const vote = (board_member_id: string, choice: PollChoice) => ({ board_member_id, choice, created_at: '2027-01-10T11:00:00Z' });
const tallied = (agenda_item_id: string, votes: ReturnType<typeof vote>[]) => {
  const count = (choice: PollChoice) => votes.filter((v) => v.choice === choice).length;
  return { agenda_item_id, votes, tally: { for: count('for'), against: count('against'), abstain: count('abstain') } };
};
const round = (over: Partial<PollRound> = {}): PollRound => ({
  id: 'r1',
  round_number: 1,
  protocol_revision: 3,
  label,
  opened_by_member_id: chairId,
  created_at: '2027-01-10T10:00:00Z',
  closed_at: null,
  closed_by_member_id: null,
  members_not_voted: 0,
  items: [],
  ...over,
});

const json = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': status >= 400 ? 'application/problem+json' : 'application/json' } });
const problem = (status: number, code?: string, pointers: string[] = []) =>
  json(status, { type: 'about:blank', title: 'SERVER TITLE', status, code, detail: 'SERVER DETAIL', errors: pointers.map((pointer) => ({ pointer, detail: 'SERVER FIELD' })) });

type Body = Record<string, unknown> & { protocol_revision: number };
let protocol: Protocol;
let failure: Response | undefined;
let boards: Record<string, BoardMember[]>;
let library: (cursor: string | null) => unknown;
// Every write, as sent.
let writes: { method: string; path: string; body?: Body; revision: number }[];
// A refusal for the writes to a path ending so.
let refusals: Record<string, Response>;
let position: 'head' | 'member' | 'auditor' | null;
let protocolReads: number;
// The reads of the preview by their query, and what they answer.
let previews: string[];
let previewWords: string;
let previewRefused: Response | undefined;
let layouts: { id: string; name: string; is_default: boolean }[];
// The answers of the renumbering and date-change reads.
let renumbering: ProtocolRenumbering;
let dateChange: (date: string) => Response | Promise<Response>;

const patch = (id: string, over: Partial<AgendaItem>) => {
  protocol = { ...protocol, agenda_items: protocol.agenda_items.map((i) => (i.id === id ? { ...i, ...over } : i)) };
};

// The server's side of a change: the revision guard, then the new protocol.
function write(path: string, method: string, url: URL, init?: RequestInit) {
  const body = typeof init?.body === 'string' ? (JSON.parse(init.body) as Body) : undefined;
  const revision = body?.protocol_revision ?? Number(url.searchParams.get('protocol_revision'));
  writes.push({ method, path, body, revision });
  const refusal = Object.entries(refusals).find(([end]) => path.endsWith(end))?.[1];
  if (refusal) return refusal.clone();
  if (revision !== protocol.revision) return problem(409, 'governance.draft_revision_conflict');
  const id = /agenda-items\/([^/]+)/.exec(path)?.[1];
  if (path.endsWith('/number')) {
    protocol = { ...protocol, number: body!.number as number };
  } else if (path.endsWith('/poll-rounds')) {
    protocol = { ...protocol, state: 'ready_for_vote', before_pdf: [], print_copies: [copy()], poll_rounds: [round()] };
  } else if (path.endsWith('/finish')) {
    const at = '2027-01-10T12:00:00Z';
    protocol = {
      ...protocol,
      state: 'ready_for_signing',
      number: 34,
      print_copies: [...protocol.print_copies.map((c) => ({ ...c, voided_at: at })), finalCopy()],
      poll_rounds: protocol.poll_rounds.map((r) => ({ ...r, closed_at: at, closed_by_member_id: chairId, members_not_voted: null })),
    };
  } else if (path.endsWith('/date')) {
    protocol = { ...protocol, meeting: { ...protocol.meeting, meeting_date: body!.meeting_date as string } };
  } else if (path.endsWith('/return-to-draft')) {
    const at = '2027-01-10T12:00:00Z';
    protocol = {
      ...protocol,
      state: 'draft',
      number: null,
      print_copies: protocol.print_copies.map((c) => ({ ...c, voided_at: c.voided_at ?? at })),
      poll_rounds: protocol.poll_rounds.map((r) => ({ ...r, closed_at: at })),
    };
  } else if (path.endsWith('/meeting')) {
    protocol = { ...protocol, meeting: { ...protocol.meeting, meeting_date: body!.meeting_date as string, chair_board_member_id: body!.chair_board_member_id as string | null } };
  } else if (path.endsWith('/wording')) {
    const { subject, description, report_fragments, motion_fragments, fragments } = body as unknown as AgendaItem;
    patch(id!, { subject, description, report_fragments, motion_fragments, fragments, wording_revised_at: `2027-01-09T11:00:0${protocol.revision}Z` });
  } else if (method === 'POST' && path.endsWith('/agenda-items')) {
    protocol = { ...protocol, agenda_items: [...protocol.agenda_items, item({ id: secondId, position: 9 })] };
  } else if (method === 'POST' && path.endsWith('/documents')) {
    const ids = body!.document_ids as string[];
    patch(id!, { documents: ids.map((d, n) => linked({ id: `link-${n}`, document: libraryDocument(d, String(20 + n)) })) });
  } else if (method === 'DELETE' && path.includes('/documents/')) {
    patch(id!, { documents: [] });
  } else if (method === 'DELETE') {
    protocol = { ...protocol, agenda_items: protocol.agenda_items.filter((i) => i.id !== id) };
  }
  protocol = { ...protocol, revision: protocol.revision + 1 };
  return json(200, protocol);
}

function writeVote(path: string, init?: RequestInit) {
  const body = JSON.parse(init!.body as string) as { agenda_item_id: string; board_member_id: string; choice: PollChoice };
  writes.push({ method: 'PUT', path, body: body as unknown as Body, revision: 0 });
  const refusal = refusals['/votes'];
  if (refusal) return refusal.clone();
  const [open, ...closed] = protocol.poll_rounds;
  const next = { ...open!, items: [tallied(body.agenda_item_id, [vote(body.board_member_id, body.choice)])] };
  protocol = { ...protocol, poll_rounds: [next, ...closed] };
  return json(200, next);
}

// The card of the linked document, as the server holds it; `cardWrites` is what was sent to it.
let stored: LibraryDocument;
let cardWrites: { path: string; body: Record<string, unknown> }[];
let cardRefused: Response | undefined;

function writeCard(path: string, init?: RequestInit) {
  const body = JSON.parse(init!.body as string) as Record<string, unknown>;
  cardWrites.push({ path, body });
  if (cardRefused) return cardRefused.clone();
  if (body.card_revision !== stored.card.revision) return problem(409, 'governance.document_card_conflict');
  const was = stored.card;
  const confirmation = body.amount === 'all';
  const by = (a: (typeof was)['net']) => ({ ...a, confirmed_at: '2027-01-10T10:00:00Z', confirmed_by_member_id: chairId });
  const card = confirmation
    ? { ...was, revision: was.revision + 1, net: by(was.net), vat: by(was.vat), total: by(was.total), amounts_state: 'confirmed' as const }
    : { ...was, revision: was.revision + 1, net: amount(body.net_kopiyky as number), vat: amount(body.vat_kopiyky as number), total: amount(body.total_kopiyky as number), amounts_state: 'needs_review' as const };
  stored = { ...stored, card };
  // The next read of the protocol shows the new card.
  protocol = {
    ...protocol,
    agenda_items: protocol.agenda_items.map((i) => ({
      ...i,
      documents: i.documents.map((d) => ({ ...d, document: stored })),
    })),
  };
  return json(200, { ...stored, superseded: false, versions: [] });
}

function fakeApi(input: RequestInfo | URL, init?: RequestInit) {
  const url = new URL(String(input), 'http://localhost');
  const path = url.pathname;
  const method = init?.method ?? 'GET';
  const answer = (r: Response) => Promise.resolve(r);
  if (path.endsWith('/identity/session')) return answer(json(200, { account_id: chairId, email: 'user-1@example.test', is_operator: false }));
  if (path.endsWith('/identity/memberships')) {
    return answer(json(200, { items: [{ association_id: association, association_name: 'ОСББ «Липки»', association_state: 'connected', board_member_id: position && chairId, position }], next_cursor: null }));
  }
  if (path === `${base}/board-members`) return answer(json(200, { items: boards[url.searchParams.get('on') ?? ''] ?? [head, second], next_cursor: null }));
  if (path === `${base}/documents` && method === 'GET') return answer(json(200, library(url.searchParams.get('cursor'))));
  if (path === `${base}/documents` && method === 'POST') return answer(json(201, { ...libraryDocument(docId, '14'), superseded: false, versions: [] }));
  if (path === `${base}/documents/${docId}`) return answer(json(200, { ...stored, superseded: false, versions: [] }));
  if (path.startsWith(`${base}/documents/${docId}/card`)) return answer(writeCard(path, init));
  if (path === protocolPath && method === 'GET') {
    protocolReads += 1;
    return answer(failure?.clone() ?? json(200, protocol));
  }
  if (path.startsWith(`${base}/files/`)) return answer(new Response('%PDF', { status: 200, headers: { 'Content-Type': 'application/pdf' } }));
  if (path.endsWith('/votes')) return answer(writeVote(path, init));
  if (path === `${base}/protocols/renumbering`) return answer(json(200, renumbering));
  if (path === `${protocolPath}/date-change`) return Promise.resolve(dateChange(url.searchParams.get('meeting_date')!));
  if (path === `${base}/protocol-layouts`) return answer(json(200, { items: layouts, standard_body: 'standard' }));
  if (path === `${protocolPath}/preview`) {
    previews.push(url.search);
    return answer(previewRefused?.clone() ?? new Response(`${previewWords} ${previews.length}`, { status: 200, headers: { 'Content-Type': 'application/pdf' } }));
  }
  if (path.startsWith(protocolPath)) return answer(write(path, method, url, init));
  if (path === `${base}/protocols`) return answer(json(200, { items: [], next_cursor: null }));
  return answer(problem(404, 'governance.not_found'));
}

let client: QueryClient;
function open() {
  client = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  const router = createRouter({ routeTree, context: { queryClient: client }, history: createMemoryHistory({ initialEntries: [`${listPath}/${protocolId}`] }) });
  render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
  return router;
}
const loaded = () => screen.findByRole('heading', { level: 1, name: t.title });
const reread = () => client.invalidateQueries({ queryKey: getGetProtocolQueryKey(association, protocolId), exact: true });
const press = (name: string | RegExp, within_: HTMLElement = document.body) => fireEvent.click(within(within_).getByRole('button', { name }));
const type = (label: string, value: string, within_: HTMLElement = document.body) => fireEvent.change(within(within_).getByLabelText(label), { target: { value } });
const article = () => screen.getAllByRole('article')[0]!;

// pdfjs is faked: a «PDF» is its words, and a page shows them.
vi.mock('pdfjs-dist/legacy/build/pdf.mjs', () => ({
  GlobalWorkerOptions: {},
  getDocument: ({ data }: { data: ArrayBuffer }) => {
    const words = new TextDecoder().decode(data);
    const page = {
      getViewport: ({ scale }: { scale: number }) => ({ width: 600 * scale, height: 800 * scale }),
      render: () => ({ promise: Promise.resolve() }),
      getTextContent: () => Promise.resolve({ items: [{ str: words, hasEOL: false }] }),
    };
    const promise = words === 'broken' ? Promise.reject(new Error('not a PDF')) : Promise.resolve({ numPages: 1, getPage: () => Promise.resolve(page) });
    return { promise, destroy: () => Promise.resolve() };
  },
}));

beforeEach(() => {
  protocol = draft();
  failure = undefined;
  boards = {};
  library = () => ({ items: [], next_cursor: null });
  writes = [];
  refusals = {};
  stored = libraryDocument(docId, '14');
  cardWrites = [];
  cardRefused = undefined;
  position = 'member';
  protocolReads = 0;
  previews = [];
  previewWords = 'pages';
  previewRefused = undefined;
  layouts = [];
  renumbering = { items: [], out_of_order: false };
  dateChange = () => json(200, { board_differs: false, date_in_texts: false, typed_date_in_texts: false });
  vi.stubGlobal('fetch', vi.fn(fakeApi));
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe('the header and the board (AC-55, AC-03)', () => {
  it('opens a new чернетка with its one empty item, the date, chair, board and no number', async () => {
    open();
    await loaded();
    expect(screen.getByText(uk.protocol.state.draft)).toBeInTheDocument();
    expect(screen.getByText(t.meeting(formatDate('2027-01-12')))).toBeInTheDocument();
    expect(screen.getByText(t.presides('Тестовий Голова'))).toBeInTheDocument();
    // A чернетка has no number: no line about it, no button (AC-100).
    expect(document.body.textContent).not.toMatch(/номер/i);
    expect(within(screen.getByRole('list', { name: t.board })).getByText('Тестовий Голова')).toBeInTheDocument();
    expect(screen.getAllByRole('article')).toHaveLength(1);
    expect(screen.getByRole('heading', { name: t.item(1) })).toBeInTheDocument();
    expect(within(article()).getByLabelText(t.subject)).toHaveValue('');
    expect(within(article()).getByLabelText(t.text)).toHaveValue('');
    expect(screen.getByText(t.noDocuments)).toBeInTheDocument();
  });

  it('says nothing about a number of a withdrawn protocol', async () => {
    protocol = draft({ state: 'withdrawn', number: null });
    open();
    await screen.findByText(uk.protocol.state.withdrawn);
    expect(screen.queryByText(/№/)).toBeNull();
  });

  it('says when there is no chair and no board, and shows the number', async () => {
    protocol = draft({ number: 4, roster_in_force: [], meeting: { ...draft().meeting, chair_board_member_id: null } });
    open();
    await loaded();
    expect(screen.getByText(t.noChair)).toBeInTheDocument();
    expect(screen.getByText(t.boardEmpty)).toBeInTheDocument();
    expect(screen.getByText(uk.registry.number(4))).toBeInTheDocument();
  });

  it.each([
    [404, 'governance.not_found', t.notFound],
    [403, 'identity.association_disabled', uk.association.disabled('SERVER DETAIL')],
    [500, 'system.internal', uk.association.requestFailed],
  ])('a read refused with %i %s has its own text', async (status, code, text) => {
    failure = problem(status, code);
    open();
    expect(await screen.findByRole('alert')).toHaveTextContent(text);
    expect(document.body).not.toHaveTextContent('SERVER TITLE');
  });
});

describe('the date and the chair (AC-56)', () => {
  const dialog = async () => {
    press(t.changeMeeting);
    const d = await screen.findByRole('dialog', { name: t.changeMeeting });
    await within(d).findByRole('option', { name: 'Тестовий Голова' });
    return d;
  };
  const date = (d: HTMLElement, value: string) => type(uk.protocols.dialog.date, value, d);
  const submit = async (d: HTMLElement) => {
    await waitFor(() => expect(within(d).getByRole('button', { name: t.save })).toBeEnabled());
    press(t.save, d);
  };

  it('keeps the chair who is also on the board of the new date and shows the new date', async () => {
    open();
    await loaded();
    const d = await dialog();
    date(d, '2027-02-01');
    await within(d).findByRole('option', { name: 'Друга Особа' });
    expect(within(d).getByLabelText(t.chair)).toHaveValue(chairId);
    await submit(d);
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(writes[0]!.body).toEqual({ protocol_revision: 3, meeting_date: '2027-02-01', chair_board_member_id: chairId });
    expect(screen.getByText(t.meeting(formatDate('2027-02-01')))).toBeInTheDocument();
  });

  it('says at the field that the chair is not on the board of the new date', async () => {
    boards = { '2027-03-01': [second] };
    open();
    await loaded();
    const d = await dialog();
    date(d, '2027-03-01');
    await within(d).findByText(t.chairLeftBoard);
    expect(within(d).getByLabelText(t.chair)).toHaveValue('');
  });

  it('shows a refused chair at that field and keeps what was chosen', async () => {
    refusals = { '/meeting': problem(422, undefined, ['/chair_board_member_id']) };
    open();
    await loaded();
    const d = await dialog();
    type(t.chair, otherId, d);
    await submit(d);
    expect(await within(d).findByText(t.chairRefused)).toBeInTheDocument();
    expect(within(d).getByLabelText(t.chair)).toHaveValue(otherId);
    expect(within(d).queryByRole('alert')).toBeNull();
  });

  it('sends the revision it was opened from; after a conflict shows what is saved and saves on top', async () => {
    open();
    await loaded();
    const d = await dialog();
    date(d, '2027-02-01');
    protocol = { ...protocol, revision: 8, meeting: { ...protocol.meeting, meeting_date: '2027-05-05' } };
    await reread();
    await submit(d);
    expect(await within(d).findByRole('alert')).toHaveTextContent(formatDate('2027-05-05'));
    expect(within(d).getByLabelText(uk.protocols.dialog.date)).toHaveValue('2027-02-01');
    await submit(d);
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(writes.map((w) => w.revision)).toEqual([3, 8]);
  });

  it('offers no change outside чернетка', async () => {
    protocol = draft({ state: 'ready_for_signing' });
    open();
    await loaded();
    expect(screen.queryByRole('button', { name: t.changeMeeting })).toBeNull();
  });
});

describe('the items (AC-57)', () => {
  it('numbers by order, adds an item and deletes one after a confirmation', async () => {
    protocol = draft({ agenda_items: [item({ position: 4, subject: 'Покрівля' })] });
    open();
    await loaded();
    press(t.addItem);
    await waitFor(() => expect(screen.getAllByRole('article')).toHaveLength(2));
    expect(screen.getByRole('heading', { name: t.item(2) })).toBeInTheDocument();

    press(t.removeItemLabel(1));
    const dialog = await screen.findByRole('dialog', { name: t.removeItemTitle(1) });
    expect(dialog).toHaveTextContent(t.removeItemText);
    expect(writes).toHaveLength(1);
    press(uk.confirmDelete.confirm, dialog);
    await waitFor(() => expect(screen.getAllByRole('article')).toHaveLength(1));
    expect(writes[1]).toMatchObject({ method: 'DELETE', revision: 4, path: `${protocolPath}/agenda-items/${itemId}` });
    expect(screen.getByRole('heading', { name: t.item(1) })).toBeInTheDocument();
  });

  it('lets go of an item the person deletes themselves, with what they typed in it', async () => {
    open();
    await loaded();
    type(t.subject, 'Незбережена назва');
    press(t.removeItemLabel(1));
    press(uk.confirmDelete.confirm, await screen.findByRole('dialog', { name: t.removeItemTitle(1) }));
    await waitFor(() => expect(screen.queryByRole('article')).toBeNull());
    await waitFor(() => expect(screen.queryByRole('group', { name: t.lost.label })).toBeNull());
    expect(screen.getByText(t.agendaEmpty)).toBeInTheDocument();
    expect(screen.queryByText(t.lost.deleted)).toBeNull();
  });
});

describe('the wording of an item (AC-59, AC-29)', () => {
  const save = () => press(t.saveItem(1));

  it('saves the name, the description and the text together and says who changed the text', async () => {
    // Texts nobody touched go back as they are.
    protocol = draft({ agenda_items: [item({ report_fragments: [{ text: 'Доповідь' }], motion_fragments: [{ text: 'Пропозиція' }] })] });
    open();
    await loaded();
    expect(screen.getByText(new RegExp(t.textChanged(formatDate('2027-01-09'))))).toHaveTextContent('Тестовий Голова');
    type(t.subject, 'Покрівля');
    type(t.description, 'Тече дах');
    type(t.text, 'Затвердити кошторис');
    save();
    await screen.findByRole('heading', { name: `${t.item(1)} · Покрівля` });
    expect(writes[0]!.body).toEqual({
      protocol_revision: 3,
      subject: 'Покрівля',
      description: 'Тече дах',
      fragments: [{ text: 'Затвердити кошторис' }],
      report_fragments: [{ text: 'Доповідь' }],
      motion_fragments: [{ text: 'Пропозиція' }],
      proposal_id: null,
    });
    expect(screen.getByLabelText(t.text)).toHaveValue('Затвердити кошторис');
  });

  it('keeps what was typed when somebody else changed the protocol, and saves at the next try', async () => {
    open();
    await loaded();
    type(t.text, 'Мій текст');
    protocol = { ...protocol, revision: 7 };
    save();
    expect(await screen.findByRole('alert')).toHaveTextContent(t.refusal['governance.draft_revision_conflict']!);
    expect(screen.getByLabelText(t.text)).toHaveValue('Мій текст');
    await waitFor(() => expect(client.getQueryData<{ data: Protocol }>(getGetProtocolQueryKey(association, protocolId))!.data.revision).toBe(7));
    save();
    await waitFor(() => expect(screen.queryByRole('alert')).toBeNull());
    expect(writes.map((w) => w.revision)).toEqual([3, 7]);
  });

  const changedElsewhere = () => {
    patch(itemId, { subject: 'Чужа назва', fragments: [{ text: 'Чужий текст' }], wording_revised_at: '2027-01-09T12:00:00Z' });
    protocol = { ...protocol, revision: 8 };
    return reread();
  };

  it('never writes over somebody else’s wording of the item without being asked', async () => {
    open();
    await loaded();
    type(t.text, 'Мій текст');
    await changedElsewhere();
    const saved = await screen.findByRole('group', { name: t.saved });
    expect(saved).toHaveTextContent('Чужа назва');
    expect(saved).toHaveTextContent('Чужий текст');
    save();
    expect(writes).toEqual([]);
    expect(screen.getByLabelText(t.text)).toHaveValue('Мій текст');
    press(t.saveMine);
    await waitFor(() => expect(screen.queryByRole('group', { name: t.saved })).toBeNull());
    expect(writes).toHaveLength(1);
    expect(writes[0]!.body).toMatchObject({ protocol_revision: 8, fragments: [{ text: 'Мій текст' }] });
  });

  it('takes the saved wording when asked, after a refused save shows it', async () => {
    open();
    await loaded();
    type(t.text, 'Мій текст');
    patch(itemId, { fragments: [{ text: 'Чужий текст' }], wording_revised_at: '2027-01-09T12:00:00Z' });
    protocol = { ...protocol, revision: 8 };
    save();
    await screen.findByRole('group', { name: t.saved });
    expect(screen.getByLabelText(t.text)).toHaveValue('Мій текст');
    press(t.takeSaved);
    expect(screen.getByLabelText(t.text)).toHaveValue('Чужий текст');
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it('a form nobody typed in follows the server', async () => {
    open();
    await loaded();
    await changedElsewhere();
    await waitFor(() => expect(screen.getByLabelText(t.text)).toHaveValue('Чужий текст'));
    expect(screen.queryByRole('group', { name: t.saved })).toBeNull();
  });

  it('saves after its own link of a document raised the revision during typing', async () => {
    library = () => ({ items: [libraryDocument(docId, '14')], next_cursor: null });
    open();
    await loaded();
    type(t.text, 'Мій текст');
    press(t.pick);
    fireEvent.click(await screen.findByRole('checkbox', { name: /Кошторис № 14/ }));
    press(t.addChosen(1));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    await screen.findByText('Кошторис № 20');
    expect(screen.getByLabelText(t.text)).toHaveValue('Мій текст');
    save();
    await waitFor(() => expect(writes).toHaveLength(2));
    await waitFor(() => expect(screen.getByRole('button', { name: t.saveItem(1) })).toBeEnabled());
    expect(writes[1]!.revision).toBe(4);
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it('shows a refused field at that field', async () => {
    refusals = { '/wording': problem(422, undefined, ['/subject']) };
    open();
    await loaded();
    type(t.subject, 'Назва');
    save();
    expect(await screen.findByText(t.fieldErrors.subject!)).toBeInTheDocument();
    expect(screen.getByLabelText(t.subject)).toHaveValue('Назва');
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it('asks before leaving with unsaved text', async () => {
    const router = open();
    await loaded();
    type(t.text, 'Мій текст');
    fireEvent.click(screen.getAllByRole('link', { name: uk.nav.protocols })[0]!);
    const dialog = await screen.findByRole('dialog', { name: t.leave.title });
    press(t.leave.stay, dialog);
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(router.state.location.pathname).toBe(`${listPath}/${protocolId}`);
    fireEvent.click(screen.getAllByRole('link', { name: uk.nav.protocols })[0]!);
    press(t.leave.go, await screen.findByRole('dialog'));
    await waitFor(() => expect(router.state.location.pathname).toBe(listPath));
  });
});

describe('the documents of an item (AC-58, AC-63)', () => {
  it('lists each with its number, counterparty, «Сума до сплати», state and a way to the card', async () => {
    protocol = draft({ agenda_items: [item({ documents: [linked()] })] });
    open();
    await loaded();
    const row = within(screen.getByRole('list', { name: t.documents })).getByRole('listitem');
    expect(row).toHaveTextContent('Кошторис № 14');
    expect(row).toHaveTextContent('ТОВ Тест Сервіс');
    expect(row).toHaveTextContent(t.total(formatUah(51300)).replace(/\s/g, ' '));
    expect(row).toHaveTextContent(uk.documents.state.confirmed);
    expect(within(row).getByRole('link', { name: t.openDocument('Кошторис № 14') })).toHaveAttribute(
      'href',
      `/o/${association}/documents/${docId}?protocol=${protocolId}`,
    );
  });

  it('picks several from «Документи», reading more and leaving out the linked ones', async () => {
    protocol = draft({ agenda_items: [item({ documents: [linked()] })] });
    library = (cursor) =>
      cursor === 'c2'
        ? { items: [libraryDocument('d3', '16')], next_cursor: null }
        : { items: [libraryDocument(docId, '14'), libraryDocument('d2', '15')], next_cursor: 'c2' };
    open();
    await loaded();
    press(t.pick);
    const dialog = await screen.findByRole('dialog', { name: t.pick });
    expect(await within(dialog).findByRole('checkbox', { name: /№ 14/ })).toBeDisabled();
    press(uk.documents.more, dialog);
    fireEvent.click(await within(dialog).findByRole('checkbox', { name: /№ 16/ }));
    fireEvent.click(within(dialog).getByRole('checkbox', { name: /№ 15/ }));
    press(t.addChosen(2), dialog);
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(writes[0]!.body).toEqual({ protocol_revision: 3, document_ids: ['d3', 'd2'] });
  });

  const upload = () => {
    press(uk.documents.upload);
    const file = new File(['x'], 'koshtorys.pdf', { type: 'application/pdf' });
    fireEvent.change(screen.getByLabelText(uk.documents.fileLabel), { target: { files: [file] } });
    press(uk.documents.upload);
  };

  it('opens the upload form on demand, with the cursor on the file field, and lets it be cancelled', async () => {
    open();
    await loaded();
    const toggle = screen.getByRole('button', { name: uk.documents.upload });
    expect(toggle).toHaveAttribute('aria-expanded', 'false');
    expect(screen.queryByLabelText(uk.documents.fileLabel)).toBeNull();
    fireEvent.click(toggle);
    expect(screen.getByLabelText(uk.documents.fileLabel)).toHaveFocus();
    expect(toggle).toHaveAttribute('aria-expanded', 'true');
    // One button of this name at a time: the form's own.
    expect(screen.getByRole('button', { name: uk.documents.upload })).not.toBe(toggle);
    press(t.cancel);
    expect(screen.queryByLabelText(uk.documents.fileLabel)).toBeNull();
    expect(screen.getByRole('button', { name: uk.documents.upload })).toHaveFocus();
    expect(writes).toEqual([]);
  });

  it('uploads into the item and closes the form', async () => {
    open();
    await loaded();
    upload();
    await screen.findByRole('list', { name: t.documents });
    expect(writes[0]!.body).toEqual({ protocol_revision: 3, document_ids: [docId] });
    expect(screen.queryByLabelText(uk.documents.fileLabel)).toBeNull();
    expect(screen.getByRole('button', { name: uk.documents.upload })).toHaveFocus();
  });

  it('keeps the upload form open with its message when the file is not sent', async () => {
    open();
    await loaded();
    press(uk.documents.upload);
    press(uk.documents.upload, screen.getByLabelText(uk.documents.fileLabel).closest('form')!);
    expect(screen.getByRole('alert')).toHaveTextContent(uk.documents.chooseFile);
    expect(screen.getByLabelText(uk.documents.fileLabel)).toBeInTheDocument();
  });

  it('says that the uploaded document stayed in «Документи» when the link fails, and links it again', async () => {
    refusals = { '/documents': problem(500, 'system.internal') };
    open();
    await loaded();
    upload();
    expect(await screen.findByText(t.notLinked('Кошторис № 14'))).toBeInTheDocument();
    refusals = {};
    press(t.linkAgain);
    await screen.findByRole('list', { name: t.documents });
    expect(screen.queryByText(t.notLinked('Кошторис № 14'))).toBeNull();
    expect(writes).toHaveLength(2);
  });

  it('removes a document that the text does not use', async () => {
    protocol = draft({ agenda_items: [item({ documents: [linked()] })] });
    open();
    await loaded();
    press(t.unlinkLabel('Кошторис № 14'));
    await screen.findByText(t.noDocuments);
    expect(writes[0]).toMatchObject({ method: 'DELETE', revision: 3 });
  });

  it('refuses to remove a document whose value stands in the text on screen, without asking the server', async () => {
    protocol = draft({ agenda_items: [item({ documents: [linked()], fragments: [{ document: linkId, field: 'total' }] })] });
    open();
    await loaded();
    press(t.unlinkLabel('Кошторис № 14'));
    expect(screen.getByRole('alert')).toHaveTextContent(t.refusal['governance.document_in_text']!);
    expect(writes).toEqual([]);
  });

  it('explains the server’s refusal to remove a document that is in the text', async () => {
    refusals = { [`/documents/${linkId}`]: problem(409, 'governance.document_in_text') };
    protocol = draft({ agenda_items: [item({ documents: [linked()] })] });
    open();
    await loaded();
    press(t.unlinkLabel('Кошторис № 14'));
    expect(await screen.findByRole('alert')).toHaveTextContent(t.refusal['governance.document_in_text']!);
  });
});

describe('a changed document (AC-60, AC-61)', () => {
  it('marks an unconfirmed sum in the text, leads to the card and follows the card at once', async () => {
    protocol = draft({
      agenda_items: [item({ fragments: [{ document: linkId, field: 'total' }], documents: [linked({ document: libraryDocument(docId, '14', { amounts_state: 'needs_review' }) })] })],
    });
    open();
    await loaded();
    expect(options()).toContain(t.option('Кошторис № 14: Сума до сплати', sum(5130000)));
    expect(shown()).toHaveTextContent(t.unconfirmed);
    const note = screen.getByRole('note');
    expect(note).toHaveTextContent(t.sumUnconfirmed('Кошторис № 14'));
    expect(within(note).getByRole('link', { name: t.checkCardOf('Кошторис № 14') })).toHaveAttribute('href', `/o/${association}/documents/${docId}?protocol=${protocolId}`);

    patch(itemId, { documents: [linked({ document: libraryDocument(docId, '14', { total: amount(6000000) }), changed_amounts: [{ amount: 'total', previous_kopiyky: 5130000 }] })] });
    await reread();
    await waitFor(() => expect(shown()).toHaveTextContent(squeeze(sum(6000000))));
    expect(shown()).not.toHaveTextContent(t.unconfirmed);
    expect(screen.getByRole('note')).toHaveTextContent(squeeze(t.changed('Кошторис № 14', uk.documents.amount.total, sum(5130000), sum(6000000))));
  });

  it('says what each sum was and what it is now, a missing one as missing', async () => {
    protocol = draft({
      agenda_items: [
        item({
          documents: [
            linked({
              document: libraryDocument(docId, '14', { vat: amount(null) }),
              changed_amounts: [
                { amount: 'total', previous_kopiyky: 4860000 },
                { amount: 'vat', previous_kopiyky: 700000 },
              ],
            }),
          ],
        }),
      ],
    });
    open();
    await loaded();
    const [total, vat] = screen.getAllByRole('note');
    expect(total).toHaveTextContent(t.changed('Кошторис № 14', uk.documents.amount.total, formatUah(48600), formatUah(51300)).replace(/\s/g, ' '));
    expect(vat).toHaveTextContent(t.changed('Кошторис № 14', uk.documents.amount.vat, formatUah(7000)).replace(/\s/g, ' '));
  });
});

describe('«Перед PDF» (AC-04, AC-64, AC-65)', () => {
  const issue = (kind: BeforePdfIssue['kind'], over: Partial<BeforePdfIssue> = {}): BeforePdfIssue => ({
    kind,
    blocking: kind !== 'typed_amount',
    agenda_item_id: itemId,
    item_document_id: null,
    ...over,
  });
  const panel = () => screen.getByRole('complementary', { name: t.beforePdf.title });

  it('words every kind with its item and document, and marks the advice', async () => {
    protocol = draft({
      agenda_items: [item({ documents: [linked()] })],
      before_pdf: [
        issue('chair_missing', { agenda_item_id: null }),
        issue('no_items', { agenda_item_id: null }),
        issue('subject_missing'),
        issue('text_missing'),
        issue('card_missing', { item_document_id: linkId }),
        issue('amounts_unconfirmed', { item_document_id: linkId }),
        issue('value_missing', { item_document_id: linkId }),
        issue('typed_amount'),
      ],
    });
    open();
    await loaded();
    const k = t.beforePdf.kind;
    const inDocument = `${t.item(1)}, Кошторис № 14: `;
    expect(within(panel()).getAllByRole('listitem').map((li) => li.textContent)).toEqual([
      k.chair_missing,
      k.no_items,
      `${t.item(1)}: ${k.subject_missing}`,
      `${t.item(1)}: ${k.text_missing}`,
      inDocument + k.card_missing,
      inDocument + k.amounts_unconfirmed,
      inDocument + k.value_missing,
      `${t.item(1)}: ${k.typed_amount} ${t.beforePdf.advice}`,
    ]);
    expect(within(panel()).queryByText(t.beforePdf.nothing)).toBeNull();
    const links = within(panel()).getAllByRole('link');
    expect(links.map((a) => a.textContent)).toEqual([inDocument + k.card_missing, inDocument + k.amounts_unconfirmed, inDocument + k.value_missing]);
    for (const link of links) expect(link).toHaveAttribute('href', `/o/${association}/documents/${docId}?protocol=${protocolId}`);
    // It stops only the PDF.
    type(t.text, 'Текст');
    press(t.saveItem(1));
    await waitFor(() => expect(writes).toHaveLength(1));
  });

  it('says that nothing blocks when only advice is left, and why the PDF button is off', async () => {
    protocol = draft({ before_pdf: [issue('typed_amount')] });
    open();
    await loaded();
    expect(within(panel()).getByText(t.beforePdf.nothing)).toBeInTheDocument();
    expect(within(panel()).getByRole('button', { name: t.beforePdf.prepare })).toBeEnabled();
  });
});

describe('the number (AC-101)', () => {
  const dialog = async () => {
    press(t.number.change);
    return screen.findByRole('dialog', { name: t.number.title });
  };
  const field = (d: HTMLElement) => within(d).getByRole('textbox', { name: t.number.title });

  const signing = () => draft({ state: 'ready_for_signing', number: 34, print_copies: [finalCopy()] });

  it('changes the number of a protocol готовий до підпису after a warning', async () => {
    protocol = signing();
    open();
    await loaded();
    const d = await dialog();
    expect(d).toHaveTextContent(t.number.hint);
    expect(d).toHaveTextContent(t.newPdf);
    expect(field(d)).toHaveValue('34');
    expect(field(d)).toHaveAttribute('aria-required', 'true');
    expect(starsIn(d)).toBe(1);
    expect(within(d).getByText(uk.requiredNote).compareDocumentPosition(field(d))).toBe(Node.DOCUMENT_POSITION_FOLLOWING);
    fireEvent.change(field(d), { target: { value: '35' } });
    press(t.save, d);
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(writes[0]).toMatchObject({ method: 'PUT', path: `${protocolPath}/number`, body: { protocol_revision: 3, number: 35 } });
    expect(screen.getByText(uk.registry.number(35))).toBeInTheDocument();
  });

  it('stays open while the new number is being saved', async () => {
    protocol = signing();
    let answer = () => {};
    const held = new Promise<void>((resolve) => (answer = resolve));
    open();
    await loaded();
    const d = await dialog();
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        if (String(input).endsWith('/number')) await held;
        return fakeApi(input, init);
      }),
    );
    fireEvent.change(field(d), { target: { value: '35' } });
    press(t.save, d);
    await within(d).findByRole('button', { name: t.saving });
    expect(within(d).getByRole('button', { name: t.cancel })).toBeDisabled();
    fireEvent.keyDown(d, { key: 'Escape' });
    expect(screen.getByRole('dialog')).toBeInTheDocument();
    answer();
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
  });

  it.each(['', '0', '1.5', '1000000'])('refuses «%s» without a request', async (value) => {
    protocol = signing();
    open();
    await loaded();
    const d = await dialog();
    fireEvent.change(field(d), { target: { value } });
    press(t.save, d);
    expect(field(d)).toHaveAccessibleDescription(t.number.invalid);
    expect(writes).toEqual([]);
  });

  it('says at the field that the number is taken and keeps what was typed', async () => {
    refusals = { '/number': problem(409, 'governance.protocol_number_taken') };
    protocol = signing();
    open();
    await loaded();
    const d = await dialog();
    fireEvent.change(field(d), { target: { value: '12' } });
    press(t.save, d);
    await waitFor(() => expect(field(d)).toHaveAccessibleDescription(t.number.taken(12)));
    expect(field(d)).toHaveValue('12');
    expect(within(d).queryByRole('alert')).toBeNull();
  });

  it.each([
    [409, 'governance.storage_moving', t.refusal['governance.storage_moving']!],
    [409, 'governance.transition_not_allowed', t.number.refusal['governance.transition_not_allowed']!],
    [409, 'governance.protocol_locked', t.refusal['governance.protocol_locked']!],
    [409, 'governance.drive_not_connected', uk.storage.notConnected],
    [503, 'governance.storage_unavailable', t.refusal['governance.storage_unavailable']!],
  ])('words the refusal %i %s', async (status, code, text) => {
    refusals = { '/number': problem(status, code) };
    protocol = signing();
    open();
    await loaded();
    const d = await dialog();
    fireEvent.change(field(d), { target: { value: '12' } });
    press(t.save, d);
    expect(await within(d).findByRole('alert')).toHaveTextContent(text);
    expect(document.body).not.toHaveTextContent('SERVER');
  });

  it('after a lost connection says what the number is now', async () => {
    protocol = signing();
    open();
    await loaded();
    const d = await dialog();
    vi.stubGlobal(
      'fetch',
      vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
        if (!String(input).endsWith('/number')) return fakeApi(input, init);
        void fakeApi(input, init);
        return Promise.reject(new TypeError('Failed to fetch'));
      }),
    );
    fireEvent.change(field(d), { target: { value: '35' } });
    press(t.save, d);
    expect(await within(d).findByRole('alert')).toHaveTextContent(t.number.cut(35));
  });

  it('after a conflict says what is saved and saves on top', async () => {
    protocol = signing();
    open();
    await loaded();
    const d = await dialog();
    fireEvent.change(field(d), { target: { value: '40' } });
    protocol = { ...protocol, revision: 8, number: 36 };
    press(t.save, d);
    expect(await within(d).findByRole('alert')).toHaveTextContent(t.number.stale(36));
    expect(field(d)).toHaveValue('40');
    press(t.save, d);
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(writes.map((w) => w.revision)).toEqual([3, 8]);
  });

  it.each([
    ['draft', 'member'],
    ['ready_for_vote', 'member'],
    ['signed', 'member'],
    ['ready_for_signing', 'auditor'],
    ['ready_for_signing', null],
  ] as const)('has no button in %s for %s', async (state, who) => {
    position = who;
    protocol = draft({ state, number: 34 });
    open();
    await loaded();
    expect(screen.queryByRole('button', { name: t.number.change })).toBeNull();
    expect(screen.queryByRole('button', { name: t.date.change })).toBeNull();
  });
});

describe('«Сформувати PDF і почати голосування» (AC-102, AC-104)', () => {
  const p = t.beforePdf;
  const button = () => screen.getByRole('button', { name: p.prepare });

  it('is off with the reason while a line blocks', async () => {
    protocol = draft({ before_pdf: [{ kind: 'chair_missing', blocking: true, agenda_item_id: null, item_document_id: null }] });
    open();
    await loaded();
    expect(button()).toBeDisabled();
    expect(button()).toHaveAccessibleDescription(p.blocked);
  });

  it('is off with the reason while text on the page is not saved', async () => {
    open();
    await loaded();
    type(t.text, 'Мій текст');
    expect(button()).toBeDisabled();
    expect(button()).toHaveAccessibleDescription(p.unsaved);
  });

  it('opens the vote with the PDF, one press at a time', async () => {
    let answer = () => {};
    const held = new Promise<void>((resolve) => (answer = resolve));
    open();
    await loaded();
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        if (String(input).endsWith('/poll-rounds')) await held;
        return fakeApi(input, init);
      }),
    );
    press(p.prepare);
    const busy = await screen.findByRole('button', { name: p.preparing });
    expect(busy).toBeDisabled();
    fireEvent.click(busy);
    answer();
    expect(await screen.findByRole('region', { name: t.poll.pdf })).toBeInTheDocument();
    expect(writes).toHaveLength(1);
    expect(writes[0]).toMatchObject({ method: 'POST', path: `${protocolPath}/poll-rounds`, body: { protocol_revision: 3 } });
    expect(screen.getByText(uk.protocol.state.ready_for_vote)).toBeInTheDocument();
  });

  it.each([
    [409, 'governance.storage_moving', t.refusal['governance.storage_moving']!],
    [409, 'governance.draft_incomplete', p.refusal['governance.draft_incomplete']!],
    [409, 'governance.draft_revision_conflict', p.refusal['governance.draft_revision_conflict']!],
    [409, 'governance.drive_not_connected', uk.storage.notConnected],
    [409, 'governance.settings_missing', p.refusal['governance.settings_missing']!],
    [503, 'governance.storage_unavailable', p.refusal['governance.storage_unavailable']!],
  ])('words the refusal %i %s', async (status, code, text) => {
    refusals = { '/poll-rounds': problem(status, code) };
    open();
    await loaded();
    press(p.prepare);
    expect(await screen.findByRole('alert')).toHaveTextContent(text);
    expect(document.body).not.toHaveTextContent('SERVER');
    expect(button()).toBeEnabled();
  });

  it.each([
    ['nothing was made', false, p.cutDraft],
    ['the PDF was made', true, p.cutVoting],
  ])('after a lost connection reads the protocol and says that %s', async (_, made, text) => {
    open();
    await loaded();
    vi.stubGlobal(
      'fetch',
      vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
        if (!String(input).endsWith('/poll-rounds')) return fakeApi(input, init);
        if (made) void fakeApi(input, init);
        return Promise.reject(new TypeError('Failed to fetch'));
      }),
    );
    press(p.prepare);
    expect(await screen.findByText(text)).toBeInTheDocument();
  });
});

describe('the vote (AC-30..AC-32, AC-41, AC-106)', () => {
  const stranger = '00000000-0000-7000-8000-00000000b009';
  const voting = (over: Partial<Protocol> = {}) =>
    draft({
      state: 'ready_for_vote',
      roster_in_force: [head, second],
      agenda_items: [item({ subject: 'Покрівля', fragments: [{ text: 'Живий текст' }] })],
      print_copies: [copy()],
      poll_rounds: [round({ items: [tallied(itemId, [vote(chairId, 'for'), vote(otherId, 'against'), vote(stranger, 'for')])] })],
      ...over,
    });
  const own = () => screen.getByRole('group', { name: t.poll.yourVote(1) });
  const choice = (c: PollChoice) => within(own()).getByRole('button', { name: t.poll.choice[c] });

  it('shows the PDF and the vote, not the editors or the live texts', async () => {
    protocol = voting();
    open();
    await loaded();
    expect(screen.getByRole('link', { name: uk.documents.download })).toHaveAttribute('href', getDownloadFileUrl(association, 'pdf1'));
    expect(screen.getByText(label)).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: `${t.item(1)} · Покрівля` })).toBeInTheDocument();
    expect(document.body).not.toHaveTextContent('Живий текст');
    expect(screen.queryByRole('textbox')).toBeNull();
    expect(screen.queryByRole('complementary', { name: t.beforePdf.title })).toBeNull();
    expect(screen.getByText(t.poll.tally(2, 1, 0))).toBeInTheDocument();
    const voters = within(screen.getByRole('list', { name: t.poll.voters(1) })).getAllByRole('listitem');
    expect(voters.map((li) => li.textContent)).toEqual(['Тестовий Голова: За', 'Друга Особа: Проти', `${t.poll.other}: За`].map((v) => `${v} · 10.01.2027, 13:00`));
    expect(document.body.textContent).not.toMatch(/прийнято/i);
  });

  it('marks the own vote and changes it', async () => {
    protocol = voting();
    open();
    await loaded();
    await waitFor(() => expect(choice('for')).toHaveAttribute('aria-pressed', 'true'));
    expect(choice('abstain')).toHaveAttribute('aria-pressed', 'false');
    fireEvent.click(choice('abstain'));
    await waitFor(() => expect(choice('abstain')).toHaveAttribute('aria-pressed', 'true'));
    expect(writes[0]).toMatchObject({ path: `${protocolPath}/poll-rounds/1/votes`, body: { agenda_item_id: itemId, board_member_id: chairId, choice: 'abstain' } });
    expect(screen.getByText(t.poll.tally(0, 0, 1))).toBeInTheDocument();
  });

  it('reads the votes of others again while the vote is open', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    protocol = voting();
    open();
    await loaded();
    protocol = voting({ poll_rounds: [round({ items: [tallied(itemId, [vote(otherId, 'abstain')])] })] });
    await vi.advanceTimersByTimeAsync(15_000);
    await waitFor(() => expect(screen.getByText(t.poll.tally(0, 0, 1))).toBeInTheDocument());
    vi.useRealTimers();
  });

  it('does not poll a чернетка', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    open();
    await loaded();
    const reads = protocolReads;
    await vi.advanceTimersByTimeAsync(60_000);
    expect(protocolReads).toBe(reads);
    vi.useRealTimers();
  });

  it.each(['auditor', null] as const)('shows everything without the buttons to %s and says why', async (who) => {
    position = who;
    protocol = voting();
    open();
    await loaded();
    expect(await screen.findByText(t.poll.readOnlyHint)).toBeInTheDocument();
    expect(screen.getByText(t.poll.tally(2, 1, 0))).toBeInTheDocument();
    expect(screen.queryByRole('group', { name: t.poll.yourVote(1) })).toBeNull();
    expect(screen.queryByRole('button', { name: t.toDraft.action })).toBeNull();
  });

  it('says that a vote on behalf is refused', async () => {
    refusals = { '/votes': problem(403, 'governance.vote_on_behalf') };
    protocol = voting();
    open();
    await loaded();
    fireEvent.click(await screen.findByRole('button', { name: t.poll.choice.for }));
    expect(await screen.findByRole('alert')).toHaveTextContent(t.refusal['governance.vote_on_behalf']!);
  });

  it('says that the vote closed meanwhile and shows the чернетка', async () => {
    refusals = { '/votes': problem(409, 'governance.poll_not_open') };
    protocol = voting();
    open();
    await loaded();
    const button = await screen.findByRole('button', { name: t.poll.choice.against });
    protocol = draft({ revision: 4, number: 34 });
    fireEvent.click(button);
    await screen.findByRole('complementary', { name: t.beforePdf.title });
    expect(screen.getByRole('alert')).toHaveTextContent(t.refusal['governance.poll_not_open']!);
    fireEvent.click(screen.getByRole('button', { name: t.lost.dismiss }));
    await waitFor(() => expect(screen.queryByRole('alert')).toBeNull());
  });

  it('says behind (i) that the vote is on a проєкт without a number', async () => {
    protocol = voting();
    open();
    await loaded();
    expect(screen.getByRole('heading', { name: t.poll.draftTitle })).toBeInTheDocument();
    expect(screen.getByText(t.poll.draftHint)).toBeInTheDocument();
    expect(screen.queryByText(/№/)).toBeNull();
  });

  it('returns to forming after a warning: the PDF void, the vote not counted', async () => {
    protocol = voting();
    open();
    await loaded();
    press(t.toDraft.action);
    const d = await screen.findByRole('dialog', { name: t.toDraft.title });
    expect(d).toHaveTextContent(t.toDraft.text(null));
    expect(writes).toEqual([]);
    press(t.toDraft.confirm, d);
    await screen.findByRole('complementary', { name: t.beforePdf.title });
    expect(writes[0]).toMatchObject({ path: `${protocolPath}/return-to-draft`, body: { protocol_revision: 3 } });
    const old = within(screen.getByRole('list', { name: t.earlier.title })).getByRole('listitem');
    expect(old).toHaveTextContent('Проєкт');
    expect(old).toHaveTextContent(t.earlier.voided);
    expect(within(old).getByRole('link')).toHaveAttribute('href', getDownloadFileUrl(association, 'pdf1'));
    expect(screen.getByText(t.earlier.round(1))).toBeInTheDocument();
  });

  it('keeps text typed before somebody else opened the vote', async () => {
    open();
    await loaded();
    type(t.text, 'Мій текст');
    protocol = voting({ revision: 9 });
    await reread();
    expect(await screen.findByRole('group', { name: t.lost.label })).toHaveTextContent('Мій текст');
    expect(document.body).not.toHaveTextContent('Живий текст');
  });
});

describe('outside чернетка', () => {
  const slot: DecisionSlot = {
    id: 's1',
    kind: 'counterparty',
    status: 'unconfirmed',
    values: [
      { id: 'v1', origin: 'human', amount_kopiyky: null, currency: null, text_value: 'ТОВ Зі Слота', date_value: null, date_end_value: null, person_member_id: null, source_document_id: null, source_fragment: null, assistant_turn_id: null, author_member_id: chairId, created_at: '2027-01-09T10:00:00Z' },
    ],
  };

  it('is read-only, shows the earlier слоти and leads to the registry when signed', async () => {
    protocol = draft({
      state: 'signed',
      number: 4,
      agenda_items: [item({ subject: 'Покрівля', description: 'Опис', documents: [linked()], fragments: [{ text: 'Затвердити з ' }, { slot: 's1' }], slots: [slot] })],
    });
    open();
    await loaded();
    expect(article()).toHaveTextContent('Затвердити з ТОВ Зі Слота');
    expect(article()).toHaveTextContent('Опис');
    expect(within(article()).getByRole('region', { name: uk.decisionSlot.kind.counterparty })).toBeInTheDocument();
    expect(within(article()).queryByRole('textbox')).toBeNull();
    expect(within(article()).queryByRole('button', { name: new RegExp(`${t.unlink}|${t.save}|${t.removeItem}|${t.pick}`) })).toBeNull();
    expect(screen.queryByRole('button', { name: t.addItem })).toBeNull();
    expect(screen.queryByRole('complementary', { name: t.beforePdf.title })).toBeNull();
    expect(screen.getByRole('link', { name: t.inRegistry })).toHaveAttribute('href', `/o/${association}/registry/${protocolId}`);
  });
});

describe('deleting a чернетка (AC-44)', () => {
  const remove = t.remove;
  const ask = async () => {
    await loaded();
    press(remove.action);
    return screen.findByRole('dialog');
  };

  it('asks first, then deletes it at the revision on screen and goes to the protocols, unsaved text or not', async () => {
    const router = open();
    await loaded();
    type(t.text, 'Мій текст');
    const dialog = await ask();
    expect(dialog).toHaveTextContent(remove.text);
    expect(writes).toEqual([]);
    refusals = { [protocolId]: new Response(null, { status: 204 }) };
    press(uk.confirmDelete.confirm, dialog);
    await waitFor(() => expect(router.state.location.pathname).toBe(listPath));
    expect(writes[0]).toMatchObject({ method: 'DELETE', revision: 3 });
  });

  it('says that the draft changed and deletes it at the next try', async () => {
    const router = open();
    const dialog = await ask();
    protocol = { ...protocol, revision: 8 };
    press(uk.confirmDelete.confirm, dialog);
    expect(await within(dialog).findByRole('alert')).toHaveTextContent(remove.changed);
    await waitFor(() => expect(client.getQueryData<{ data: Protocol }>(getGetProtocolQueryKey(association, protocolId))!.data.revision).toBe(8));
    refusals = { [protocolId]: new Response(null, { status: 204 }) };
    press(uk.confirmDelete.confirm, dialog);
    await waitFor(() => expect(router.state.location.pathname).toBe(listPath));
  });

  it('says nothing about numbers', async () => {
    open();
    expect((await ask()).textContent).not.toMatch(/номер/i);
  });

  it.each([
    ['a PDF', { print_copies: [copy({ voided_at: '2027-01-10T10:00:00Z' })] }],
    ['a poll round', { poll_rounds: [round({ closed_at: '2027-01-10T10:00:00Z' })] }],
  ])('is off with the reason once it had %s', async (_, change) => {
    protocol = draft(change);
    open();
    await loaded();
    const button = screen.getByRole('button', { name: remove.action });
    expect(button).toHaveAttribute('aria-disabled', 'true');
    expect(button).toHaveAccessibleDescription(remove.blocked);
  });
});

describe('«Завершити голосування» (AC-115, AC-104, AC-106)', () => {
  const voting = (over: Partial<PollRound> = {}) => draft({ state: 'ready_for_vote', print_copies: [copy()], poll_rounds: [round(over)] });
  const dialog = async () => {
    press(t.finish.action);
    return screen.findByRole('dialog', { name: t.finish.title });
  };

  it('asks, warns of who has not voted, shows progress, then the number, the final PDF and the closed vote', async () => {
    protocol = voting({ members_not_voted: 2 });
    let answer = () => {};
    const held = new Promise<void>((resolve) => (answer = resolve));
    open();
    await loaded();
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        if (String(input).endsWith('/finish')) await held;
        return fakeApi(input, init);
      }),
    );
    const elsewhere = [getListProtocolsQueryKey(association), getGetAssociationSettingsQueryKey(association)];
    for (const key of elsewhere) client.setQueryData(key, { data: { items: [] } });
    const d = await dialog();
    expect(d).toHaveTextContent(t.finish.text);
    expect(d).toHaveTextContent(t.finish.notVoted(2));
    expect(writes).toEqual([]);
    press(t.finish.confirm, d);
    const busy = await within(d).findByRole('button', { name: t.finish.pending });
    expect(busy).toBeDisabled();
    fireEvent.keyDown(d, { key: 'Escape' });
    expect(screen.getByRole('dialog')).toBeInTheDocument();
    answer();
    expect(await screen.findByRole('region', { name: t.signing.pdf })).toBeInTheDocument();
    expect(writes).toHaveLength(1);
    expect(writes[0]).toMatchObject({ method: 'POST', path: `${protocolPath}/poll-rounds/1/finish`, body: { protocol_revision: 3 } });
    expect(screen.getByText(uk.protocol.state.ready_for_signing)).toBeInTheDocument();
    expect(screen.getByText(uk.registry.number(34))).toBeInTheDocument();
    expect(screen.getByRole('link', { name: uk.documents.download })).toHaveAttribute('href', getDownloadFileUrl(association, 'pdf2'));
    expect(screen.getByRole('heading', { name: t.poll.title })).toBeInTheDocument();
    expect(screen.queryByRole('group', { name: t.poll.yourVote(1) })).toBeNull();
    expect(screen.queryByRole('textbox')).toBeNull();
    // The list and the first number of the settings are read again.
    for (const key of elsewhere) expect(client.getQueryState(key)?.isInvalidated).toBe(true);
    // The voted round counts; the preview is void.
    expect(screen.queryByText(t.earlier.round(1))).toBeNull();
    expect(within(screen.getByRole('list', { name: t.earlier.title })).getByRole('listitem')).toHaveTextContent('Проєкт');
  });

  it('says nothing about missing votes when everybody voted', async () => {
    protocol = voting();
    open();
    await loaded();
    expect(await dialog()).not.toHaveTextContent(t.finish.notVoted(0));
  });

  it.each(['auditor', null] as const)('has no button for %s', async (who) => {
    position = who;
    protocol = voting();
    open();
    await loaded();
    expect(screen.queryByRole('button', { name: t.finish.action })).toBeNull();
  });

  it.each([
    [409, 'governance.storage_moving', t.refusal['governance.storage_moving']!],
    [409, 'governance.poll_not_open', t.finish.refusal['governance.poll_not_open']!],
    [409, 'governance.draft_revision_conflict', t.finish.refusal['governance.draft_revision_conflict']!],
    [409, 'governance.transition_not_allowed', t.finish.refusal['governance.transition_not_allowed']!],
    [409, 'governance.protocol_locked', t.refusal['governance.protocol_locked']!],
    [409, 'governance.drive_not_connected', uk.storage.notConnected],
    [503, 'governance.storage_unavailable', t.refusal['governance.storage_unavailable']!],
  ])('words the refusal %i %s', async (status, code, text) => {
    refusals = { '/finish': problem(status, code) };
    protocol = voting();
    open();
    await loaded();
    const d = await dialog();
    press(t.finish.confirm, d);
    expect(await within(d).findByRole('alert')).toHaveTextContent(text);
    expect(document.body).not.toHaveTextContent('SERVER');
  });

  it.each([
    ['the vote is still open', false, t.finish.cutOpen],
    ['it was finished', true, t.finish.cutDone],
  ])('after a lost connection reads the protocol and says that %s', async (_, made, text) => {
    protocol = voting();
    open();
    await loaded();
    vi.stubGlobal(
      'fetch',
      vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
        if (!String(input).endsWith('/finish')) return fakeApi(input, init);
        if (made) void fakeApi(input, init);
        return Promise.reject(new TypeError('Failed to fetch'));
      }),
    );
    press(t.finish.confirm, await dialog());
    expect(await screen.findByText(text)).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).toBeNull();
  });
});

describe('готовий до підпису (AC-103, AC-106, AC-116, AC-117)', () => {
  const signing = () =>
    draft({
      state: 'ready_for_signing',
      number: 34,
      agenda_items: [item({ subject: 'Покрівля', fragments: [{ text: 'Живий текст' }] })],
      print_copies: [finalCopy()],
      poll_rounds: [round({ closed_at: '2027-01-10T12:00:00Z', closed_by_member_id: chairId, members_not_voted: null, items: [tallied(itemId, [vote(chairId, 'for')])] })],
    });
  const dialog = async () => {
    press(t.date.change);
    return screen.findByRole('dialog', { name: t.date.title });
  };
  const choose = (d: HTMLElement, value: string) => fireEvent.change(within(d).getByLabelText(uk.protocols.dialog.date), { target: { value } });
  const saveButton = (d: HTMLElement) => within(d).getByRole('button', { name: t.save });

  it.each(['auditor', null] as const)('shows the number, the PDF and the vote to %s, without any action', async (who) => {
    position = who;
    protocol = signing();
    open();
    await loaded();
    expect(screen.getByText(uk.registry.number(34))).toBeInTheDocument();
    expect(screen.getByRole('region', { name: t.signing.pdf })).toBeInTheDocument();
    expect(screen.getByText(t.poll.tally(1, 0, 0))).toBeInTheDocument();
    expect(document.body).not.toHaveTextContent('Живий текст');
    for (const name of [t.number.change, t.date.change, t.toDraft.action, t.finish.action]) expect(screen.queryByRole('button', { name })).toBeNull();
  });

  it('returns to forming with a warning that the number is released', async () => {
    protocol = signing();
    open();
    await loaded();
    press(t.toDraft.action);
    const d = await screen.findByRole('dialog', { name: t.toDraft.title });
    expect(d).toHaveTextContent(t.toDraft.text(34));
    press(t.toDraft.confirm, d);
    await screen.findByRole('complementary', { name: t.beforePdf.title });
    expect(screen.queryByText(uk.registry.number(34))).toBeNull();
  });

  it('saves a new date only after the answer about it, with no warnings that do not apply', async () => {
    let answer = () => {};
    const held = new Promise<void>((resolve) => (answer = resolve));
    dateChange = async () => {
      await held;
      return json(200, { board_differs: false, date_in_texts: false, typed_date_in_texts: false });
    };
    protocol = signing();
    open();
    await loaded();
    const d = await dialog();
    expect(d).toHaveTextContent(t.date.hint);
    expect(d).toHaveTextContent(t.newPdf);
    expect(saveButton(d)).toBeDisabled();
    expect(saveButton(d)).toHaveAccessibleDescription(t.date.same);
    choose(d, '2027-01-14');
    expect(saveButton(d)).toBeDisabled();
    expect(saveButton(d)).toHaveAccessibleDescription(t.date.checking);
    answer();
    await waitFor(() => expect(saveButton(d)).toBeEnabled());
    for (const warning of [t.date.board, t.date.inText, t.date.typed]) expect(d).not.toHaveTextContent(warning);
    fireEvent.click(saveButton(d));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(writes[0]).toMatchObject({ method: 'PUT', path: `${protocolPath}/date`, body: { protocol_revision: 3, meeting_date: '2027-01-14' } });
    expect(screen.getByText(t.meeting(formatDate('2027-01-14')))).toBeInTheDocument();
  });

  it.each(['board_differs', 'date_in_texts', 'typed_date_in_texts'] as const)('shows the warning of %s alone', async (flag) => {
    const words = { board_differs: t.date.board, date_in_texts: t.date.inText, typed_date_in_texts: t.date.typed };
    dateChange = () => json(200, { board_differs: false, date_in_texts: false, typed_date_in_texts: false, [flag]: true });
    protocol = signing();
    open();
    await loaded();
    const d = await dialog();
    choose(d, '2027-01-14');
    await waitFor(() => expect(within(d).getByRole('status')).toHaveTextContent(words[flag]));
    expect(within(d).getByRole('status').textContent).toBe(words[flag]);
  });

  it('says that the check failed and tries again', async () => {
    dateChange = () => problem(500, 'system.internal');
    protocol = signing();
    open();
    await loaded();
    const d = await dialog();
    choose(d, '2027-01-14');
    expect(await within(d).findByRole('alert')).toHaveTextContent(t.date.checkFailed);
    expect(saveButton(d)).toBeDisabled();
    dateChange = () => json(200, { board_differs: false, date_in_texts: false, typed_date_in_texts: false });
    press(uk.association.retry, d);
    await waitFor(() => expect(saveButton(d)).toBeEnabled());
  });

  it('after a conflict says the saved date and saves on top', async () => {
    protocol = signing();
    open();
    await loaded();
    const d = await dialog();
    choose(d, '2027-01-14');
    await waitFor(() => expect(saveButton(d)).toBeEnabled());
    protocol = { ...protocol, revision: 8 };
    const checks = vi.fn(dateChange);
    dateChange = checks;
    fireEvent.click(saveButton(d));
    expect(await within(d).findByRole('alert')).toHaveTextContent(t.date.stale(formatDate('2027-01-12')));
    expect(checks).toHaveBeenCalledTimes(1);
    await waitFor(() => expect(saveButton(d)).toBeEnabled());
    fireEvent.click(saveButton(d));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(writes.map((w) => w.revision)).toEqual([3, 8]);
  });

  it.each([
    [409, 'governance.storage_moving', t.refusal['governance.storage_moving']!],
    [409, 'governance.transition_not_allowed', t.date.refusal['governance.transition_not_allowed']!],
    [409, 'governance.drive_not_connected', uk.storage.notConnected],
    [503, 'governance.storage_unavailable', t.refusal['governance.storage_unavailable']!],
  ])('words the refusal of a date %i %s', async (status, code, text) => {
    refusals = { '/date': problem(status, code) };
    protocol = signing();
    open();
    await loaded();
    const d = await dialog();
    choose(d, '2027-01-14');
    await waitFor(() => expect(saveButton(d)).toBeEnabled());
    fireEvent.click(saveButton(d));
    expect(await within(d).findByRole('alert')).toHaveTextContent(text);
  });

  it('gives no advice while nothing can be changed', async () => {
    renumbering = { items: [], out_of_order: true };
    protocol = signing();
    open();
    await loaded();
    await waitFor(() => expect(client.getQueryState(getGetProtocolRenumberingQueryKey(association))?.status).toBe('success'));
    expect(screen.queryByText(t.renumber.advice)).toBeNull();
  });

  it('advises with a link to the list when the numbers do not follow the dates', async () => {
    renumbering = { items: [{ protocol_id: protocolId, protocol_revision: 3, meeting_date: '2027-01-12', old_number: 34, new_number: 33 }], out_of_order: true };
    protocol = signing();
    open();
    await loaded();
    expect(await screen.findByText(t.renumber.advice)).toBeInTheDocument();
    expect(screen.getByRole('link', { name: t.renumber.toList })).toHaveAttribute('href', listPath);
  });

  it.each([
    ['nothing would change', []],
    ['there is only a gap', [{ protocol_id: protocolId, protocol_revision: 3, meeting_date: '2027-01-12', old_number: 34, new_number: 31 }]],
  ])('gives no advice when %s', async (_, items) => {
    renumbering = { items, out_of_order: false };
    protocol = signing();
    open();
    await loaded();
    await waitFor(() => expect(client.isFetching()).toBe(0));
    expect(screen.queryByText(t.renumber.advice)).toBeNull();
  });
});

describe('a refusal whose control is gone from the page', () => {
  const voting = () => draft({ state: 'ready_for_vote', print_copies: [copy()], poll_rounds: [round()] });
  const signing = () => draft({ state: 'ready_for_signing', number: 34, print_copies: [finalCopy()] });
  const shownAlone = async (text: string) => {
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    await waitFor(() => expect(screen.getAllByRole('alert').map((a) => a.textContent)).toEqual([text + t.lost.dismiss]));
  };
  const dismiss = async () => {
    press(t.lost.dismiss);
    await waitFor(() => expect(screen.queryByRole('alert')).toBeNull());
  };

  it.each([
    ['the vote was closed', 'governance.poll_not_open', draft({ revision: 4 })],
    ['somebody else finished it', 'governance.draft_revision_conflict', draft({ revision: 4, state: 'ready_for_signing', number: 34 })],
  ])('says why the vote was not finished when %s', async (_, code, after) => {
    refusals = { '/finish': problem(409, code) };
    protocol = voting();
    open();
    await loaded();
    press(t.finish.action);
    const d = await screen.findByRole('dialog', { name: t.finish.title });
    protocol = after;
    press(t.finish.confirm, d);
    await shownAlone(t.finish.refusal[code]!);
    await dismiss();
  });

  it.each([
    ['number', t.number.change, t.number.title, t.number.refusal],
    ['date', t.date.change, t.date.title, t.date.refusal],
  ] as const)('says why the %s was not changed and does not reopen the dialog later', async (what, button, title, words) => {
    refusals = { [`/${what}`]: problem(409, 'governance.transition_not_allowed') };
    protocol = signing();
    open();
    await loaded();
    press(button);
    const d = await screen.findByRole('dialog', { name: title });
    if (what === 'date') fireEvent.change(within(d).getByLabelText(uk.protocols.dialog.date), { target: { value: '2027-01-14' } });
    else fireEvent.change(within(d).getByRole('textbox', { name: title }), { target: { value: '12' } });
    await waitFor(() => expect(within(d).getByRole('button', { name: t.save })).toBeEnabled());
    protocol = draft({ revision: 4 });
    press(t.save, d);
    await shownAlone(words['governance.transition_not_allowed']!);
    protocol = { ...signing(), revision: 9 };
    await reread();
    expect(await screen.findByRole('button', { name: button })).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).toBeNull();
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it('says why the protocol was not returned to forming', async () => {
    refusals = { '/return-to-draft': problem(409, 'governance.protocol_locked') };
    protocol = signing();
    open();
    await loaded();
    press(t.toDraft.action);
    const d = await screen.findByRole('dialog', { name: t.toDraft.title });
    protocol = draft({ revision: 4, state: 'signed', number: 34 });
    press(t.toDraft.confirm, d);
    await shownAlone(t.refusal['governance.protocol_locked']!);
    await dismiss();
  });

  it('sends a return to forming without a session to the sign-in', async () => {
    refusals = { '/return-to-draft': problem(401, 'identity.session_required') };
    protocol = signing();
    const router = open();
    await loaded();
    press(t.toDraft.action);
    press(t.toDraft.confirm, await screen.findByRole('dialog', { name: t.toDraft.title }));
    await waitFor(() => expect(router.state.location.pathname).toBe('/sign-in'));
  });

  it('says why the vote was not started when somebody else started it', async () => {
    refusals = { '/poll-rounds': problem(409, 'governance.draft_revision_conflict') };
    open();
    await loaded();
    protocol = { ...voting(), revision: 4 };
    press(t.beforePdf.prepare);
    await screen.findByRole('region', { name: t.poll.pdf });
    await shownAlone(t.beforePdf.refusal['governance.draft_revision_conflict']!);
    await dismiss();
  });

  it('shows only the typed text of an item once the protocol is готовий до підпису', async () => {
    open();
    await loaded();
    type(t.text, 'Мій текст');
    protocol = draft({ revision: 9, state: 'ready_for_signing', number: 34, print_copies: [finalCopy()], agenda_items: [item({ documents: [linked()] })] });
    await reread();
    const reduced = await screen.findByRole('region', { name: t.item(1) });
    expect(reduced).toHaveTextContent('Мій текст');
    expect(screen.queryByRole('article')).toBeNull();
  });
});

const sum = (kopiyky: number) => formatUah(kopiyky / 100);
const field = () => within(article()).getByLabelText<HTMLTextAreaElement>(t.text);
// Found behind an open window too.
const shown = () => screen.getByRole('group', { name: t.asShown, hidden: true });
const save = () => press(t.saveItem(1));
const options = () => within(within(article()).getByLabelText(t.insert)).getAllByRole('option').slice(1).map((o) => o.textContent);
const insert = (label: RegExp) => {
  const select = within(article()).getByLabelText<HTMLSelectElement>(t.insert);
  const option = within(select).getByRole<HTMLOptionElement>('option', { name: label });
  fireEvent.change(select, { target: { value: option.value } });
  press(t.insertDo, article());
};
const squeeze = (s: string) => s.replace(/\s/g, ' ');
const withText = (fragments: AgendaItem['fragments'], over: Partial<AgendaItemDocument> = {}) => {
  protocol = draft({ agenda_items: [item({ fragments, documents: [linked(over)] })] });
};
const values: AgendaItem['fragments'] = [{ text: 'Суму ' }, { document: linkId, field: 'total' }, { text: ' головує ' }, { meeting: 'chair' }];
const valuesText = 'Суму [Кошторис № 14: Сума до сплати] головує [Засідання: Головуючий]';

describe('the values in the decision text (AC-59, AC-60, AC-61, AC-65)', () => {
  it('shows values as named tokens and the real ones under them; nothing typed leaves nothing to save', async () => {
    withText(values);
    const router = open();
    await loaded();
    expect(field()).toHaveValue(valuesText);
    expect(shown()).toHaveTextContent(squeeze(`Суму ${sum(5130000)} головує Тестовий Голова`));
    fireEvent.click(screen.getAllByRole('link', { name: uk.nav.protocols })[0]!);
    await waitFor(() => expect(router.state.location.pathname).toBe(listPath));
  });

  it('inserts at the cursor, leaves the cursor after the value and saves fragments', async () => {
    withText([{ text: 'Суму  затвердити' }]);
    open();
    await loaded();
    field().focus();
    field().setSelectionRange(5, 5);
    fireEvent.select(field());
    insert(/Кошторис № 14: Сума до сплати/);
    const token = '[Кошторис № 14: Сума до сплати]';
    expect(field()).toHaveValue(`Суму ${token} затвердити`);
    expect(field()).toHaveFocus();
    expect(field().selectionStart).toBe(5 + token.length);
    save();
    await waitFor(() => expect(writes).toHaveLength(1));
    expect(writes[0]!.body!.fragments).toEqual([{ text: 'Суму ' }, { document: linkId, field: 'total' }, { text: ' затвердити' }]);
  });

  it('inserts at the end when the text never had the cursor', async () => {
    withText([{ text: 'Дата ' }]);
    open();
    await loaded();
    insert(/Засідання: Дата/);
    expect(field()).toHaveValue('Дата [Засідання: Дата]');
  });

  it('offers only what the cards and the meeting have, and says which card has nothing', async () => {
    const bare = { net: amount(null), vat: amount(null), total: amount(null), number: null, counterparty: null, counterparty_code: null, document_date: null };
    protocol = draft({
      meeting: { ...draft().meeting, chair_board_member_id: null },
      agenda_items: [
        item({
          documents: [
            linked({ document: libraryDocument(docId, '14', { vat: amount(null), net: amount(null), counterparty: null, counterparty_code: null, document_date: null }) }),
            linked({ id: 'link-2', document: libraryDocument('d2', '15', bare) }),
          ],
        }),
      ],
    });
    open();
    await loaded();
    expect(options()).toEqual(
      [
        t.option('Кошторис № 14: Сума до сплати', sum(5130000)),
        t.option('Кошторис № 14: Номер', '14'),
        t.option('Засідання: Дата', formatDate('2027-01-12')),
      ],
    );
    expect(within(article()).getByText(t.noValues(documentTitle(protocol.agenda_items[0]!.documents[1]!.document)))).toBeInTheDocument();
  });

  it('says in sight which cards have no values and leads to each, keeping unsaved text', async () => {
    const bare = { net: amount(null), vat: amount(null), total: amount(null), number: null, counterparty: null, counterparty_code: null, document_date: null, amounts_state: 'no_card' as const };
    const without = (id: string, number: string, link: string) => linked({ id: link, document: libraryDocument(id, number, bare) });
    protocol = draft({ agenda_items: [item({ documents: [without(docId, '14', linkId), without('d2', '15', 'link-2')] })] });
    const router = open();
    await loaded();
    const notes = screen.getAllByRole('note');
    expect(notes).toHaveLength(2);
    expect(notes[0]).toHaveTextContent(t.noValues(documentTitle(protocol.agenda_items[0]!.documents[0]!.document)));
    expect(notes[1]).toHaveTextContent(t.noValues(documentTitle(protocol.agenda_items[0]!.documents[1]!.document)));
    const link = within(notes[0]!).getByRole('link', { name: t.checkCardOf(documentTitle(protocol.agenda_items[0]!.documents[0]!.document)) });
    expect(link).toHaveTextContent(t.checkCard);
    expect(link).toHaveAttribute('href', `/o/${association}/documents/${docId}?protocol=${protocolId}`);
    expect(within(notes[1]!).getByRole('link', { name: t.checkCardOf(documentTitle(protocol.agenda_items[0]!.documents[1]!.document)) })).toBeInTheDocument();

    type(t.text, 'Мій текст');
    fireEvent.click(link);
    press(t.leave.stay, await screen.findByRole('dialog', { name: t.leave.title }));
    expect(router.state.location.pathname).toBe(`${listPath}/${protocolId}`);
    expect(screen.getByLabelText(t.text)).toHaveValue('Мій текст');
  });

  it('shows an example in the empty field and keeps the rule in the hint once there is text', async () => {
    open();
    await loaded();
    expect(screen.getByLabelText(t.text)).toHaveAttribute('placeholder', t.textExample);
    type(t.text, 'Мій текст');
    expect(within(article()).getByText(t.textHint)).toBeInTheDocument();
    expect(t.textHint).toContain('суму не набирайте');
  });

  it('inserts a sum in words when «словами» is ticked, and in digits without it (AC-105)', async () => {
    withText([{ text: 'Сума ' }]);
    open();
    await loaded();
    const box = () => within(article()).queryByRole('checkbox', { name: t.insertWords });
    expect(box()).not.toBeInTheDocument();
    const select = within(article()).getByLabelText<HTMLSelectElement>(t.insert);
    const pick = () => fireEvent.change(select, { target: { value: within(select).getByRole<HTMLOptionElement>('option', { name: /Сума до сплати/ }).value } });
    pick();
    fireEvent.click(box()!);
    press(t.insertDo, article());
    expect(field()).toHaveValue('Сума [Кошторис № 14: Сума до сплати, словами]');
    expect(shown()).toHaveTextContent(squeeze(`${sum(5130000)} (п'ятдесят одна тисяча триста гривень 00 копійок)`));
    pick();
    expect(box()).not.toBeChecked();
    press(t.insertDo, article());
    expect(field()).toHaveValue('Сума [Кошторис № 14: Сума до сплати, словами][Кошторис № 14: Сума до сплати]');
    save();
    await waitFor(() => expect(writes).toHaveLength(1));
    expect(JSON.stringify(writes[0])).toContain(JSON.stringify([{ text: 'Сума ' }, { document: linkId, field: 'total', in_words: true }, { document: linkId, field: 'total' }]));
  });

  it('keeps «Вставити» inactive with a reason until a value is chosen', async () => {
    open();
    await loaded();
    // The meeting date is always there.
    expect(options()).toEqual([t.option('Засідання: Дата', formatDate('2027-01-12')), t.option('Засідання: Головуючий', 'Тестовий Голова')]);
    expect(within(article()).getByRole('button', { name: t.insertDo })).toBeDisabled();
    expect(within(article()).getByText(t.chooseFirst)).toBeInTheDocument();
  });

  it('marks an unconfirmed sum, a missing value and a sum typed by hand', async () => {
    withText(
      [{ text: 'Аванс 15 000 грн і ' }, { document: linkId, field: 'total' }, { text: ' ' }, { document: linkId, field: 'counterparty' }],
      { document: libraryDocument(docId, '14', { amounts_state: 'needs_review', counterparty: null }) },
    );
    open();
    await loaded();
    expect(shown()).toHaveTextContent(t.unconfirmed);
    expect(shown()).toHaveTextContent(t.missingValue);
    expect(shown().querySelector('mark')).toHaveTextContent('15 000 грн');
    expect(within(article()).getByText(t.typedSum('«15 000 грн»'))).toBeInTheDocument();
  });

  it('removes the whole value when an edit cuts into its token, and leaves the cursor in its place', async () => {
    withText(values);
    open();
    await loaded();
    const end = valuesText.indexOf(']');
    field().focus();
    fireEvent.change(field(), { target: { value: valuesText.slice(0, end) + valuesText.slice(end + 1), selectionStart: end, selectionEnd: end } });
    expect(field()).toHaveValue('Суму  головує [Засідання: Головуючий]');
    expect(field().selectionStart).toBe(5);
    save();
    await waitFor(() => expect(writes).toHaveLength(1));
    expect(writes[0]!.body!.fragments).toEqual([{ text: 'Суму  головує ' }, { meeting: 'chair' }]);
  });

  it('says that the text holds a value of a document that is no longer in the item', async () => {
    withText(values);
    refusals = { '/wording': problem(422, undefined, ['/fragments/1']) };
    open();
    await loaded();
    fireEvent.change(field(), { target: { value: `${valuesText} моє` } });
    patch(itemId, { documents: [] });
    await reread();
    await waitFor(() => expect(screen.queryByText('Кошторис № 14')).toBeNull());
    save();
    expect(await screen.findByText(t.goneValue)).toBeInTheDocument();
    expect(screen.queryByText(t.fieldErrors.fragments!)).toBeNull();
  });

  it('keeps the meaning of a token when the document is renamed while somebody types', async () => {
    withText(values);
    open();
    await loaded();
    fireEvent.change(field(), { target: { value: `${valuesText}.` } });
    patch(itemId, { documents: [linked({ document: libraryDocument(docId, '99') })] });
    await reread();
    await screen.findByText('Кошторис № 99');
    expect(field()).toHaveValue(`${valuesText}.`);
    fireEvent.change(field(), { target: { value: `${valuesText}!` } });
    save();
    await waitFor(() => expect(writes).toHaveLength(1));
    expect(writes[0]!.body!.fragments).toEqual([...values, { text: '!' }]);
  });
});

describe('changing a sum from the protocol (AC-62)', () => {
  const window_ = async () => {
    fireEvent.click(within(shown()).getByRole('button', { name: /Кошторис № 14: Сума до сплати/ }));
    const dialog = await screen.findByRole('dialog', { name: t.sumWindow.title('Кошторис № 14') });
    await within(dialog).findByLabelText(uk.documents.amount.total);
    return dialog;
  };
  const otherUse = { protocol_id: '00000000-0000-7000-8000-00000000a002', meeting_date: '2027-03-03', state: 'draft' as const };
  const setup = () => {
    stored = { ...libraryDocument(docId, '14', { subject: 'Насос', description: 'Опис' }), used_in: [{ protocol_id: protocolId, meeting_date: '2027-01-12', state: 'draft' }, otherUse] };
    withText(values, { document: stored });
  };

  it('warns, says what the text shows, names the other protocols, and closing sends nothing', async () => {
    setup();
    open();
    await loaded();
    fireEvent.change(field(), { target: { value: `${valuesText}.` } });
    const d = await window_();
    const warning = within(d).getByRole('note');
    expect(warning).toHaveTextContent(t.sumWindow.warning);
    expect(d).toHaveAccessibleDescription(t.sumWindow.warning);
    expect(within(d).getByText(squeeze(t.sumWindow.now(sum(5130000))), { exact: false })).toBeInTheDocument();
    expect(within(d).getByRole('link', { name: t.sumWindow.openCard })).toHaveAttribute('href', `/o/${association}/documents/${docId}?protocol=${protocolId}`);
    expect(d).toHaveTextContent(t.sumWindow.drafts);
    expect(within(d).getByRole('link', { name: formatDate('2027-03-03') })).toBeInTheDocument();
    expect(within(d).queryByRole('link', { name: formatDate('2027-01-12') })).toBeNull();
    type(uk.documents.amount.total, '1', d);
    press(t.sumWindow.close, d);
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(cardWrites).toEqual([]);
    expect(writes).toEqual([]);
    expect(field()).toHaveValue(`${valuesText}.`);
  });

  it('saves the whole card, confirms all sums at once, and the text shows the new sum', async () => {
    setup();
    open();
    await loaded();
    fireEvent.change(field(), { target: { value: `${valuesText}.` } });
    const d = await window_();
    type(uk.documents.amount.net, '50 000', d);
    type(uk.documents.amount.vat, '10 000', d);
    type(uk.documents.amount.total, '60 000', d);
    press(uk.documents.save, d);
    await waitFor(() => expect(cardWrites).toHaveLength(1));
    expect(cardWrites[0]!.body).toEqual({
      card_revision: 2,
      reading_id: null,
      kind: 'estimate',
      number: '14',
      document_date: '2027-01-08',
      counterparty: 'ТОВ Тест Сервіс', counterparty_code: null,
      subject: 'Насос',
      due_text: null,
      description: 'Опис',
      net_kopiyky: 5000000,
      vat_kopiyky: 1000000,
      total_kopiyky: 6000000,
    });
    const button = within(d).getByRole('button', { name: uk.documents.confirm });
    await waitFor(() => expect(button).toBeEnabled());
    fireEvent.click(button);
    await waitFor(() => expect(within(d).queryByRole('button', { name: uk.documents.confirm })).toBeNull());
    expect(cardWrites.slice(1).map((w) => w.body)).toEqual([{ card_revision: 3, amount: 'all' }]);
    await waitFor(() => expect(shown()).toHaveTextContent(squeeze(sum(6000000))));
    press(t.sumWindow.close, d);
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(field()).toHaveValue(`${valuesText}.`);
  });

  it('keeps the reading of the card when a sum is changed here (AC-72)', async () => {
    setup();
    stored = { ...stored, card: { ...stored.card, reading_id: 'reading-1' } };
    open();
    await loaded();
    const d = await window_();
    type(uk.documents.amount.total, '60 000', d);
    press(uk.documents.save, d);
    await waitFor(() => expect(cardWrites).toHaveLength(1));
    expect(cardWrites[0]!.body).toMatchObject({ reading_id: 'reading-1' });
  });

  it('keeps what was typed after a conflict until the current card is asked for', async () => {
    setup();
    open();
    await loaded();
    const d = await window_();
    type(uk.documents.amount.total, '60 000', d);
    stored = { ...stored, card: { ...stored.card, revision: 9, total: amount(7000000) } };
    press(uk.documents.save, d);
    expect(await within(d).findByRole('alert')).toHaveTextContent(uk.documents.refusal['governance.document_card_conflict']!);
    expect(within(d).getByLabelText(uk.documents.amount.total)).toHaveValue('60 000');
    press(uk.documents.loadCurrent, d);
    await waitFor(() => expect(within(d).getByLabelText<HTMLInputElement>(uk.documents.amount.total).value.replace(/\s/g, '')).toBe('70000,00'));
    expect(within(d).queryByRole('alert')).toBeNull();
  });

  it.each([
    [problem(409, 'governance.document_superseded'), uk.documents.refusal['governance.document_superseded']!],
    [problem(403, 'identity.association_disabled'), uk.association.disabled('SERVER DETAIL')],
    [problem(500, 'system.internal'), uk.documents.failed],
  ])('words a refused save and keeps what was typed (%#)', async (refusal, text) => {
    setup();
    cardRefused = refusal;
    open();
    await loaded();
    const d = await window_();
    type(uk.documents.amount.total, '60 000', d);
    press(uk.documents.save, d);
    expect(await within(d).findByRole('alert')).toHaveTextContent(text);
    expect(within(d).getByLabelText(uk.documents.amount.total)).toHaveValue('60 000');
  });

  it('shows a refused amount at its field', async () => {
    setup();
    cardRefused = problem(422, undefined, ['/total_kopiyky']);
    open();
    await loaded();
    const d = await window_();
    type(uk.documents.amount.total, '60 000', d);
    press(uk.documents.save, d);
    expect(await within(d).findByText(uk.documents.fieldErrors.total_kopiyky!)).toBeInTheDocument();
  });
});

describe('typed text somebody else’s change would take away', () => {
  const typeAll = () => {
    type(t.subject, 'Моя назва');
    type(t.description, 'Мій опис');
    fireEvent.change(field(), { target: { value: `${valuesText} моє` } });
  };
  const kept = async (why: string) => {
    const group = await screen.findByRole('group', { name: t.lost.label });
    expect(screen.getByText(why)).toBeInTheDocument();
    expect(group).toHaveTextContent('Моя назва');
    expect(group).toHaveTextContent('Мій опис');
    expect(group).toHaveTextContent(squeeze(`Суму ${sum(5130000)} головує Тестовий Голова моє`));
    expect(screen.queryByRole('textbox')).toBeNull();
    press(t.lost.dismiss);
    await waitFor(() => expect(screen.queryByRole('group', { name: t.lost.label })).toBeNull());
    expect(writes).toEqual([]);
  };

  it('stays on the screen when the item is deleted', async () => {
    withText(values);
    open();
    await loaded();
    typeAll();
    protocol = { ...protocol, revision: 9, agenda_items: [] };
    await reread();
    await kept(t.lost.deleted);
    expect(screen.queryByRole('article')).toBeNull();
  });

  it('stays on the screen when the protocol leaves чернетка', async () => {
    withText(values);
    open();
    await loaded();
    typeAll();
    protocol = { ...protocol, revision: 9, state: 'ready_for_signing' };
    await reread();
    await kept(t.lost.locked);
  });
});

describe('the three texts of an item (AC-95)', () => {
  const box = (name: string) => screen.getByRole('textbox', { name }) as HTMLTextAreaElement;
  const save = () => press(t.saveItem(1));
  const three = {
    report_fragments: [{ text: 'Звіт ' }, { document: linkId, field: 'number' as const }],
    motion_fragments: [{ text: 'Пропозиція' }],
    fragments: [{ text: 'Рішення' }],
  };

  it('shows and saves «Розгляд», «Запропонував» and «Вирішили» as one wording', async () => {
    open();
    await loaded();
    type(t.report, 'Насос зламався');
    type(t.motion, 'Замінити насос');
    type(t.text, 'Замінити');
    save();
    await waitFor(() => expect(writes).toHaveLength(1));
    expect(writes[0]!.body).toMatchObject({
      report_fragments: [{ text: 'Насос зламався' }],
      motion_fragments: [{ text: 'Замінити насос' }],
      fragments: [{ text: 'Замінити' }],
      proposal_id: null,
    });
    await waitFor(() => expect(screen.queryByText(t.saving)).toBeNull());
    expect(box(t.report)).toHaveValue('Насос зламався');
    expect(box(t.motion)).toHaveValue('Замінити насос');
  });

  it('offers the values in an empty «Розгляд» once it is written in, under names of its own', async () => {
    protocol = draft({ agenda_items: [item({ documents: [linked({ document: libraryDocument(docId, '14', { counterparty_code: '00000000' }) })] })] });
    open();
    await loaded();
    expect(screen.queryByLabelText(t.insertInto(t.report))).toBeNull();
    fireEvent.focus(box(t.report));
    fireEvent.change(screen.getByLabelText(t.insertInto(t.report)), { target: { value: '[Кошторис № 14: ЄДРПОУ]' } });
    press(t.insertDoInto(t.report));
    expect(box(t.report)).toHaveValue('[Кошторис № 14: ЄДРПОУ]');
    expect(screen.getByRole('group', { name: t.asShownOf(t.report) })).toHaveTextContent('00000000');
  });

  it.each([t.report, t.motion])('keeps «%s» typed over somebody else’s wording until asked, and shows the saved one', async (name) => {
    protocol = draft({ agenda_items: [item()] });
    open();
    await loaded();
    type(name, 'Моє');
    patch(itemId, { report_fragments: [{ text: 'Чужий звіт' }], motion_fragments: [{ text: 'Чужа пропозиція' }], wording_revised_at: '2027-01-09T12:00:00Z' });
    protocol = { ...protocol, revision: 8 };
    await reread();
    const saved = await screen.findByRole('group', { name: t.saved });
    expect(saved).toHaveTextContent('Чужий звіт');
    expect(saved).toHaveTextContent('Чужа пропозиція');
    save();
    expect(writes).toEqual([]);
    expect(box(name)).toHaveValue('Моє');
    press(t.takeSaved);
    expect(box(t.report)).toHaveValue('Чужий звіт');
    expect(box(t.motion)).toHaveValue('Чужа пропозиція');
  });

  it('keeps all three to be copied when the item is deleted', async () => {
    open();
    await loaded();
    type(t.report, 'Мій звіт');
    type(t.motion, 'Моя пропозиція');
    protocol = { ...protocol, revision: 9, agenda_items: [] };
    await reread();
    const lost = await screen.findByRole('group', { name: t.lost.label });
    expect(lost).toHaveTextContent('Мій звіт');
    expect(lost).toHaveTextContent('Моя пропозиція');
  });

  it('shows them read-only, and no empty «Розгляд» or «Запропонував»', async () => {
    protocol = draft({ state: 'signed', agenda_items: [item({ ...three, documents: [linked()] }), item({ id: secondId, position: 2, fragments: [{ text: 'Старий текст' }] })] });
    open();
    await loaded();
    const [full, old] = screen.getAllByRole('article') as [HTMLElement, HTMLElement];
    expect(within(full).getByRole('heading', { name: t.report })).toBeInTheDocument();
    expect(full).toHaveTextContent('Звіт 14');
    expect(within(full).getByRole('heading', { name: t.motion })).toBeInTheDocument();
    expect(within(old).getByRole('heading', { name: t.text })).toBeInTheDocument();
    expect(within(old).queryByRole('heading', { name: t.report })).toBeNull();
    expect(within(old).queryByRole('heading', { name: t.motion })).toBeNull();
  });

  it.each([
    ['report_fragments', t.report],
    ['motion_fragments', t.motion],
  ])('shows a refused %s at its field', async (pointer, name) => {
    refusals = { '/wording': problem(422, undefined, [`/${pointer}/0`]) };
    open();
    await loaded();
    type(name, 'x');
    save();
    await waitFor(() => expect(box(name)).toHaveAccessibleDescription(t.fieldErrors[pointer]!));
    expect(box(t.text)).not.toHaveAttribute('aria-invalid');
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it.each(['report_fragments', 'motion_fragments'] as const)('keeps a document whose value stands in %s', async (list) => {
    protocol = draft({ agenda_items: [item({ documents: [linked()], [list]: [{ document: linkId, field: 'total' }] })] });
    open();
    await loaded();
    press(t.unlinkLabel('Кошторис № 14'));
    expect(screen.getByRole('alert')).toHaveTextContent(t.refusal['governance.document_in_text']!);
    expect(writes).toEqual([]);
  });
});

describe('computed sums and shares (AC-85, AC-86)', () => {
  const second_ = 'link-2';
  const computed = (share: { part: number; whole: number } | null = null): TextFragment => ({
    computed: { terms: [{ document: linkId, field: 'total', sign: 'plus' }, { document: second_, field: 'total', sign: 'plus' }], share },
  });
  const invoices = (state: 'confirmed' | 'needs_review' = 'confirmed', total: number | null = 2000000) => [
    linked(),
    linked({ id: second_, document: libraryDocument('d2', '15', { total: amount(total), amounts_state: state }) }),
  ];
  const withComputed = (fragments: TextFragment[], documents = invoices()) => {
    protocol = draft({ agenda_items: [item({ documents, fragments })] });
  };
  const box = () => screen.getByRole('textbox', { name: t.text }) as HTMLTextAreaElement;
  const shown = () => screen.getByRole('group', { name: t.asShown });
  const chip = () => within(shown()).getByRole('button', { name: /як пораховано/ });
  const squeeze = (s: string) => s.replace(/\s/g, ' ');

  it('shows the sum from the current cards, unconfirmed while any of its documents is', async () => {
    withComputed([computed()], invoices('needs_review'));
    open();
    await loaded();
    expect(box()).toHaveValue('[Сума: Кошторис № 14 + Кошторис № 15]');
    expect(chip()).toHaveTextContent(squeeze(formatUah(71300)));
    expect(shown()).toHaveTextContent(t.unconfirmed);
    expect(screen.getByText(t.sumUnconfirmed('Кошторис № 15'))).toBeInTheDocument();
    patch(itemId, { documents: invoices('confirmed', 100) });
    await reread();
    await waitFor(() => expect(chip()).toHaveTextContent(squeeze(formatUah(51301))));
    expect(shown()).not.toHaveTextContent(t.unconfirmed);
  });

  it('shows a missing value when a term has no sum', async () => {
    withComputed([computed()], invoices('confirmed', null));
    open();
    await loaded();
    expect(chip()).toHaveTextContent(t.missingValue);
  });

  it('says how it was calculated and opens the sum window of a term', async () => {
    withComputed([computed({ part: 400000, whole: 5000000 }), { text: ' це ' }, { share: { part: 400000, whole: 5000000 } }]);
    open();
    await loaded();
    expect(shown()).toHaveTextContent('8,00 %');
    fireEvent.click(chip());
    const dialog = await screen.findByRole('dialog', { name: t.calculation.title });
    expect(dialog).toHaveTextContent(squeeze(`Кошторис № 14: Сума до сплати ${formatUah(51300)}`));
    expect(dialog).toHaveTextContent(squeeze(`+ Кошторис № 15: Сума до сплати ${formatUah(20000)}`));
    expect(dialog).toHaveTextContent('частка 4 000,00 м² із 50 000,00 м² (8,00 %)');
    expect(dialog).toHaveTextContent(squeeze(formatUah(5704)));
    press(t.calculation.change('Кошторис № 14'), dialog);
    expect(await screen.findByRole('dialog', { name: t.sumWindow.title('Кошторис № 14') })).toBeInTheDocument();
  });

  it('leads to the cards of the terms outside чернетка', async () => {
    withComputed([computed()]);
    protocol = { ...protocol, state: 'signed' };
    open();
    await loaded();
    press(/як пораховано/);
    const dialog = await screen.findByRole('dialog', { name: t.calculation.title });
    expect(within(dialog).getByRole('link', { name: t.checkCardOf('Кошторис № 14') })).toHaveAttribute('href', `/o/${association}/documents/${docId}?protocol=${protocolId}`);
  });

  it('keeps it through editing and removes it whole', async () => {
    withComputed([{ text: 'Сплатити ' }, computed()]);
    open();
    await loaded();
    const value = box().value;
    fireEvent.change(box(), { target: { value: `${value}.` } });
    press(t.saveItem(1));
    await waitFor(() => expect(writes).toHaveLength(1));
    expect(writes[0]!.body!.fragments).toEqual([{ text: 'Сплатити ' }, computed(), { text: '.' }]);
    await waitFor(() => expect(screen.queryByText(t.saving)).toBeNull());
    fireEvent.change(box(), { target: { value: `${value.slice(0, -1)}.` } });
    expect(box()).toHaveValue('Сплатити .');
  });

  it('keeps the documents of its terms in the item and says when one has left', async () => {
    withComputed([computed()]);
    refusals = { '/wording': problem(422, undefined, ['/fragments/0']) };
    open();
    await loaded();
    press(t.unlinkLabel('Кошторис № 15'));
    expect(screen.getByRole('alert')).toHaveTextContent(t.refusal['governance.document_in_text']!);
    fireEvent.change(box(), { target: { value: `${box().value}.` } });
    patch(itemId, { documents: [linked()] });
    await reread();
    await waitFor(() => expect(screen.queryByRole('button', { name: t.unlinkLabel('Кошторис № 15') })).toBeNull());
    press(t.saveItem(1));
    expect(await screen.findByText(t.goneValue)).toBeInTheDocument();
  });
});

describe('the preview (AC-119–AC-121)', () => {
  const p = t.preview;
  // A wide or a narrow screen, and a width for the pages to be drawn at: jsdom has neither.
  const onScreen = (wide: boolean) => {
    vi.stubGlobal('matchMedia', () => ({ matches: wide, addEventListener: () => {}, removeEventListener: () => {} }));
    vi.stubGlobal(
      'ResizeObserver',
      class {
        tell: ResizeObserverCallback;
        constructor(tell: ResizeObserverCallback) {
          this.tell = tell;
        }
        observe() {
          this.tell([{ contentRect: { width: 600 } } as ResizeObserverEntry], this as unknown as ResizeObserver);
        }
        unobserve() {}
        disconnect() {}
      },
    );
  };
  beforeEach(() => onScreen(true));
  const pages = () => screen.getByRole('region', { name: p.pages });
  const shows = (words: string) => waitFor(() => expect(pages()).toHaveTextContent(words));
  const offered = () =>
    item({
      proposal: {
        id: 'p1',
        template_id: null,
        questions: [{ subject: null, report_fragments: [], motion_fragments: [], fragments: [{ text: 'Пропоноване' }], item_document_ids: [], remarks: [] }],
        clarifications: [],
        created_at: '2027-01-09T11:00:00Z',
      } as unknown as AgendaItem['proposal'],
    });

  it('stands beside the texts, says what is not in it and names its marks', async () => {
    open();
    await loaded();
    await shows('pages 1');
    expect(screen.getByText(p.unsaved)).toBeInTheDocument();
    const legend = within(screen.getByRole('list', { name: p.legend })).getAllByRole('listitem');
    expect(legend.map((l) => l.textContent)).toEqual([p.marks.unsure, p.marks.fact]);
    expect(screen.queryByRole('switch')).toBeNull();
    expect(previews).toEqual(['?proposals=false']);
  });

  it('is made anew after a save, not while typing', async () => {
    open();
    await loaded();
    await shows('pages 1');
    type(t.text, 'Новий текст');
    type(t.subject, 'Назва');
    await new Promise((resolve) => setTimeout(resolve, 20));
    expect(previews).toHaveLength(1);
    press(t.saveItem(1));
    await shows('pages 2');
    expect(previews).toHaveLength(2);
  });

  it('shows the offered proposals unless switched off', async () => {
    protocol = draft({ agenda_items: [offered()] });
    open();
    await loaded();
    await shows('pages 1');
    const toggle = screen.getByRole('switch', { name: p.withProposals });
    expect(toggle).toBeChecked();
    expect(screen.getByText(p.marks.proposal)).toBeInTheDocument();
    fireEvent.click(toggle);
    await shows('pages 2');
    expect(previews).toEqual(['?proposals=true', '?proposals=false']);
    expect(screen.queryByText(p.marks.proposal)).toBeNull();
  });

  it('is made anew when a proposal arrives', async () => {
    protocol = draft({ proposing_available: true });
    open();
    await loaded();
    await shows('pages 1');
    type(t.description, 'Тече дах');
    refusals = { '/proposals': json(200, {}) };
    protocol = { ...protocol, agenda_items: [offered()] };
    press(t.proposal.ask);
    await shows('pages 2');
    expect(previews.at(-1)).toBe('?proposals=true');
  });

  it('on a narrow screen is a tab that is read only when opened; what was typed stays', async () => {
    onScreen(false);
    open();
    await loaded();
    type(t.text, 'Незбережене');
    expect(previews).toEqual([]);
    const tab = (name: string) => fireEvent.mouseDown(screen.getByRole('tab', { name }), { button: 0 });
    tab(p.title);
    await shows('pages 1');
    expect(screen.getByRole('tab', { name: p.title })).toHaveAttribute('aria-selected', 'true');
    tab(p.text);
    expect(screen.getByLabelText(t.text)).toHaveValue('Незбережене');
  });

  it('keeps the pages after a server failure, says it and reads again', async () => {
    open();
    await loaded();
    await shows('pages 1');
    previewRefused = problem(500, 'system.internal');
    press(t.addItem);
    expect(await screen.findByRole('alert')).toHaveTextContent(uk.pdfPages.failed);
    expect(pages()).toHaveTextContent('pages 1');
    previewRefused = undefined;
    press(uk.association.retry);
    await shows('pages 3');
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it('says a PDF it could not draw', async () => {
    previewWords = 'broken';
    previewRefused = new Response('broken', { status: 200, headers: { 'Content-Type': 'application/pdf' } });
    open();
    expect(await screen.findByRole('alert')).toHaveTextContent(uk.pdfPages.failed);
    previewRefused = undefined;
    previewWords = 'pages';
    press(uk.association.retry);
    await shows('pages 2');
  });

  it.each([
    [409, 'governance.settings_missing', p.refusal['governance.settings_missing']!],
    [409, 'governance.transition_not_allowed', p.refusal['governance.transition_not_allowed']!],
    [404, 'governance.not_found', p.refusal['governance.not_found']!],
    [403, 'identity.association_disabled', uk.association.disabled('SERVER DETAIL')],
  ])('words a refusal with %i %s and shows no server text', async (status, code, text) => {
    previewRefused = problem(status, code);
    open();
    expect(await screen.findByRole('alert')).toHaveTextContent(text);
    expect(screen.queryByRole('region', { name: p.pages })).toBeNull();
    expect(document.body).not.toHaveTextContent('SERVER TITLE');
  });

  it.each([
    [401, 'identity.session_required', '/sign-in'],
    [403, 'identity.not_current_member', '/no-access'],
  ])('leaves the page on %i %s', async (status, code, path) => {
    previewRefused = problem(status, code);
    const router = open();
    await waitFor(() => expect(router.state.location.pathname).toBe(path));
  });

  it('is there for the ревізор', async () => {
    position = 'auditor';
    open();
    await loaded();
    await shows('pages 1');
  });

  it.each(['ready_for_vote', 'ready_for_signing', 'signed'] as const)('is not there in %s', async (state) => {
    protocol = draft({ state });
    open();
    await loaded();
    expect(screen.queryByRole('tab')).toBeNull();
    expect(screen.queryByRole('heading', { name: p.title })).toBeNull();
    expect(previews).toEqual([]);
  });
});

describe('the layout of a чернетка (AC-129)', () => {
  const l = uk.protocolLayouts;
  const own = { id: 'l1', name: 'Наш', is_default: true };
  const short = { id: 'l2', name: 'Короткий', is_default: false };
  const choice = () => screen.findByRole('combobox', { name: l.choice.label });

  beforeEach(() => {
    layouts = [own, short];
  });

  it('offers the default first and saves the picked one', async () => {
    open();
    await loaded();
    const select = await choice();
    expect(within(select).getAllByRole('option').map((o) => o.textContent)).toEqual([l.choice.default('Наш'), 'Наш', 'Короткий']);
    fireEvent.change(select, { target: { value: 'l2' } });
    await waitFor(() => expect(writes).toEqual([{ method: 'PUT', path: `${protocolPath}/layout`, body: { protocol_revision: 3, layout_id: 'l2' }, revision: 3 }]));
  });

  it('names the standard layout when no other is the default', async () => {
    layouts = [short];
    open();
    await loaded();
    expect(await screen.findByRole('option', { name: l.choice.default(l.standard) })).toBeInTheDocument();
  });

  it('says that the picked layout was deleted meanwhile', async () => {
    refusals['/layout'] = problem(422, undefined, ['/layout_id']);
    open();
    await loaded();
    fireEvent.change(await choice(), { target: { value: 'l2' } });
    expect(await screen.findByRole('alert')).toHaveTextContent(l.choice.gone);
    expect(document.body).not.toHaveTextContent('SERVER');
  });

  it('shows the ревізор the name only', async () => {
    position = 'auditor';
    protocol = draft({ layout_id: 'l2' });
    open();
    await loaded();
    expect(await screen.findByText(`${l.choice.label}: Короткий`)).toBeInTheDocument();
    expect(screen.queryByRole('combobox', { name: l.choice.label })).toBeNull();
  });
});
