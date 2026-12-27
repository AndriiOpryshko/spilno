import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createBrowserHistory, createMemoryHistory, createRouter, RouterProvider } from '@tanstack/react-router';
import { act, cleanup, configure, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { getConfirmDocumentAmountUrl, getGetDocumentUrl, getReadDocumentUrl, getSaveDocumentCardUrl } from '@/api/gen/endpoints/governance/governance';
import type { DocumentCard, DocumentCardInput, DocumentReading, LibraryDocumentDetail } from '@/api/gen/model';
import { formatUah, uk } from '@/i18n/uk';
import { routeTree } from '@/routeTree.gen';

// The window after a split (AC-82) through the real route tree, over a fake that keeps cards and checks revisions.
const t = uk.documents;
const w = t.window;
configure({ asyncUtilTimeout: 5000 });
const association = '00000000-0000-7000-8000-000000000001';
const member = '00000000-0000-7000-8000-00000000b001';
const protocol = '00000000-0000-7000-8000-000000000f01';
const [a, b, c] = ['00000000-0000-7000-8000-000000000d11', '00000000-0000-7000-8000-000000000d12', '00000000-0000-7000-8000-000000000d13'] as const;
const windowPath = (ids: string[], from?: string) => `/o/${association}/documents/split?ids=${ids.join(',')}${from ? `&protocol=${from}` : ''}`;

const none = { amount_kopiyky: null, confirmed_by_member_id: null, confirmed_at: null };
const emptyCard: DocumentCard = {
  revision: 0, kind: null, number: null, document_date: null, counterparty: null, counterparty_code: null, subject: null, due_text: null, description: null,
  currency: 'UAH', net: none, vat: none, total: none, amounts_state: 'no_card', reading_id: null,
};
const reading = (id: string, over: Partial<DocumentReading> = {}): DocumentReading => ({
  id: id.replace('000d', '000e'), kind: 'invoice', number: '208', document_date: '2027-02-01', counterparty: 'ПП «Модель»', counterparty_code: null, subject: 'Ремонт даху', due_text: null,
  net_kopiyky: null, vat_kopiyky: null, total_kopiyky: 1200000, amounts_issue: null, page_count: null, parts: [], unsaved: true, finished_at: '2027-02-02T10:00:00Z', ...over,
});
const document = (id: string, read: Partial<DocumentReading> | null = {}, over: Partial<LibraryDocumentDetail> = {}): LibraryDocumentDetail => ({
  id,
  used_in: [],
  file: {
    id: id.replace('000d', '0007'), original_name: `part-${id.slice(-1)}.pdf`, media_type: 'application/pdf', size_bytes: 10, sha256: 'x',
    uploaded_by_member_id: member, created_at: '2027-01-10T09:10:00Z',
  },
  card: emptyCard,
  created_by_member_id: member,
  created_at: '2027-01-10T09:10:00Z',
  reading_available: true,
  reading: read && reading(id, read),
  card_reading: null,
  superseded: false,
  versions: [{ id, previous_version_id: null, created_at: '2027-01-10T09:10:00Z' }],
  ...over,
});

let documents: Record<string, LibraryDocumentDetail>;
// Every write, in order: what, which document, the body.
let writes: [string, string, Record<string, unknown>][];
// Answers one write instead of the server; `applied` says whether it happened all the same.
let fail: (what: string, id: string) => { response: () => Response; applied?: boolean } | undefined;
let position: 'member' | 'auditor';

const json = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': status >= 400 ? 'application/problem+json' : 'application/json' } });
const problem = (status: number, code: string) => json(status, { type: 'about:blank', title: 'Problem', status, code, detail: 'server text' });
const conflict = () => problem(409, 'governance.document_card_conflict');
const amountOf = (kopiyky: number | null) => ({ ...none, amount_kopiyky: kopiyky });

function apply(what: string, id: string, body: Record<string, unknown>) {
  const current = documents[id]!;
  if (body.card_revision !== current.card.revision) return conflict();
  let next: DocumentCard;
  if (what === 'save') {
    const { card_revision, net_kopiyky, vat_kopiyky, total_kopiyky, ...fields } = body as unknown as DocumentCardInput;
    next = { ...current.card, ...fields, revision: card_revision + 1, net: amountOf(net_kopiyky ?? null), vat: amountOf(vat_kopiyky ?? null), total: amountOf(total_kopiyky ?? null), amounts_state: total_kopiyky == null ? 'no_amounts' : 'needs_review' };
  } else {
    const confirmed = (x: DocumentCard['net']) => (x.amount_kopiyky === null ? x : { ...x, confirmed_by_member_id: member, confirmed_at: '2027-02-03T10:00:00Z' });
    const { card } = current;
    next = { ...card, revision: card.revision + 1, net: confirmed(card.net), vat: confirmed(card.vat), total: confirmed(card.total), amounts_state: 'confirmed' };
  }
  documents[id] = { ...current, card: next, reading: current.reading && { ...current.reading, unsaved: false } };
  return json(200, documents[id]);
}

function fakeApi(input: RequestInfo | URL, init?: RequestInit): Promise<Response> {
  const path = new URL(String(input), 'http://localhost').pathname;
  if (path.endsWith('/identity/session')) return Promise.resolve(json(200, { account_id: member, email: 'user-1@example.test', is_operator: false }));
  if (path.endsWith('/identity/memberships')) {
    return Promise.resolve(json(200, { items: [{ association_id: association, association_name: 'ОСББ «Липки»', association_state: 'connected', board_member_id: member, position }], next_cursor: null }));
  }
  if (path.endsWith('/board-members')) return Promise.resolve(json(200, { items: [], next_cursor: null }));
  if (path.includes('/files/')) return Promise.resolve(new Response('%PDF'));
  for (const id of [a, b, c]) {
    const what = path === getSaveDocumentCardUrl(association, id) && init?.method === 'PUT' ? 'save' : path === getConfirmDocumentAmountUrl(association, id) ? 'confirm' : undefined;
    if (what) {
      const body = JSON.parse(String(init?.body)) as Record<string, unknown>;
      writes.push([what, id, body]);
      const failure = fail(what, id);
      if (!failure) return Promise.resolve(apply(what, id, body));
      if (failure.applied) apply(what, id, body);
      try {
        return Promise.resolve(failure.response());
      } catch (error) {
        return Promise.reject(error);
      }
    }
    if (path === getReadDocumentUrl(association, id)) {
      documents[id] = { ...documents[id]!, reading: reading(id) };
      return Promise.resolve(json(200, documents[id]));
    }
    if (path === getGetDocumentUrl(association, id) && documents[id]) return Promise.resolve(json(200, documents[id]));
  }
  return Promise.resolve(problem(404, 'governance.not_found'));
}

let queryClient: QueryClient;
function open(path: string, history = createMemoryHistory({ initialEntries: [path] })) {
  queryClient = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  const router = createRouter({ routeTree, context: { queryClient }, history });
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
  return router;
}
const section = (name: string | RegExp) => screen.getByRole('region', { name });
const input = (name: string, label: string) => within(section(name)).getByLabelText(label, { selector: 'input, textarea, select' }) as HTMLInputElement;
const type = (name: string, label: string, value: string) => fireEvent.change(input(name, label), { target: { value } });
const mainButton = () => screen.getByRole('button', { name: w.press }) as HTMLButtonElement;
const planLines = () => within(screen.getByText(w.plan).parentElement!).getAllByRole('listitem').map((li) => li.textContent!.replace(/\s/g, ' '));
const sum = (kopiyky: number) => formatUah(kopiyky / 100).replace(/\s/g, ' ');
const sent = () => writes.map(([what, id]) => `${what} ${id.slice(-1)}`);
const status = () => screen.getAllByRole('status').map((e) => e.textContent).join(' | ');
// Two invoices: №208 for 12 000,00 and №7 for 600,00.
const two = () => ({ [a]: document(a), [b]: document(b, { kind: 'estimate', number: '7', total_kopiyky: 60000 }) });
const A = 'Рахунок № 208';
const B = 'Кошторис № 7';
const ready = async () => {
  await waitFor(() => expect(mainButton()).toBeEnabled());
};

beforeEach(() => {
  documents = two();
  writes = [];
  fail = () => undefined;
  position = 'member';
  vi.stubGlobal('fetch', vi.fn(fakeApi));
  URL.createObjectURL = vi.fn(() => 'blob:0');
  URL.revokeObjectURL = vi.fn();
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe('the window after a split (AC-82)', () => {
  it('shows every document filled with its pages, says what the press will do, and saves nothing by itself', async () => {
    const router = open(windowPath([a, b], protocol));
    await ready();
    expect(screen.getByRole('heading', { level: 1, name: w.title(2) })).toHaveFocus();
    expect(input(A, t.fields.number).value).toBe('208');
    expect(input(B, t.fields.number).value).toBe('7');
    expect(input(A, t.fields.number)).toHaveAccessibleDescription(t.fromModel);
    for (const name of [A, B]) {
      expect(within(section(name)).getByRole('region', { name: `${t.preview}: ${name}` })).toBeInTheDocument();
      for (const hidden of [t.save, t.confirm, t.read]) expect(within(section(name)).queryByRole('button', { name: hidden })).toBeNull();
      expect(within(section(name)).queryByLabelText(t.uploadVersion)).toBeNull();
    }
    expect(planLines()).toEqual([`${A}: Сума до сплати ${sum(1200000)}: ${w.willSaveConfirm}`, `${B}: Сума до сплати ${sum(60000)}: ${w.willSaveConfirm}`]);
    expect(screen.getAllByRole('link', { name: t.backToProtocol }).length).toBeGreaterThan(0);
    expect(writes).toHaveLength(0);
    // Nothing typed: leaving asks nothing.
    void router.navigate({ to: '/o/$associationId/documents', params: { associationId: association } });
    await waitFor(() => expect(router.state.location.pathname).toBe(`/o/${association}/documents`));
    expect(screen.queryByRole('dialog')).toBeNull();
  });

  it('saves and confirms three documents in turn with the revision each save returned, then offers the way back', async () => {
    documents[c] = document(c, { number: '9', vat_kopiyky: 10000, total_kopiyky: 60000 });
    const router = open(windowPath([a, b, c], protocol));
    await ready();
    type(B, t.amount.total, '700');
    expect(planLines()[1]).toBe(`${B}: Сума до сплати ${sum(70000)}: ${w.willSaveConfirm}`);
    expect(planLines()[2]).toContain(`${t.amount.net} ${sum(50000)}, ${t.amount.vat} ${sum(10000)}`);
    fireEvent.click(mainButton());
    expect(await screen.findByText(w.allDone)).toBeInTheDocument();
    expect(sent()).toEqual(['save 1', 'confirm 1', 'save 2', 'confirm 2', 'save 3', 'confirm 3']);
    expect(writes[0]![2]).toEqual({
      card_revision: 0, reading_id: reading(a).id, kind: 'invoice', number: '208', document_date: '2027-02-01', counterparty: 'ПП «Модель»', counterparty_code: null,
      subject: 'Ремонт даху', due_text: null, description: null, net_kopiyky: null, vat_kopiyky: null, total_kopiyky: 1200000,
    });
    expect(writes[1]![2]).toEqual({ card_revision: 1, amount: 'all' });
    expect(writes[2]![2]).toMatchObject({ total_kopiyky: 70000 });
    expect(writes[4]![2]).toMatchObject({ net_kopiyky: 50000, vat_kopiyky: 10000, total_kopiyky: 60000 });
    expect(status()).toContain(w.resultConfirmed(`${A}, ${B}, Рахунок № 9`));
    const open208 = within(section(A)).getByRole('link', { name: w.open });
    expect(open208.getAttribute('href')).toBe(`/o/${association}/documents/${a}?protocol=${protocol}`);
    expect(within(section(A)).queryByLabelText(t.fields.number)).toBeNull();
    // A finished document: no pages, no state said twice, no intro; the cursor is on the end of the window.
    expect(within(section(A)).queryByRole('region', { name: `${t.preview}: ${A}` })).toBeNull();
    expect(within(section(A)).getByText(t.state.confirmed)).toBeInTheDocument();
    expect(within(section(A)).queryByText(w.confirmed)).toBeNull();
    expect(screen.queryByText(w.intro)).toBeNull();
    expect(window.document.activeElement).toHaveTextContent(w.allDone);
    // It stays on the window; the way back is one link.
    expect(router.state.location.pathname).toBe(`/o/${association}/documents/split`);
    fireEvent.click(screen.getAllByRole('link', { name: t.backToProtocol }).at(-1)!);
    await waitFor(() => expect(router.state.location.pathname).toBe(`/o/${association}/protocols/${protocol}`));
    expect(screen.queryByRole('dialog')).toBeNull();
  });

  it('saves without confirming a card without a total or with sums that do not add up, and leaves an empty one', async () => {
    documents = {
      [a]: document(a, { total_kopiyky: null }),
      [b]: document(b, { kind: 'estimate', number: '7', net_kopiyky: 100, vat_kopiyky: 100, total_kopiyky: 300 }),
      [c]: document(c, null),
    };
    open(windowPath([a, b, c]));
    await waitFor(() => expect(screen.getByRole('button', { name: w.pressSave })).toBeEnabled());
    expect(planLines()).toEqual([`${A}: ${w.noSum}`, `${B}: ${w.mismatch}`, `part-3.pdf: ${w.emptyCard}`]);
    fireEvent.click(screen.getByRole('button', { name: w.pressSave }));
    await waitFor(() => expect(status()).toContain(w.resultSaved(`${A}, ${B}`)));
    expect(sent()).toEqual(['save 1', 'save 2']);
    // Without a sum the badge says it all.
    expect(within(section(A)).getByText(t.state.no_amounts)).toBeInTheDocument();
    expect(within(section(A)).queryByText(w.savedSum)).toBeNull();
    expect(within(section(A)).queryByRole('region', { name: `${t.preview}: ${A}` })).toBeNull();
    // The mismatch can still be put right here, beside its pages; the empty card waits.
    expect(input(B, t.amount.total)).toBeEnabled();
    expect(within(section(B)).getByRole('region', { name: `${t.preview}: ${B}` })).toBeInTheDocument();
    expect(screen.getByText(w.intro)).toBeInTheDocument();
    expect(window.document.activeElement?.id).toMatch(/-end$/);
    expect(planLines()[1]).toBe(`${B}: ${w.unconfirmed}`);
    expect(screen.queryByText(w.allDone)).toBeNull();
    const button = screen.getByRole('button', { name: w.pressSave });
    expect(button).toBeDisabled();
    expect(window.document.getElementById(button.getAttribute('aria-describedby')!)).toHaveTextContent(w.nothing);
    // Nothing to send: the way on stands beside the dead button.
    const end = button.closest<HTMLElement>('[id$="-end"]')!;
    expect(within(end).getByRole('link', { name: uk.nav.documents })).toBeInTheDocument();
  });

  it('sends nothing while a ЄДРПОУ looks like a tax number, and says so (AC-96)', async () => {
    open(windowPath([a, b]));
    await ready();
    type(B, t.fields.counterparty_code, '1234567890');
    expect(planLines()[1]).toBe(`${B}: ${w.badCode}`);
    fireEvent.click(mainButton());
    expect(input(B, t.fields.counterparty_code)).toHaveFocus();
    expect(input(B, t.fields.counterparty_code)).toHaveAccessibleDescription(t.taxNumber);
    expect(writes).toHaveLength(0);
  });

  it('sends nothing while one field is broken, and takes the cursor to it', async () => {
    open(windowPath([a, b]));
    await ready();
    type(B, t.amount.total, '12,345');
    expect(planLines()[1]).toBe(`${B}: ${w.badAmount}`);
    fireEvent.click(mainButton());
    expect(input(B, t.amount.total)).toHaveFocus();
    expect(input(B, t.amount.total)).toHaveAccessibleDescription(new RegExp(t.badAmount));
    expect(writes).toHaveLength(0);

    type(B, t.amount.total, '600');
    Object.defineProperty(input(B, t.fields.document_date), 'validity', { value: { badInput: true }, configurable: true });
    fireEvent.click(mainButton());
    expect(input(B, t.fields.document_date)).toHaveFocus();
    expect(within(section(B)).getByText(t.fieldErrors.document_date!)).toBeInTheDocument();
    expect(writes).toHaveLength(0);
  });

  it('shows a refusal at its document, goes on with the others, and the next press sends only the rest', async () => {
    documents[c] = document(c, { number: '9' });
    fail = (what, id) => (id === b && what === 'save' ? { response: () => problem(503, 'governance.storage_unavailable') } : undefined);
    open(windowPath([a, b, c]));
    await ready();
    type(B, t.fields.subject, 'Мій текст');
    fireEvent.click(mainButton());
    await waitFor(() => expect(status()).toContain(w.resultFailed(B)));
    expect(sent()).toEqual(['save 1', 'confirm 1', 'save 2', 'save 3', 'confirm 3']);
    expect(status()).toContain(w.resultConfirmed(`${A}, Рахунок № 9`));
    expect(within(section(B)).getByRole('alert')).toHaveTextContent(t.refusal['governance.storage_unavailable']!);
    expect(screen.getByRole('heading', { level: 2, name: B })).toHaveFocus();
    expect(input(B, t.fields.subject).value).toBe('Мій текст');

    fail = () => undefined;
    writes = [];
    fireEvent.click(mainButton());
    expect(await screen.findByText(w.allDone)).toBeInTheDocument();
    expect(sent()).toEqual(['save 2', 'confirm 2']);
    expect(writes[0]![2]).toMatchObject({ card_revision: 0, subject: 'Мій текст' });
  });

  it('only confirms a card whose confirmation was refused after the save', async () => {
    fail = (what, id) => (id === a && what === 'confirm' ? { response: () => problem(503, 'governance.storage_unavailable') } : undefined);
    open(windowPath([a, b]));
    await ready();
    fireEvent.click(mainButton());
    await waitFor(() => expect(status()).toContain(w.resultFailed(A)));
    await ready();
    expect(planLines()[0]).toBe(`${A}: Сума до сплати ${sum(1200000)}: ${w.willConfirm}`);
    fail = () => undefined;
    writes = [];
    fireEvent.click(mainButton());
    expect(await screen.findByText(w.allDone)).toBeInTheDocument();
    expect(writes).toEqual([['confirm', a, { card_revision: 1, amount: 'all' }]]);
  });

  const lostAnswer = () => {
    throw new TypeError('Failed to fetch');
  };

  it.each(['save', 'confirm'])('counts a %s whose answer was lost as done when the server has it', async (lost) => {
    fail = (what, id) => (id === b && what === lost ? { applied: true, response: lostAnswer } : undefined);
    open(windowPath([a, b]));
    await ready();
    fireEvent.click(mainButton());
    expect(await screen.findByText(w.allDone)).toBeInTheDocument();
    expect(sent()).toEqual(['save 1', 'confirm 1', 'save 2', 'confirm 2']);
    expect(status()).toContain(w.resultConfirmed(`${A}, ${B}`));
    expect(status()).not.toContain(w.resultFailed(B));
  });

  it('does not go on to confirm after a lost save when the card has changed more than that', async () => {
    fail = (what, id) => {
      if (id !== b || what !== 'save') return undefined;
      return {
        response: () => {
          // Saved, and then saved again by somebody else with the same values.
          apply('save', b, writes.at(-1)![2]);
          documents[b] = { ...documents[b]!, card: { ...documents[b]!.card, revision: 2 } };
          return lostAnswer();
        },
      };
    };
    open(windowPath([a, b]));
    await ready();
    fireEvent.click(mainButton());
    await waitFor(() => expect(status()).toContain(w.resultFailed(B)));
    expect(sent()).toEqual(['save 1', 'confirm 1', 'save 2']);
    expect(within(section(B)).getByRole('alert')).toHaveTextContent(t.failed);
    fail = () => undefined;
    writes = [];
    await ready();
    fireEvent.click(mainButton());
    expect(await screen.findByText(w.allDone)).toBeInTheDocument();
    expect(writes).toEqual([['confirm', b, { card_revision: 2, amount: 'all' }]]);
  });

  // The write `held` waits until it is released.
  const hold = (held: string) => {
    let release = () => {};
    const gate = new Promise<void>((resolve) => (release = resolve));
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: RequestInfo | URL, init?: RequestInit) => {
        const response = await fakeApi(url, init);
        if (String(url).includes(held) && init?.method && init.method !== 'GET') await gate;
        return response;
      }),
    );
    return () => act(async () => release());
  };
  const settled = () => act(() => new Promise((resolve) => setTimeout(resolve, 50)));
  const unload = () => {
    const event = new Event('beforeunload', { cancelable: true });
    window.dispatchEvent(event);
    return event.defaultPrevented;
  };

  it.each([
    ['save', getSaveDocumentCardUrl(association, a), ['save 1']],
    ['confirmation', getConfirmDocumentAmountUrl(association, a), ['save 1', 'confirm 1']],
  ])('asks before leaving a running press, and sends nothing after its %s once the person has gone', async (_, held, expected) => {
    const release = hold(held);
    // Only a browser history listens to the window.
    window.history.replaceState(null, '', windowPath([a, b]));
    const history = createBrowserHistory();
    const router = open(windowPath([a, b]), history);
    await ready();
    expect(unload()).toBe(false);
    fireEvent.click(mainButton());
    await waitFor(() => expect(sent()).toEqual(expected));
    expect(unload()).toBe(true);
    void router.navigate({ to: '/o/$associationId/documents', params: { associationId: association } });
    const dialog = await screen.findByRole('dialog', { name: w.leave.title });
    expect(dialog).toHaveAccessibleDescription(w.leave.text);
    fireEvent.click(within(dialog).getByRole('button', { name: uk.protocolPage.leave.go }));
    await waitFor(() => expect(router.state.location.pathname).toBe(`/o/${association}/documents`));
    await release();
    await settled();
    expect(sent()).toEqual(expected);
    cleanup();
    history.destroy();
  });

  it('stops a running press when the window is left without a question', async () => {
    const release = hold(getSaveDocumentCardUrl(association, a));
    const router = open(windowPath([a, b]));
    await ready();
    fireEvent.click(mainButton());
    await waitFor(() => expect(sent()).toEqual(['save 1']));
    void router.navigate({ to: '/sign-in' });
    await waitFor(() => expect(router.state.location.pathname).toBe('/sign-in'));
    await waitFor(() => expect(screen.queryByRole('heading', { level: 1, name: w.title(2) })).toBeNull());
    await release();
    await settled();
    expect(sent()).toEqual(['save 1']);
  });

  it('does not save a card that holds only the date of the upload', async () => {
    documents = { [a]: document(a), [b]: document(b, null, { card: { ...emptyCard, document_date: '2027-01-10' } }) };
    open(windowPath([a, b]));
    await ready();
    expect(planLines()[1]).toBe(`part-2.pdf: ${w.emptyCard}`);
    fireEvent.click(mainButton());
    await waitFor(() => expect(status()).toContain(w.resultConfirmed(A)));
    expect(sent()).toEqual(['save 1', 'confirm 1']);
  });

  it('opens a document the model found without values as an empty card that can be read', async () => {
    const nothing = { kind: null, number: null, document_date: null, counterparty: null, counterparty_code: null, subject: null, total_kopiyky: null };
    documents = { ...two(), [c]: document(c, nothing, { card: { ...emptyCard, document_date: '2027-01-10' } }) };
    open(windowPath([a, b, c]));
    await ready();
    expect(planLines()[2]).toBe(`part-3.pdf: ${w.emptyCard}`);
    expect(input('part-3.pdf', t.fields.number).value).toBe('');
    expect(within(section('part-3.pdf')).getByRole('button', { name: t.read })).toBeEnabled();
  });

  it('says in the plan that a document could not be loaded', async () => {
    vi.stubGlobal('fetch', vi.fn((url: RequestInfo | URL, init?: RequestInit) => (String(url).includes(b) ? Promise.resolve(problem(500, 'system.internal')) : fakeApi(url, init))));
    open(windowPath([a, b]));
    await ready();
    expect(planLines()[1]).toBe(`${t.parts.noKind}: ${uk.association.requestFailed}`);
  });

  it('never writes over a card somebody else changed, until the current one is asked for', async () => {
    open(windowPath([a, b]));
    await ready();
    documents[a] = { ...documents[a]!, card: { ...emptyCard, revision: 4, number: '99', amounts_state: 'no_amounts' }, reading: reading(a, { unsaved: false }) };
    fireEvent.click(mainButton());
    await waitFor(() => expect(status()).toContain(w.resultFailed(A)));
    // The other document's save reads this one again: the name follows the server, the typed values stay.
    await waitFor(() => expect(section('№ 99')).toBeInTheDocument());
    expect(within(section('№ 99')).getByRole('alert')).toHaveTextContent(t.refusal['governance.document_card_conflict']!);
    expect(input('№ 99', t.fields.number).value).toBe('208');
    expect(documents[a]!.card.number).toBe('99');
    fireEvent.click(within(section('№ 99')).getByRole('button', { name: t.loadCurrent }));
    await waitFor(() => expect(within(section('№ 99')).getByRole('link', { name: w.open })).toBeInTheDocument());
  });

  it('stops when the session is gone', async () => {
    fail = () => ({ response: () => problem(401, 'identity.session_required') });
    const router = open(windowPath([a, b]));
    await ready();
    fireEvent.click(mainButton());
    await waitFor(() => expect(router.state.location.pathname).toBe('/sign-in'));
    expect(sent()).toEqual(['save 1']);
  });

  it('takes one press at a time and locks the fields meanwhile', async () => {
    vi.stubGlobal('fetch', vi.fn((url: RequestInfo | URL, init?: RequestInit) => (init?.method === 'PUT' ? new Promise(() => {}) : fakeApi(url, init))));
    open(windowPath([a, b]));
    await ready();
    fireEvent.click(mainButton());
    expect(screen.getByRole('button', { name: w.pressing })).toBeDisabled();
    expect(input(B, t.fields.number)).toBeDisabled();
    fireEvent.click(screen.getByRole('button', { name: w.pressing }));
    const saves = () => vi.mocked(fetch).mock.calls.filter(([, init]) => init?.method === 'PUT');
    await waitFor(() => expect(saves()).toHaveLength(1));
  });

  it('asks once before leaving what was typed', async () => {
    const router = open(windowPath([a, b]));
    await ready();
    type(A, t.fields.number, '1');
    type(B, t.fields.number, '2');
    void router.navigate({ to: '/o/$associationId/documents', params: { associationId: association } });
    expect(await screen.findByRole('dialog', { name: uk.protocolPage.leave.title })).toBeInTheDocument();
    expect(screen.getAllByRole('dialog')).toHaveLength(1);
    fireEvent.click(screen.getByRole('button', { name: uk.protocolPage.leave.stay }));
    await waitFor(() => expect(input(A, t.fields.number).value).toBe('1'));
    expect(router.state.location.pathname).toBe(`/o/${association}/documents/split`);
  });

  it('fills a document that opened without values on request', async () => {
    documents = { [a]: document(a), [b]: document(b, null) };
    open(windowPath([a, b]));
    await ready();
    expect(within(section(A)).queryByRole('button', { name: t.read })).toBeNull();
    fireEvent.click(within(section('part-2.pdf')).getByRole('button', { name: t.read }));
    await waitFor(() => expect(input(A, t.fields.number).value).toBe('208'));
    // Both are invoices № 208 now.
    await waitFor(() => expect(input(`${A} (2)`, t.fields.number).value).toBe('208'));
  });

  it('gives a reader the fields off and nothing to press', async () => {
    position = 'auditor';
    open(windowPath([a, b]));
    const number = await waitFor(() => input(A, t.fields.number));
    // No prefill for a reader.
    expect(number.value).toBe('');
    expect(number).toBeDisabled();
    expect(screen.getByText(uk.association.boardOnly)).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: w.press })).toBeNull();
    expect(screen.queryByRole('button', { name: w.pressSave })).toBeNull();
    expect(screen.queryByRole('button', { name: t.read })).toBeNull();
  });

  it('says at its place that a document is gone, replaced or already confirmed, and does the others', async () => {
    const at = '2027-02-03T10:00:00Z';
    const confirmed: DocumentCard = { ...emptyCard, revision: 2, number: '3', total: { amount_kopiyky: 500, confirmed_by_member_id: member, confirmed_at: at }, amounts_state: 'confirmed' };
    documents = { [b]: document(b), [c]: document(c, null, { card: confirmed }) };
    open(windowPath([a, b, c]));
    await ready();
    expect(within(section(t.parts.noKind)).getByText(t.notFound)).toBeInTheDocument();
    expect(within(section('№ 3')).getByText(t.state.confirmed)).toBeInTheDocument();
    expect(within(section('№ 3')).getByRole('link', { name: w.open })).toBeInTheDocument();
    fireEvent.click(mainButton());
    expect(await screen.findByText(w.allDone)).toBeInTheDocument();
    expect(sent()).toEqual(['save 2', 'confirm 2']);
    cleanup();

    documents = { [a]: document(a, {}, { superseded: true }), [b]: document(b, { number: '5' }) };
    open(windowPath([a, b]));
    await ready();
    expect(within(section(A)).getByRole('link', { name: t.latest })).toBeInTheDocument();
    expect(planLines()[0]).toBe(`${A}: ${w.replaced}`);
  });

  it.each([
    ['nothing is left', windowPath([a, b])],
    ['the address names no document', `/o/${association}/documents/split?ids=7`],
  ])('answers «not found» with the way back when %s', async (_, path) => {
    documents = {};
    open(path);
    expect(await screen.findByText(t.notFound)).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: w.press })).toBeNull();
    expect(screen.getAllByRole('link', { name: uk.nav.documents }).length).toBeGreaterThan(0);
  });
});
