import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRouter, RouterProvider } from '@tanstack/react-router';
import { cleanup, configure, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { getGetProtocolQueryKey } from '@/api/gen/endpoints/governance/governance';
import type { AgendaItem, AgendaItemDocument, ItemProposal, ProposedQuestion, Protocol } from '@/api/gen/model';
import { uk } from '@/i18n/uk';
import { routeTree } from '@/routeTree.gen';

// «Запропонувати текст» (US-17) through the real route tree over a fake API.
const page = uk.protocolPage;
const t = page.proposal;
configure({ asyncUtilTimeout: 5000 });

const association = '00000000-0000-7000-8000-000000000001';
const protocolId = '00000000-0000-7000-8000-00000000a001';
const itemId = '00000000-0000-7000-8000-00000000a101';
const memberId = '00000000-0000-7000-8000-00000000b001';
const linkId = '00000000-0000-7000-8000-00000000e001';
const otherLink = '00000000-0000-7000-8000-00000000e002';
const proposalId = '00000000-0000-7000-8000-000000001801';
const templateId = '00000000-0000-7000-8000-000000001901';
const base = `/api/governance/associations/${association}`;
const protocolPath = `${base}/protocols/${protocolId}`;
const address = `/o/${association}/protocols/${protocolId}`;

const amount = (kopiyky: number) => ({ amount_kopiyky: kopiyky, confirmed_by_member_id: null, confirmed_at: null });
const linked = (id: string, number: string, over: { size?: number; state?: 'confirmed' | 'needs_review' } = {}): AgendaItemDocument => ({
  id,
  changed_amounts: [],
  document: {
    id: `doc-${id}`,
    file: { id: `f-${id}`, original_name: 'a.pdf', media_type: 'application/pdf', size_bytes: over.size ?? 10, sha256: 'x', uploaded_by_member_id: memberId, created_at: '2027-01-08T10:00:00Z' },
    card: {
      revision: 1,
      kind: 'estimate',
      number,
      document_date: '2027-01-08',
      counterparty: 'ТОВ Тест Сервіс',
      counterparty_code: null,
      subject: null,
      due_text: null,
      description: null,
      currency: 'UAH',
      net: amount(100),
      vat: amount(0),
      total: amount(5130000),
      amounts_state: over.state ?? 'confirmed',
      reading_id: null,
    },
    used_in: [],
    created_by_member_id: memberId,
    created_at: '2027-01-08T10:00:00Z',
  },
});

const question = (over: Partial<ProposedQuestion> = {}): ProposedQuestion => ({
  subject: 'Заміна насоса',
  item_document_ids: [linkId],
  report_fragments: [{ text: 'Насос вийшов з ладу.' }],
  motion_fragments: [{ text: 'Оплатити Ромашка.' }],
  fragments: [{ text: 'Сплатити ' }, { document: linkId, field: 'total' }, { text: '.' }],
  remarks: [],
  ...over,
});
const proposal = (over: Partial<ItemProposal> = {}): ItemProposal => ({
  id: proposalId,
  template_id: null,
  finished_at: '2027-01-09T10:00:20Z',
  clarifications: [],
  questions: [question()],
  ...over,
});

const item = (over: Partial<AgendaItem> = {}): AgendaItem => ({
  id: itemId,
  position: 1,
  template_id: null,
  case_id: null,
  subject: null,
  description: null,
  documents: [linked(linkId, '14')],
  report_fragments: [],
  motion_fragments: [],
  proposal: null,
  outdated_proposal: false,
  fragments: [],
  wording_author_member_id: memberId,
  wording_revised_at: '2027-01-09T10:00:00Z',
  slots: [],
  ...over,
});
const draft = (over: Partial<Protocol> = {}, first: Partial<AgendaItem> = {}): Protocol => ({
  id: protocolId,
  meeting: { id: 'm1', held_at: '2027-01-12T10:00:00Z', meeting_date: '2027-01-12', chair_board_member_id: memberId },
  state: 'draft',
  proposing_available: true,
  revision: 3,
  number: null,
  layout_id: null,
  copied_from_protocol_id: null,
  created_by_member_id: memberId,
  created_at: '2027-01-09T10:00:00Z',
  roster_in_force: [],
  agenda_items: [item(first)],
  documents: [],
  before_pdf: [],
  poll_rounds: [],
  print_copies: [],
  transitions: [],
  ...over,
});

const json = (status: number, body: unknown) =>
  new Response(status === 204 ? null : JSON.stringify(body), { status, headers: { 'Content-Type': status >= 400 ? 'application/problem+json' : 'application/json' } });
const problem = (status: number, code?: string) => json(status, { status, code, title: 'SERVER TITLE', detail: 'SERVER DETAIL' });

let protocol: Protocol;
let templates: { id: string; name: string }[];
let position: 'member' | 'auditor' | null;
let admin: boolean;
// Answers the next request for a proposal; by default it stores `next` on the item and returns it.
let answer: () => Promise<Response>;
let next: ItemProposal;
let applyRefusal: Response | undefined;
let deleteRefusal: Response | undefined;
let addRefusal: (() => Response) | undefined;
let sent: { method: string; path: string; body?: Record<string, unknown> }[];

const patch = (over: Partial<AgendaItem>) => {
  protocol = { ...protocol, agenda_items: protocol.agenda_items.map((i) => (i.id === itemId ? { ...i, ...over } : i)) };
};
const proposed = () => {
  patch({ proposal: next });
  return Promise.resolve(json(200, next));
};

function fakeApi(input: RequestInfo | URL, init?: RequestInit): Promise<Response> {
  const path = new URL(String(input), 'http://localhost').pathname;
  const method = init?.method ?? 'GET';
  const ok = (body: unknown, status = 200) => Promise.resolve(json(status, body));
  if (path.endsWith('/identity/session')) return ok({ account_id: memberId, email: 'user-1@example.test', is_operator: admin, hosted: false });
  if (path.endsWith('/identity/memberships')) {
    return ok({ items: [{ association_id: association, association_name: 'ОСББ', association_state: 'connected', board_member_id: memberId, position }], next_cursor: null });
  }
  if (path.endsWith('/decision-templates')) return ok({ items: templates });
  if (method === 'GET') return path === protocolPath ? ok(protocol) : ok({ items: [], next_cursor: null });
  const body = typeof init?.body === 'string' ? (JSON.parse(init.body) as Record<string, unknown>) : undefined;
  sent.push({ method, path, body });
  if (path.endsWith('/proposals')) return answer();
  if (path.endsWith('/agenda-items')) {
    if (addRefusal) return Promise.resolve(addRefusal());
    protocol = { ...protocol, revision: protocol.revision + 1 };
    return ok(protocol, 201);
  }
  if (path.endsWith('/apply')) {
    if (applyRefusal) return Promise.resolve(applyRefusal.clone());
    const first = protocol.agenda_items[0]!;
    const { subject, report_fragments, motion_fragments, fragments } = first.proposal!.questions[0]!;
    patch({ proposal: null, subject: first.subject ?? subject, report_fragments, motion_fragments, fragments, wording_revised_at: '2027-01-09T12:00:00Z' });
    protocol = { ...protocol, revision: protocol.revision + 1 };
    return ok(protocol);
  }
  if (method === 'DELETE' && path.endsWith(`/agenda-items/${itemId}`)) {
    if (deleteRefusal) return Promise.resolve(deleteRefusal.clone());
    protocol = { ...protocol, agenda_items: [], revision: protocol.revision + 1 };
    return ok(protocol);
  }
  if (method === 'DELETE') {
    patch({ proposal: null });
    return ok(null, 204);
  }
  const { subject, description, report_fragments, motion_fragments, fragments } = body as unknown as AgendaItem;
  patch({ subject, description, report_fragments, motion_fragments, fragments, proposal: null, wording_revised_at: '2027-01-09T11:00:00Z' });
  protocol = { ...protocol, revision: protocol.revision + 1 };
  return ok(protocol);
}

let client: QueryClient;
function open() {
  client = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  const router = createRouter({ routeTree, context: { queryClient: client }, history: createMemoryHistory({ initialEntries: [address] }) });
  render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
  return router;
}
const loaded = () => screen.findByRole('heading', { level: 1, name: page.title });
const button = (name: string | RegExp) => screen.getByRole('button', { name });
const press = (name: string | RegExp) => fireEvent.click(button(name));
const field = (label: string) => screen.getByLabelText<HTMLTextAreaElement>(label);
const type = (label: string, value: string) => fireEvent.change(field(label), { target: { value } });
const region = () => screen.findByRole('region', { name: t.titleOf(1) });
const block = () => screen.queryByRole('region', { name: t.titleOf(1) });
const asked = () => sent.filter((s) => s.path.endsWith('/proposals'));
const save = async () => {
  press(page.saveItem(1));
  await waitFor(() => expect(sent.some((s) => s.path.endsWith('/wording'))).toBe(true));
  return sent.findLast((s) => s.path.endsWith('/wording'))!.body!;
};
const held = () => {
  let release!: (r: Response | Error) => void;
  answer = () =>
    new Promise((resolve, reject) => {
      release = (r) => (r instanceof Error ? reject(r) : resolve(r));
    });
  return (r: Response | Error) => release(r);
};

beforeEach(() => {
  protocol = draft();
  templates = [{ id: templateId, name: 'З фонду' }];
  addRefusal = undefined;
  position = 'member';
  admin = false;
  next = proposal();
  answer = proposed;
  applyRefusal = undefined;
  deleteRefusal = undefined;
  sent = [];
  vi.stubGlobal('fetch', vi.fn(fakeApi));
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe('asking (AC-26, AC-91, AC-92)', () => {
  it('sends only on a press, with the description as typed and the chosen template', async () => {
    open();
    await loaded();
    const select = await screen.findByLabelText(t.template);
    expect(within(select).getAllByRole('option').map((o) => o.textContent)).toEqual([t.anyTemplate, 'З фонду']);
    expect(button(t.ask)).toHaveAccessibleDescription(t.askHint);
    // What leaves for Google besides the files and texts.
    expect(t.askHint).toMatch(/назва пункту.*дата засідання.*номером і датою.*підстави/);
    type(page.description, 'З фонду, насос');
    expect(asked()).toEqual([]);
    fireEvent.change(select, { target: { value: templateId } });
    press(t.ask);
    await region();
    expect(asked()[0]!.body).toEqual({ description: 'З фонду, насос', template_id: templateId, refine: null });
    expect(screen.getByText(t.ready)).toHaveAttribute('role', 'status');
    expect(field(page.description)).toHaveValue('З фонду, насос');
  });

  it('has no select without templates and says where they live; asks with null', async () => {
    templates = [];
    open();
    await loaded();
    expect(await screen.findByRole('link', { name: t.addTemplates })).toHaveAttribute('href', `/o/${association}/settings?tab=protocols`);
    expect(screen.queryByLabelText(t.template)).toBeNull();
    press(t.ask);
    await region();
    expect(asked()[0]!.body).toEqual({ description: null, template_id: null, refine: null });
    expect(screen.queryByText(t.noTemplate)).toBeNull();
  });

  it.each([
    ['no model', draft({ proposing_available: false }), t.off],
    ['neither a document nor a description', draft({}, { documents: [] }), t.nothing],
    ['more than 10 documents', draft({}, { documents: Array.from({ length: 11 }, (_, i) => linked(`l${i}`, String(i))) }), t.tooMuch],
    ['more than 40 MB', draft({}, { documents: [linked(linkId, '1', { size: 21 * 1024 * 1024 }), linked(otherLink, '2', { size: 20 * 1024 * 1024 })] }), t.tooMuch],
  ])('is inactive with its reason: %s', async (_, value, why) => {
    protocol = value;
    open();
    await loaded();
    expect(button(t.ask)).toBeDisabled();
    expect(button(t.ask)).toHaveAccessibleDescription(why);
  });

  it('a description alone is enough', async () => {
    protocol = draft({}, { documents: [] });
    open();
    await loaded();
    type(page.description, 'Оплатити');
    expect(button(t.ask)).toBeEnabled();
  });

  it('while pending takes no second press and keeps what is typed meanwhile', async () => {
    const release = held();
    open();
    await loaded();
    press(t.ask);
    const busy = await screen.findByRole('button', { name: t.asking });
    expect(busy).toBeDisabled();
    // Said in the status line, and as the reason on the (i).
    expect(screen.getAllByText(t.waiting)[0]).toBeInTheDocument();
    expect(busy).toHaveAccessibleDescription(t.waiting);
    type(page.text, 'Моє, поки чекаю');
    type(page.subject, 'Моя назва');
    patch({ proposal: next });
    release(json(200, next));
    await region();
    expect(field(page.text)).toHaveValue('Моє, поки чекаю');
    expect(field(page.subject)).toHaveValue('Моя назва');
    expect(asked()).toHaveLength(1);
  });

  it('offers a stored proposal without a request', async () => {
    patch({ proposal: proposal() });
    open();
    await loaded();
    await region();
    expect(sent).toEqual([]);
  });

  it.each([
    [409, 'governance.proposal_in_progress'],
    [409, 'governance.proposal_outdated'],
    [409, 'governance.transition_not_allowed'],
    [422, 'governance.proposal_input_invalid'],
    [429, 'governance.reading_limit_reached'],
    [503, 'governance.reading_unavailable'],
    [503, 'governance.reading_refused'],
    [503, 'governance.storage_unavailable'],
  ])('words a refusal %i %s and keeps what was typed', async (status, code) => {
    answer = () => Promise.resolve(problem(status, code));
    open();
    await loaded();
    type(page.text, 'Моє');
    press(t.ask);
    expect(await screen.findByRole('alert')).toHaveTextContent(t.refusal[code]!);
    expect(field(page.text)).toHaveValue('Моє');
    expect(document.body).not.toHaveTextContent('SERVER');
  });

  it('says the model did not answer in time (AC-74)', async () => {
    answer = () => Promise.resolve(problem(503, 'governance.reading_timeout'));
    open();
    await loaded();
    press(t.ask);
    expect(await screen.findByRole('alert')).toHaveTextContent('Модель не встигла відповісти, нічого не змінено. Натисніть ще раз або напишіть текст самі.');
  });

  it.each([
    ['drive not connected', () => Promise.resolve(problem(409, 'governance.drive_not_connected')), uk.storage.notConnected],
    ['404', () => Promise.resolve(problem(404, 'governance.not_found')), t.notFound],
    ['no answer', () => Promise.reject(new TypeError('network')), t.noAnswer],
  ])('words %s', async (_, reply, words) => {
    answer = reply;
    open();
    await loaded();
    press(t.ask);
    expect(await screen.findByRole('alert')).toHaveTextContent(words);
  });

  it('after a lost answer offers what the server has made', async () => {
    answer = () => {
      patch({ proposal: next });
      return Promise.reject(new TypeError('network'));
    };
    open();
    await loaded();
    press(t.ask);
    await region();
  });
});

describe('the proposal (AC-84, AC-85, AC-87, AC-88, AC-91)', () => {
  const shown = async () => {
    open();
    await loaded();
    return region();
  };

  it('highlights a fact taken from the sample and says «зі зразка» (AC-87)', async () => {
    patch({ proposal: proposal({ questions: [question({ motion_fragments: [{ text: 'Оплатити 900.' }], remarks: [{ part: 'motion', kind: 'in_template', text: '900' }] })] }) });
    open();
    await loaded();
    const r = await region();
    expect([...r.querySelectorAll('mark')].map((m) => m.textContent)).toEqual(['900']);
    const remark = within(within(r).getByRole('list', { name: t.remarks })).getByRole('listitem');
    expect(remark).toHaveTextContent('зі зразка');
    expect(remark).toHaveClass('bg-warning-subtle');
  });

  it('stands beside the text, lists what to check before the buttons and every document', async () => {
    patch({
      documents: [linked(linkId, '14', { state: 'needs_review' }), linked(otherLink, '15')],
      proposal: proposal({
        template_id: templateId,
        questions: [
          question({
            remarks: [
              { part: 'report', kind: 'in_description', text: 'Насос' },
              { part: 'report', kind: 'in_template', text: 'ладу' },
              { part: 'decision', kind: 'bad_reference', text: null },
              { part: 'motion', kind: 'nowhere', text: 'Ромашка' },
            ],
          }),
        ],
      }),
    });
    const r = await shown();
    expect(await within(r).findByText(t.usedTemplate('З фонду'))).toBeInTheDocument();
    expect(within(r).getByText('Заміна насоса')).toBeInTheDocument();
    expect(within(r).getByText(page.unconfirmed)).toBeInTheDocument();
    const remarks = within(within(r).getByRole('list', { name: t.remarks })).getAllByRole('listitem');
    expect(remarks.map((x) => x.textContent)).toEqual([
      `${t.part.motion}: ${t.nowhere('Ромашка')}`,
      `${t.part.decision}: ${t.badReference}`,
      `${t.part.report}: ${t.inTemplate('ладу')}`,
      `${t.part.report}: ${t.inDescription('Насос')}`,
    ]);
    // What may be an old fact of the sample is marked too; the person's own words are not.
    expect([...r.querySelectorAll('mark')].map((m) => m.textContent)).toEqual(['ладу', 'Ромашка']);
    expect(within(r).getByText(t.readIt)).toBeInTheDocument();
    expect(remarks[0]!.compareDocumentPosition(within(r).getByRole('button', { name: t.take })) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    const documents = within(within(r).getByRole('list', { name: t.documentsIn })).getAllByRole('listitem');
    expect(documents[0]).toHaveTextContent(t.used);
    expect(documents[1]).toHaveTextContent(t.unused);
    expect(field(page.text)).toHaveValue('');
  });

  it('highlights the words of a remark whatever space and apostrophe the text has', async () => {
    patch({
      proposal: proposal({
        questions: [question({ motion_fragments: [{ text: 'Купити в\u00a0ТОВ «Дев’ятка».' }], remarks: [{ part: 'motion', kind: 'nowhere', text: "в ТОВ «Дев'ятка»" }] })],
      }),
    });
    expect((await shown()).querySelector('mark')!.textContent).toBe('в\u00a0ТОВ «Дев’ятка»');
  });

  it('shows how a computed sum was counted', async () => {
    patch({ proposal: proposal({ questions: [question({ fragments: [{ computed: { terms: [{ document: linkId, field: 'total', sign: 'plus' }], share: null } }] })] }) });
    fireEvent.click(within(await shown()).getByRole('button', { name: /як пораховано/ }));
    expect(await screen.findByRole('dialog', { name: page.calculation.title })).toBeInTheDocument();
  });

  it('says no template fitted only where templates exist, and hides the name of a named item', async () => {
    patch({ subject: 'Своя назва', proposal: proposal() });
    const r = await shown();
    expect(await within(r).findByText(t.noTemplate)).toBeInTheDocument();
    expect(within(r).queryByText('Заміна насоса')).toBeNull();
  });

  it('«Взяти текст» fills the form, the name only when empty; «Зберегти» sends proposal_id', async () => {
    patch({ proposal: proposal() });
    const r = await shown();
    fireEvent.click(within(r).getByRole('button', { name: t.take }));
    expect(field(page.subject)).toHaveValue('Заміна насоса');
    expect(field(page.text)).toHaveValue('Сплатити [Кошторис № 14: Сума до сплати].');
    expect(within(r).getByText(t.taken)).toBeInTheDocument();
    expect(within(r).queryByText(t.readIt)).toBeNull();
    fireEvent.click(within(r).getByRole('button', { name: t.show }));
    expect(within(r).getByText(t.readIt)).toBeInTheDocument();
    type(page.text, 'Виправлено');
    expect(within(r).queryByRole('button', { name: t.undo })).toBeNull();
    expect(await save()).toMatchObject({ proposal_id: proposalId, fragments: [{ text: 'Виправлено' }] });
    await waitFor(() => expect(block()).toBeNull());
  });

  it('keeps a typed name, says it replaces, and gives the typed text back', async () => {
    patch({ proposal: proposal() });
    await shown();
    type(page.subject, 'Моя назва');
    type(page.text, 'Мій текст');
    press(t.replace);
    await screen.findByText(t.taken);
    expect(field(page.subject)).toHaveValue('Моя назва');
    press(t.undo);
    expect(field(page.text)).toHaveValue('Мій текст');
    expect(await save()).toMatchObject({ proposal_id: null, fragments: [{ text: 'Мій текст' }] });
  });

  it('is «Замінити мій текст» when the form has a text', async () => {
    patch({ fragments: [{ text: 'Було' }], proposal: proposal() });
    await shown();
    expect(button(t.replace)).toBeInTheDocument();
    press(t.replace);
    press(t.undo);
    expect(field(page.text)).toHaveValue('Було');
    expect(button(page.saveItem(1))).toBeEnabled();
  });

  it('sends no proposal_id when nothing was taken, or when the taken text was cleared', async () => {
    patch({ proposal: proposal() });
    await shown();
    press(t.take);
    for (const label of [page.report, page.motion, page.text]) type(label, '');
    expect(await save()).toMatchObject({ proposal_id: null });
  });

  it('«Відхилити» stops the offer', async () => {
    patch({ proposal: proposal() });
    await shown();
    press(t.reject);
    await waitFor(() => expect(block()).toBeNull());
    expect(sent[0]).toMatchObject({ method: 'DELETE', path: `${protocolPath}/agenda-items/${itemId}/proposals/${proposalId}` });
  });

  it('says why an outdated proposal is not offered', async () => {
    patch({ outdated_proposal: true });
    open();
    await loaded();
    expect(screen.getByText(t.outdated)).toBeInTheDocument();
    expect(block()).toBeNull();
  });
});

const refetch = () => client.invalidateQueries({ queryKey: getGetProtocolQueryKey(association, protocolId) });
const secondId = '00000000-0000-7000-8000-000000001802';
const second = (over: Partial<ItemProposal> = {}) => proposal({ id: secondId, questions: [question({ fragments: [{ text: 'Другий варіант.' }] })], ...over });

describe('«Повернути мій текст» outlives the proposal it was taken from', () => {
  const undo = () => screen.getByRole('button', { name: t.undo });
  const replaced = async () => {
    patch({ proposal: proposal() });
    open();
    await loaded();
    await region();
    type(page.text, 'Мій текст');
    press(t.replace);
    press(t.show);
  };
  const refined = async () => {
    next = second();
    type(t.change, 'Інакше');
    press(t.refine);
    await screen.findByText('Другий варіант.');
  };

  it('after a refinement', async () => {
    await replaced();
    await refined();
    expect(screen.getAllByRole('button', { name: t.undo })).toHaveLength(1);
    fireEvent.click(undo());
    expect(field(page.text)).toHaveValue('Мій текст');
    expect(screen.queryByRole('button', { name: t.undo })).toBeNull();
  });

  it('gives the text from before the first replace after a second one', async () => {
    await replaced();
    await refined();
    press(t.replace);
    expect(field(page.text)).toHaveValue('Другий варіант.');
    fireEvent.click(undo());
    expect(field(page.text)).toHaveValue('Мій текст');
  });

  it('after «Відхилити»', async () => {
    await replaced();
    press(t.reject);
    await waitFor(() => expect(block()).toBeNull());
    fireEvent.click(undo());
    expect(field(page.text)).toHaveValue('Мій текст');
  });

  it('after the proposal is outdated elsewhere', async () => {
    await replaced();
    patch({ proposal: null, outdated_proposal: true });
    await refetch();
    await waitFor(() => expect(block()).toBeNull());
    fireEvent.click(undo());
    expect(field(page.text)).toHaveValue('Мій текст');
  });

  it('follows the server again when nothing was unsaved, through two replaces', async () => {
    patch({ fragments: [{ text: 'Було' }], proposal: proposal() });
    open();
    await loaded();
    await region();
    press(t.replace);
    press(t.show);
    await refined();
    press(t.replace);
    fireEvent.click(undo());
    expect(field(page.text)).toHaveValue('Було');
    patch({ fragments: [{ text: 'Змінили' }] });
    await refetch();
    await waitFor(() => expect(field(page.text)).toHaveValue('Змінили'));
  });
});

describe('«Повернути мій текст» after other edits', () => {
  const start = async () => {
    patch({ proposal: proposal() });
    open();
    await loaded();
    await region();
    type(page.text, 'Мій текст');
    press(t.replace);
  };
  const undo = () => press(t.undo);

  it('survives an edit of «Ваш опис», a refinement and a second replace; the description stays', async () => {
    await start();
    type(page.description, 'Опис після заміни');
    press(t.show);
    next = second();
    type(t.change, 'Інакше');
    press(t.refine);
    await screen.findByText('Другий варіант.');
    press(t.replace);
    undo();
    expect(field(page.text)).toHaveValue('Мій текст');
    expect(field(page.report)).toHaveValue('');
    expect(field(page.description)).toHaveValue('Опис після заміни');
    // The name was set by the replace.
    expect(field(page.subject)).toHaveValue('');
    expect(await save()).toMatchObject({ description: 'Опис після заміни', subject: null, proposal_id: null });
  });

  it('keeps a name typed since the replace', async () => {
    await start();
    type(page.subject, 'Моя назва');
    undo();
    expect(field(page.subject)).toHaveValue('Моя назва');
    expect(field(page.text)).toHaveValue('Мій текст');
  });

  it('keeps a description typed since when nothing was unsaved before', async () => {
    patch({ fragments: [{ text: 'Було' }], proposal: proposal() });
    open();
    await loaded();
    await region();
    press(t.replace);
    type(page.description, 'Опис');
    undo();
    expect(field(page.text)).toHaveValue('Було');
    expect(field(page.description)).toHaveValue('Опис');
    patch({ fragments: [{ text: 'Змінили' }], wording_revised_at: '2027-01-09T13:00:00Z' });
    await refetch();
    // Somebody else's text is not written over without asking.
    expect(await screen.findByText(page.theirs)).toBeInTheDocument();
  });

  it.each([page.report, page.motion, page.text])('goes with an edit of «%s»', async (label) => {
    await start();
    type(label, 'Інше');
    expect(screen.queryByRole('button', { name: t.undo })).toBeNull();
  });

  it('shows the replaced text too when the item is deleted elsewhere', async () => {
    await start();
    protocol = { ...protocol, agenda_items: [] };
    await refetch();
    expect(await screen.findByText(page.lost.deleted)).toBeInTheDocument();
    const own = screen.getByRole('group', { name: t.replacedText });
    expect(own).toHaveTextContent('Мій текст');
    expect(screen.getByRole('group', { name: page.lost.label })).toHaveTextContent('Насос вийшов з ладу.');
    press(page.lost.dismiss);
    expect(screen.queryByRole('group', { name: t.replacedText })).toBeNull();
  });

  it('shows the replaced text too when the protocol leaves the чернетка', async () => {
    await start();
    protocol = { ...protocol, state: 'ready_for_signing' };
    await refetch();
    expect(await screen.findByRole('group', { name: t.replacedText })).toHaveTextContent('Мій текст');
  });
});

describe('what is typed beside a taken text stays in sight', () => {
  it.each([
    ['an answer', 'Хто платить?'],
    ['a wish', t.change],
  ])('%s keeps the block open, without «Згорнути»', async (_, label) => {
    patch({ proposal: proposal({ clarifications: ['Хто платить?'] }) });
    open();
    await loaded();
    await region();
    type(label, 'Моє');
    press(t.take);
    expect(field(label)).toHaveValue('Моє');
    expect(screen.queryByRole('button', { name: t.hide })).toBeNull();
    expect(screen.queryByRole('button', { name: t.show })).toBeNull();
    // Cleared: the block does not close under the cursor, and may be closed again.
    type(label, '');
    expect(field(label)).toHaveValue('');
    press(t.hide);
    expect(screen.queryByLabelText(label)).toBeNull();
  });
});

describe('typed answers without a field stay on screen', () => {
  const asks = 'Хто платить?';
  const typedBlock = () => screen.queryByRole('group', { name: t.typed });
  const answered = async () => {
    patch({ proposal: proposal({ clarifications: [asks] }) });
    const router = open();
    await loaded();
    await region();
    type(asks, 'Ми');
    type(t.change, 'Коротше');
    return router;
  };

  it.each([
    ['rejected or outdated elsewhere', async () => (patch({ proposal: null }), await refetch())],
    ['gone with a save of the item', async () => (type(page.text, 'Моє'), await save())],
  ])('when the proposal is %s; «Прибрати» clears just them', async (_, arrange) => {
    const router = await answered();
    expect(typedBlock()).toBeNull();
    await arrange();
    await waitFor(() => expect(block()).toBeNull());
    expect(typedBlock()).toHaveTextContent(`${asks}: Ми`);
    expect(typedBlock()).toHaveTextContent(`${t.change}: Коротше`);
    type(page.description, 'Опис');
    press(page.lost.dismiss);
    expect(typedBlock()).toBeNull();
    expect(field(page.description)).toHaveValue('Опис');
    type(page.description, '');
    await router.navigate({ to: '/o/$associationId/protocols', params: { associationId: association } });
    expect(screen.queryByRole('dialog', { name: page.leave.title })).toBeNull();
  });

  it('when the new proposal does not ask that question; a refinement does not wipe them', async () => {
    await answered();
    patch({ proposal: proposal({ id: secondId, clarifications: ['Коли?'] }) });
    await refetch();
    await screen.findByLabelText('Коли?');
    expect(typedBlock()).toHaveTextContent(`${asks}: Ми`);
    expect(typedBlock()).not.toHaveTextContent('Коротше');
    expect(field(t.change)).toHaveValue('Коротше');
    next = second();
    press(t.refine);
    await screen.findByText('Другий варіант.');
    expect(field(t.change)).toHaveValue('');
    expect(typedBlock()).toHaveTextContent(`${asks}: Ми`);
  });

  const remove = async () => {
    press(page.removeItemLabel(1));
    fireEvent.click(within(await screen.findByRole('dialog', { name: page.removeItemTitle(1) })).getByRole('button', { name: uk.confirmDelete.confirm }));
  };

  it('go with the item the person deletes', async () => {
    await answered();
    await remove();
    await waitFor(() => expect(screen.queryByRole('article')).toBeNull());
    await waitFor(() => expect(screen.queryByText(page.lost.deleted)).toBeNull());
    expect(screen.queryByText(page.item(1))).toBeNull();
  });

  it('stay after a refused deletion', async () => {
    deleteRefusal = problem(409, 'governance.draft_revision_conflict');
    await answered();
    await remove();
    await screen.findByRole('alert');
    expect(field(asks)).toHaveValue('Ми');
    expect(field(t.change)).toHaveValue('Коротше');
  });
});

describe('a refused «Оновити пропозицію»', () => {
  it('is worded once, with the text taken meanwhile and with the block closed afterwards', async () => {
    patch({ proposal: proposal() });
    const release = held();
    open();
    await loaded();
    await region();
    type(t.change, 'Коротше');
    press(t.refine);
    await screen.findByRole('button', { name: t.asking });
    press(t.take);
    release(problem(503, 'governance.reading_unavailable'));
    expect(await screen.findByRole('alert')).toHaveTextContent(t.refusal['governance.reading_unavailable']!);
    type(t.change, '');
    press(t.hide);
    expect(screen.getAllByRole('alert')).toHaveLength(1);
  });
});

describe('a full stop after a value that ends with one', () => {
  const stopped = (): Protocol => {
    const document = linked(linkId, '14');
    document.document.card.counterparty = 'ФОП Прикладенко П. П.';
    return draft(
      { roster_in_force: [{ id: memberId, full_name: 'Приклад П. П.' }] as Protocol['roster_in_force'] },
      { documents: [document] },
    );
  };
  const fragments = [
    { text: 'Доповідач: ' },
    { meeting: 'chair' as const },
    { text: '. Повідомив про роботи з ' },
    { document: linkId, field: 'counterparty' as const },
    { text: '.' },
  ];
  const read = 'Доповідач: Приклад П. П. Повідомив про роботи з ФОП Прикладенко П. П.';
  const paragraphs = (within_: HTMLElement) => [...within_.querySelectorAll('p')].map((p) => p.textContent);

  it('is not shown in a proposal, with a remark still marked, nor in the text taken from it', async () => {
    protocol = stopped();
    patch({ proposal: proposal({ questions: [question({ report_fragments: fragments, remarks: [{ part: 'report', kind: 'nowhere', text: 'Повідомив' }] })] }) });
    open();
    await loaded();
    const r = await region();
    expect(paragraphs(r)).toContain(read);
    expect(r.querySelector('mark')).toHaveTextContent('Повідомив');
    press(t.take);
    expect(paragraphs(screen.getByRole('group', { name: page.asShownOf(page.report) }))).toContain(read);
    // The field and what is saved keep the stop.
    expect(field(page.report).value).toContain('Головуючий]. Повідомив');
    expect(await save()).toMatchObject({ report_fragments: fragments });
  });

  it('is not shown in the read-only text', async () => {
    protocol = stopped();
    patch({ fragments });
    position = 'auditor';
    open();
    await loaded();
    expect(paragraphs(document.body)).toContain(read);
  });
});

describe('several questions (AC-89)', () => {
  const two = () => proposal({ questions: [question(), question({ subject: 'Друге', item_document_ids: [otherLink] })] });
  beforeEach(() => patch({ documents: [linked(linkId, '14'), linked(otherLink, '15')], proposal: two() }));

  it('lists them and creates the items with the protocol revision in one press', async () => {
    open();
    await loaded();
    const r = await region();
    expect(within(r).getByRole('heading', { name: t.question(2) })).toBeInTheDocument();
    expect(within(r).getByText(t.questionDocuments('Кошторис № 15'))).toBeInTheDocument();
    expect(within(r).getByText(t.applyAbout)).toBeInTheDocument();
    press('Створити 2 пункти');
    await screen.findByRole('heading', { name: /Заміна насоса/ });
    expect(sent[0]).toMatchObject({ path: `${protocolPath}/agenda-items/${itemId}/proposals/${proposalId}/apply`, body: { protocol_revision: 3 } });
  });

  it('lists every document of the item: used in any question or not, and what stays here (AC-88)', async () => {
    const third = '00000000-0000-7000-8000-00000000e003';
    patch({
      documents: [linked(linkId, '14'), linked(otherLink, '15'), linked(third, '16')],
      proposal: proposal({
        questions: [question(), question({ item_document_ids: [otherLink], fragments: [{ document: otherLink, field: 'total' }] })],
      }),
    });
    open();
    await loaded();
    const rows = within(within(await region()).getByRole('list', { name: t.documentsIn })).getAllByRole('listitem');
    const tail = rows.map((x) => x.textContent!.split(' · ').slice(2));
    expect(tail).toEqual([[t.used], [t.used], [t.unused, t.staysHere]]);
  });

  it.each([
    ['a reference', [{ document: linkId, field: 'net' as const }], 'у тексті: Без ПДВ 1,00 грн'],
    ['a term of a computed sum', [{ computed: { terms: [{ document: linkId, field: 'vat' as const, sign: 'plus' as const }], share: null } }], 'у тексті: ПДВ 0,00 грн'],
    ['both', [{ document: linkId, field: 'total' as const }, { document: linkId, field: 'net' as const }], 'у тексті: Без ПДВ 1,00 грн, Сума до сплати 51 300,00 грн'],
    ['the total', [{ document: linkId, field: 'total' as const }], t.used],
    ['the number only', [{ document: linkId, field: 'number' as const }], t.used],
  ])('names the sum in the text when it is not the total: %s', async (_, fragments, words) => {
    patch({ documents: [linked(linkId, '14')], proposal: proposal({ questions: [question({ fragments })] }) });
    open();
    await loaded();
    const row = within(within(await region()).getByRole('list', { name: t.documentsIn })).getByRole('listitem');
    expect(row.textContent!.replace(/\s/g, ' ').split(' · ')[2]).toBe(words);
  });

  it('counts five and more in their plural', () => {
    expect(t.apply(4)).toBe('Створити 4 пункти');
    expect(t.apply(5)).toBe('Створити 5 пунктів');
  });

  it.each([
    ['description', page.description],
    ['name', page.subject],
  ])('keeps a typed %s through «Створити», which it does not block', async (key, label) => {
    open();
    await loaded();
    await region();
    type(label, 'Моє введене');
    expect(button('Створити 2 пункти')).toBeEnabled();
    press('Створити 2 пункти');
    await waitFor(() => expect(block()).toBeNull());
    await waitFor(() => expect(field(page.text)).toHaveValue('Сплатити [Кошторис № 14: Сума до сплати].'));
    expect(field(label)).toHaveValue('Моє введене');
    expect(field(page.report)).toHaveValue('Насос вийшов з ладу.');
    expect(screen.queryByText(page.theirs)).toBeNull();
    expect(await save()).toMatchObject({ protocol_revision: 4, proposal_id: null, fragments: question().fragments, [key === 'name' ? 'subject' : key]: 'Моє введене' });
  });

  it.each([page.report, page.motion, page.text])('is inactive with a typed «%s» and says why', async (label) => {
    open();
    await loaded();
    await region();
    type(label, 'Моє');
    expect(button('Створити 2 пункти')).toBeDisabled();
    expect(button('Створити 2 пункти')).toHaveAccessibleDescription(t.applyDirty);
  });

  it.each(['governance.draft_revision_conflict', 'governance.transition_not_allowed', 'governance.proposal_outdated'])('words %s and loses nothing', async (code) => {
    applyRefusal = problem(409, code);
    open();
    await loaded();
    await region();
    type(page.description, 'Моє');
    press('Створити 2 пункти');
    expect(await screen.findByRole('alert')).toHaveTextContent(page.refusal[code]!);
    expect(field(page.description)).toHaveValue('Моє');
    expect(field(page.text)).toHaveValue('');
    expect(block()).not.toBeNull();
  });
});

describe('clarifying (AC-97)', () => {
  const questions = ['Хто платить?', 'З яких грошей?'];
  beforeEach(() => patch({ proposal: proposal({ clarifications: questions }) }));
  const ready = async () => {
    const router = open();
    await loaded();
    await region();
    return router;
  };

  it('is inactive until something is typed; sends the answers, the wish, the description and the template', async () => {
    next = proposal({ id: '00000000-0000-7000-8000-000000001802', clarifications: ['Коли?'] });
    await ready();
    expect(screen.getByText(t.optional)).toBeInTheDocument();
    expect(button(t.refine)).toBeDisabled();
    expect(button(t.refine)).toHaveAccessibleDescription(t.refineEmpty);
    expect(field(questions[0]!)).toHaveAttribute('maxlength', '500');
    expect(field(t.change)).toHaveAttribute('maxlength', '1000');
    type(questions[1]!, 'З фонду');
    type(t.change, 'Коротше');
    type(page.description, 'Опис');
    press(t.refine);
    await screen.findByLabelText('Коли?');
    expect(asked()[0]!.body).toEqual({
      description: 'Опис',
      template_id: null,
      refine: { proposal_id: proposalId, answers: [{ clarification: 1, text: 'З фонду' }], change: 'Коротше' },
    });
    expect(field(t.change)).toHaveValue('');
    expect(field('Коли?')).toHaveValue('');
  });

  it('keeps the earlier proposal and everything typed while pending and after a failure', async () => {
    const release = held();
    await ready();
    type(t.change, 'Коротше');
    press(t.refine);
    await screen.findByRole('button', { name: t.asking });
    expect(block()).not.toBeNull();
    release(problem(503, 'governance.reading_unavailable'));
    expect(await screen.findByRole('alert')).toHaveTextContent(t.refusal['governance.reading_unavailable']!);
    expect(block()).not.toBeNull();
    expect(field(t.change)).toHaveValue('Коротше');
  });

  it('asks «Що змінити» even when the model asks nothing', async () => {
    patch({ proposal: proposal() });
    await ready();
    expect(field(t.change)).toBeInTheDocument();
    expect(screen.queryByText(t.optional)).toBeNull();
  });

  it('a typed answer holds the person on the page', async () => {
    const router = await ready();
    type(questions[0]!, 'Ми');
    void router.navigate({ to: '/o/$associationId/protocols', params: { associationId: association } });
    expect(await screen.findByRole('dialog', { name: page.leave.title })).toBeInTheDocument();
  });
});

describe('rights (AC-94)', () => {
  it.each([
    ['the ревізор', () => void (position = 'auditor')],
    ['an admin off the board', () => void ((position = null), (admin = true))],
    ['a protocol out of чернетка', () => void (protocol = draft({ state: 'ready_for_signing' }, { proposal: null }))],
  ])('has no button and no proposal for %s', async (_, arrange) => {
    patch({ proposal: proposal() });
    arrange();
    open();
    await loaded();
    await client.invalidateQueries({ queryKey: getGetProtocolQueryKey(association, protocolId) });
    expect(screen.queryByRole('button', { name: t.ask })).toBeNull();
    expect(block()).toBeNull();
  });
});

describe('«Перед PDF»', () => {
  it('words a computed sum that cannot be printed', async () => {
    protocol = draft({ before_pdf: [{ kind: 'value_missing', blocking: true, agenda_item_id: itemId, item_document_id: null }] });
    open();
    await loaded();
    expect(screen.getByText(`${page.item(1)}: ${page.beforePdf.computedMissing}`)).toBeInTheDocument();
  });
});

describe('the sample of an item (AC-134)', () => {
  const second = '00000000-0000-7000-8000-000000001902';
  const s = page.fromSamples;
  const selected = async () => (await screen.findByLabelText<HTMLSelectElement>(t.template)).value;

  it('stands preselected, and a deleted one is none', async () => {
    patch({ template_id: templateId });
    open();
    await loaded();
    expect(await selected()).toBe(templateId);
    press(t.ask);
    await waitFor(() => expect(asked()[0]!.body).toMatchObject({ template_id: templateId }));

    cleanup();
    sent = [];
    patch({ template_id: second, proposal: null });
    open();
    await loaded();
    expect(await selected()).toBe('');
    press(t.ask);
    await waitFor(() => expect(asked()[0]!.body).toMatchObject({ template_id: null }));
  });

  const pick = async (name: string) => fireEvent.click(await screen.findByRole('checkbox', { name: new RegExp(`^${name}`) }));
  const added = () => sent.filter((x) => x.path.endsWith('/agenda-items'));

  it('adds one item for each picked sample, in the order of picking', async () => {
    templates = [
      { id: templateId, name: 'З фонду' },
      { id: second, name: 'Двір' },
    ];
    open();
    await loaded();
    press(s.open);
    await pick('Двір');
    await pick('З фонду');
    press(page.addChosen(2));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(added().map((x) => x.body)).toEqual([{ protocol_revision: 3, template_ids: [second, templateId] }]);
  });

  it('says a sample was deleted, adds nothing and reads the list again', async () => {
    templates = [
      { id: templateId, name: 'З фонду' },
      { id: second, name: 'Двір' },
    ];
    addRefusal = () => {
      templates = [{ id: templateId, name: 'З фонду' }];
      return json(422, { status: 422, errors: [{ pointer: '/template_ids', detail: 'SERVER' }] });
    };
    open();
    await loaded();
    press(s.open);
    await pick('Двір');
    await pick('З фонду');
    press(page.addChosen(2));
    expect(await screen.findByRole('alert')).toHaveTextContent(s.gone);
    await waitFor(() => expect(screen.queryByRole('checkbox', { name: /^Двір/ })).toBeNull());
    expect(button(page.addChosen(1))).toBeEnabled();
    expect(document.body).not.toHaveTextContent('SERVER');
  });

  it('says where samples live when there is none', async () => {
    templates = [];
    open();
    await loaded();
    press(s.open);
    const dialog = await screen.findByRole('dialog', { name: s.title });
    expect(await within(dialog).findByRole('link', { name: s.settings })).toBeInTheDocument();
    expect(within(dialog).queryByRole('checkbox')).toBeNull();
  });
});
