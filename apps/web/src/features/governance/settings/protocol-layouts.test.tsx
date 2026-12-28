import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRootRoute, createRoute, createRouter, RouterProvider } from '@tanstack/react-router';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { getPreviewProtocolQueryKey } from '@/api/gen/endpoints/governance/governance';
import { uk } from '@/i18n/uk';
import { membershipsOf } from '@/test/memberships';

import { ProtocolLayouts } from './protocol-layouts';

const id = '00000000-0000-7000-8000-000000000001';
const t = uk.protocolLayouts;
const url = `/api/governance/associations/${id}/protocol-layouts`;
const standard = 'Стандартний текст {підписи}';

const own = { id: 'l1', revision: 2, name: 'Наш', body: 'Наш текст', is_default: true, used_by_drafts: 3, example_file: null, changed_by_member_id: 'm' };
const other = { ...own, id: 'l2', revision: 5, name: 'Короткий', body: 'Короткий текст', is_default: false, used_by_drafts: 0 };

const json = (status: number, body: unknown) =>
  new Response(status === 204 ? null : JSON.stringify(body), { status, headers: { 'Content-Type': status >= 400 ? 'application/problem+json' : 'application/json' } });
const problem = (status: number, code?: string, errors: [string, string][] = []) =>
  json(status, { status, code, detail: 'SERVER DETAIL', errors: errors.map(([pointer, detail]) => ({ pointer, detail })) });
const pdf = (words: string) => new Response(words, { status: 200, headers: { 'Content-Type': 'application/pdf' } });

let items: (typeof own)[];
let position: 'head' | 'auditor';
let write: (method: string, body: Record<string, unknown>) => Response;
let preview: (body: string) => Response;
let sent: { method: string; url: string; body?: Record<string, unknown> }[];
let previews: string[];

function fakeApi(input: RequestInfo | URL, init?: RequestInit) {
  const full = new URL(String(input), 'http://localhost');
  const path = full.pathname;
  const method = init?.method ?? 'GET';
  if (path.endsWith('/identity/memberships')) return Promise.resolve(json(200, membershipsOf(id, position)));
  if (path.endsWith('/identity/session')) return Promise.resolve(json(200, { account_id: 'a', email: 'user-1@example.test', is_operator: false, hosted: false }));
  const body = init?.body ? (JSON.parse(String(init.body)) as Record<string, unknown>) : undefined;
  if (path.endsWith('/sample-previews')) {
    previews.push(body!.layout_body as string);
    return Promise.resolve(preview(body!.layout_body as string));
  }
  if (method !== 'GET') {
    sent.push({ method, url: path + full.search, body });
    return Promise.resolve(write(method, body ?? {}));
  }
  return Promise.resolve(path === url ? json(200, { items, standard_body: standard }) : json(404, {}));
}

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
    return { promise: Promise.resolve({ numPages: 1, getPage: () => Promise.resolve(page) }), destroy: () => Promise.resolve() };
  },
}));

let client: QueryClient;
function open() {
  client = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  const root = createRootRoute();
  const page = (path: string, component: () => React.ReactNode) => createRoute({ getParentRoute: () => root, path, component });
  const router = createRouter({
    routeTree: root.addChildren([page('/', () => <ProtocolLayouts associationId={id} />), page('/other', () => null), page('/o/$associationId/roster', () => null)]),
    history: createMemoryHistory({ initialEntries: ['/'] }),
  });
  render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
  return router;
}

const press = async (name: string) => fireEvent.click(await screen.findByRole('button', { name }));
const field = (label: string) => screen.getByLabelText(label) as HTMLTextAreaElement;
const type = (label: string, value: string) => fireEvent.change(field(label), { target: { value } });
const shows = (words: string) => waitFor(() => expect(screen.getByRole('region', { name: t.pages })).toHaveTextContent(words), { timeout: 3000 });

beforeEach(() => {
  items = [own, other];
  position = 'head';
  sent = [];
  previews = [];
  write = (method) => (method === 'DELETE' ? json(204, null) : json(method === 'POST' ? 201 : 200, own));
  preview = (body) => pdf(body);
  vi.stubGlobal('fetch', vi.fn(fakeApi));
  vi.stubGlobal('matchMedia', () => ({ matches: true, addEventListener: () => {}, removeEventListener: () => {} }));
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
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe('the list (AC-127)', () => {
  it('shows the standard layout first, never changed or deleted, and marks the default', async () => {
    open();
    const list = await screen.findByRole('list', { name: t.title });
    const rows = within(list).getAllByRole('listitem');
    expect(rows.map((r) => r.querySelector('p')!.textContent)).toEqual([t.standard, `Наш${t.default}`, 'Короткий']);
    expect(within(rows[0]!).getAllByRole('button').map((b) => b.getAttribute('aria-label'))).toEqual([
      t.viewLabel(t.standard),
      t.copyLabel(t.standard),
      t.makeDefaultLabel(t.standard),
    ]);
  });

  it('makes a layout the default, and the standard again by taking it off the current one', async () => {
    open();
    await press(t.makeDefaultLabel('Короткий'));
    await waitFor(() => expect(sent).toHaveLength(1));
    expect(sent[0]).toEqual({ method: 'PUT', url: `${url}/l2?revision=5`, body: { name: 'Короткий', body: 'Короткий текст', is_default: true, facts_confirmed: false, remove_example_file: false } });
    await press(t.makeDefaultLabel(t.standard));
    await waitFor(() => expect(sent).toHaveLength(2));
    expect(sent[1]!.url).toBe(`${url}/l1?revision=2`);
    expect(sent[1]!.body).toMatchObject({ is_default: false });
  });

  it('makes the preview of an open protocol fresh after a change', async () => {
    open();
    const preview = getPreviewProtocolQueryKey(id, 'p1', { proposals: false });
    client.setQueryData(preview, { data: 'old pages' });
    await press(t.makeDefaultLabel('Короткий'));
    await waitFor(() => expect(client.getQueryState(preview)!.isInvalidated).toBe(true));
  });

  it('says why a change was refused, in our words', async () => {
    write = () => problem(409, 'governance.layout_conflict');
    open();
    await press(t.makeDefaultLabel('Короткий'));
    expect(await screen.findByRole('alert')).toHaveTextContent(t.refusal['governance.layout_conflict']);
    expect(document.body).not.toHaveTextContent('SERVER DETAIL');
  });

  it('tells how many protocols being formed follow a deleted layout (AC-129)', async () => {
    open();
    await press(t.deleteLabel('Наш'));
    expect(screen.getByRole('dialog')).toHaveTextContent(t.deleteText(3, true));
    fireEvent.click(within(screen.getByRole('dialog')).getByRole('button', { name: uk.confirmDelete.confirm }));
    await waitFor(() => expect(sent).toEqual([{ method: 'DELETE', url: `${url}/l1?revision=2`, body: undefined }]));
  });

  it('keeps at most 10, with the reason on the button', async () => {
    items = Array.from({ length: 10 }, (_, i) => ({ ...other, id: `l${i}`, name: `Вигляд ${i}` }));
    open();
    const add = await screen.findByRole('button', { name: t.add });
    expect(add).toHaveAttribute('aria-disabled', 'true');
    expect(add).toHaveAccessibleDescription(t.limit(10));
    fireEvent.click(add);
    expect(screen.queryByRole('form')).toBeNull();
  });

  it('lets the ревізор see the layouts and their pages, and change nothing (AC-132)', async () => {
    position = 'auditor';
    open();
    await press(t.viewLabel('Наш'));
    expect(field(t.body)).toHaveAttribute('readonly');
    expect(screen.queryByRole('button', { name: t.save })).toBeNull();
    expect(screen.queryByLabelText(t.name)).toBeNull();
    await shows('Наш текст');
    await press(t.close);
    for (const name of [t.add, t.deleteLabel('Наш'), t.makeDefaultLabel('Короткий'), t.copyLabel(t.standard)]) expect(screen.queryByRole('button', { name })).toBeNull();
    expect(sent).toEqual([]);
  });
});

describe('the editor (AC-127, AC-128)', () => {
  const start = async () => {
    open();
    await press(t.add);
    await screen.findByRole('form', { name: t.newTitle });
  };

  it('starts from the standard text and puts a variable or a table at the caret', async () => {
    await start();
    expect(field(t.body).value).toBe(standard);
    await shows(standard);
    fireEvent.focus(field(t.body));
    field(t.body).setSelectionRange(0, 0);
    await press('{номер_протоколу}');
    expect(field(t.body).value).toBe(`{номер_протоколу}${standard}`);
    await press(uk.protocolPage.insertTable);
    expect(field(t.body).value).toContain('|  |  |');
  });

  it('saves and closes', async () => {
    await start();
    type(t.name, 'Мій');
    await press(t.save);
    expect(await screen.findByText(t.saved)).toBeInTheDocument();
    expect(sent[0]).toEqual({ method: 'POST', url, body: { name: 'Мій', body: standard, is_default: false, facts_confirmed: false, remove_example_file: false } });
  });

  it('asks for the name and the text before sending', async () => {
    await start();
    type(t.body, '  ');
    await press(t.save);
    expect(screen.getByText(t.fieldErrors.name)).toBeInTheDocument();
    expect(screen.getByText(t.fieldErrors.body)).toBeInTheDocument();
    expect(sent).toEqual([]);
  });

  it('names every reason of a refusal and keeps what was typed', async () => {
    const rules = ['missing {підписи}', 'unknown {щось}', 'doubled {підписи}', 'misplaced {розгляд}', 'shared_line {підписи}'];
    write = () => problem(422, 'governance.layout_invalid', rules.map((r) => ['/body', r]));
    await start();
    type(t.name, 'Мій');
    type(t.body, 'Свій текст');
    await press(t.save);
    expect(await screen.findByText(t.rules.missing!('{підписи}'))).toBeInTheDocument();
    for (const rule of rules) {
      const [name, variable] = rule.split(' ');
      expect(screen.getByText(t.rules[name!]!(variable!))).toBeInTheDocument();
    }
    expect(field(t.body).value).toBe('Свій текст');
    expect(field(t.name).value).toBe('Мій');
    expect(field(t.body)).toHaveAttribute('aria-invalid', 'true');
  });

  it('keeps the last good pages beside an invalid text', async () => {
    preview = (body) => (body === 'зламаний' ? problem(422, 'governance.layout_invalid', [['/layout_body', 'missing {підписи}']]) : pdf(body));
    await start();
    await shows(standard);
    type(t.body, 'зламаний');
    expect(await screen.findByText(t.stale, {}, { timeout: 3000 })).toBeInTheDocument();
    expect(screen.getByText(t.rules.missing!('{підписи}'))).toBeInTheDocument();
    expect(screen.getByRole('region', { name: t.pages })).toHaveTextContent(standard);
    type(t.body, 'добрий');
    await shows('добрий');
    expect(screen.queryByText(t.stale)).toBeNull();
  });

  it('waits for a pause in typing before the preview', async () => {
    await start();
    await shows(standard);
    for (const text of ['а', 'аб', 'абв']) type(t.body, text);
    await shows('абв');
    expect(previews).toEqual([standard, 'абв']);
  });

  it('lists typed facts and saves them on a second press; a changed text asks again (AC-123)', async () => {
    write = (_, body) => (body.facts_confirmed ? json(201, own) : problem(409, 'governance.sample_facts_unconfirmed', [['/body', '1 234,00']]));
    await start();
    type(t.name, 'Мій');
    await press(t.save);
    expect(await screen.findByRole('alert')).toHaveTextContent('1 234,00');
    type(t.body, `${standard} інше`);
    expect(screen.queryByRole('button', { name: t.facts.confirm })).toBeNull();
    await press(t.save);
    await press(t.facts.confirm);
    await waitFor(() => expect(sent.at(-1)!.body).toMatchObject({ facts_confirmed: true, body: `${standard} інше` }));
    expect(await screen.findByText(t.saved)).toBeInTheDocument();
  });

  it.each([
    ['governance.layout_limit_reached', t.limit(10)],
    ['system.internal', t.failed],
  ])('says %s in our words', async (code, words) => {
    write = () => problem(code === 'system.internal' ? 500 : 409, code);
    await start();
    type(t.name, 'Мій');
    await press(t.save);
    expect(await screen.findByRole('alert')).toHaveTextContent(words);
    expect(document.body).not.toHaveTextContent('SERVER DETAIL');
  });

  it('keeps the text on a change over somebody else’s and loads the current one', async () => {
    write = () => problem(409, 'governance.layout_conflict');
    open();
    await press(t.editLabel('Наш'));
    type(t.body, 'Моя правка');
    await press(t.save);
    expect(await screen.findByRole('alert')).toHaveTextContent(t.conflict);
    expect(field(t.body).value).toBe('Моя правка');
    items = [{ ...own, revision: 3, body: 'Чужий текст' }];
    await press(t.load);
    await waitFor(() => expect(field(t.body).value).toBe('Чужий текст'));
  });

  it('asks before leaving unsaved text', async () => {
    const router = open();
    await press(t.add);
    await screen.findByRole('form', { name: t.newTitle });
    type(t.name, 'Мій');
    void router.navigate({ to: '/other' as '/' });
    expect(await screen.findByText(uk.protocolPage.leave.title)).toBeInTheDocument();
  });
});
