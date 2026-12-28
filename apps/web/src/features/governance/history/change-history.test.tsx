import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRootRoute, createRouter, RouterProvider } from '@tanstack/react-router';
import { cleanup, fireEvent, render, screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { ChangeHistoryField, type ChangeHistoryEntry } from '@/api/gen/model';
import { historyFieldLabels, uk } from '@/i18n/uk';

import { ChangeHistory } from './change-history';

const t = uk.history;
const entry = (over: Partial<ChangeHistoryEntry>): ChangeHistoryEntry => ({
  id: crypto.randomUUID(),
  changed_at: '2026-11-05T09:05:00Z',
  section: 'fund',
  action: 'changed',
  subject: null,
  changed_by_name: 'Test User',
  changed_by_email: 'user-1@example.test',
  changes: [],
  ...over,
});
const change = (field: ChangeHistoryField, old: string | null, next: string | null) => ({ field, old, new: next });

let pages: ChangeHistoryEntry[][];
let refusal: { status: number; code?: string } | undefined;

const answer = (input: RequestInfo | URL) => {
  const url = new URL(String(input), 'http://localhost');
  const json = (status: number, body: unknown) => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
  if (refusal) return json(refusal.status, { status: refusal.status, code: refusal.code });
  const page = Number(url.searchParams.get('cursor') ?? 0);
  return json(200, { items: pages[page] ?? [], next_cursor: page + 1 < pages.length ? String(page + 1) : null });
};

function open(client = new QueryClient()) {
  const root = createRootRoute({
    component: () => (
      <QueryClientProvider client={client}>
        <ChangeHistory associationId="a1" />
      </QueryClientProvider>
    ),
  });
  const router = createRouter({ routeTree: root, history: createMemoryHistory({ initialEntries: ['/'] }) });
  render(<RouterProvider router={router} />);
  return router;
}

const headings = async () => (await screen.findAllByRole('heading', { level: 3 })).map((h) => h.textContent);
// What the list shows under one field's label.
const valuesOf = (field: ChangeHistoryField) => [...screen.getByText(historyFieldLabels[field], { selector: 'dt' }).parentElement!.querySelectorAll('dd')].map((d) => d.textContent!.replace(/\s/g, ' '));

beforeEach(() => {
  pages = [[]];
  refusal = undefined;
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => answer(input)));
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe('ChangeHistory', () => {
  it('heads a split, a new version and a deleted document, and a version of the same name is headed as new and lists no name', async () => {
    pages = [
      [
        entry({ section: 'document', action: 'deleted', subject: 'scan.pdf', changes: [change('file_name', 'scan.pdf', null), change('split_into', null, 'a.pdf; b.pdf')] }),
        entry({ section: 'document', action: 'created', changes: [change('file_name', 'old.pdf', 'new.pdf')] }),
        entry({ section: 'document', action: 'created', changes: [change('file_name', 'same.pdf', 'same.pdf')] }),
        entry({ section: 'document', action: 'created', changes: [change('file_name', null, 'first.pdf')] }),
        entry({ section: 'document', action: 'deleted', changes: [change('number', '14', null)] }),
      ],
    ];
    open();
    expect(await headings()).toEqual([t.split, t.newVersion, t.newVersion, t.headings.document.created, t.headings.document.deleted]);
    const [split, version, same, first, deleted] = screen.getAllByRole('listitem');
    expect(within(split!).getByText('a.pdf; b.pdf')).toBeInTheDocument();
    expect(version!).toHaveTextContent(`${t.old}: old.pdf${t.new}: new.pdf`);
    expect(same!.querySelector('dl')).toBeNull();
    expect([...first!.querySelectorAll('dd')].map((d) => d.textContent)).toEqual(['first.pdf']);
    expect([...deleted!.querySelectorAll('dd')].map((d) => d.textContent)).toEqual(['14']);
  });

  it('names who: the name with the mail, the admin with a mail and the admin without one', async () => {
    pages = [[entry({}), entry({ changed_by_name: null, changed_by_email: 'admin@example.test' }), entry({ changed_by_name: null, changed_by_email: null })]];
    open();
    const [person, mailed, bare] = await screen.findAllByRole('listitem');
    expect(person).toHaveTextContent('05.11.2026, 11:05 · Test User · user-1@example.test');
    expect(mailed).toHaveTextContent(`${t.admin} · admin@example.test`);
    expect(bare!.querySelector('time')!.parentElement!.textContent).toBe(`05.11.2026, 11:05 · ${t.admin}`);
  });

  it('labels every field and words money, dates, marks, names and areas, never a code', async () => {
    const values: Partial<Record<ChangeHistoryField, [string | null, string | null]>> = {
      total_kopiyky: [null, '1234567'],
      contribution_kopiyky: ['750', '800'],
      term_start: ['2026-01-05', '2026-02-01'],
      has_managing_company: [null, 'true'],
      net_confirmed: ['true', null],
      position: ['member', 'auditor'],
      kind: [null, 'invoice'],
      share_part: [null, '400000'],
      layout_default: [null, 'true'],
    };
    const fields = Object.values(ChangeHistoryField);
    pages = [[entry({ changes: fields.map((field) => change(field, ...(values[field] ?? ['1', '2']))) })]];
    open();
    await headings();
    // Some forms share a word («Банк»): those belong to different sections.
    for (const field of fields) expect(screen.getAllByText(historyFieldLabels[field], { selector: 'dt' }).length).toBeGreaterThan(0);
    const was = (old: string, next: string) => [`${t.old}: ${old}`, `${t.new}: ${next}`];
    const none = uk.protocolPage.missingSum;
    expect(valuesOf('total_kopiyky')).toEqual(was(none, '12 345,67 грн'));
    expect(valuesOf('contribution_kopiyky')).toEqual(was('7,50 грн', '8,00 грн'));
    expect(valuesOf('term_start')).toEqual(was('05.01.2026', '01.02.2026'));
    expect(valuesOf('has_managing_company')).toEqual(was(t.no, t.yes));
    expect(valuesOf('net_confirmed')).toEqual(was(t.yes, t.no));
    expect(valuesOf('layout_default')).toEqual(was(t.no, t.yes));
    expect(valuesOf('position')).toEqual(was(uk.association.roster.position.member, uk.association.roster.position.auditor));
    expect(valuesOf('kind')).toEqual(was(none, uk.documents.kind.invoice));
    expect(valuesOf('share_part')).toEqual(was(none, '4 000,00'));
  });

  it('labels the move of the storage and the files left behind (AC-70)', async () => {
    pages = [[entry({ changes: [change('storage_move_to', null, 'osbb-2@example.test'), change('files_left_behind', null, '2')] })]];
    open();
    await headings();
    expect(screen.getByText('Перенесення файлів на акаунт', { selector: 'dt' })).toBeInTheDocument();
    expect(screen.getByText('Файлів залишилося в старому акаунті', { selector: 'dt' })).toBeInTheDocument();
    expect(valuesOf('files_left_behind')).toEqual([`${t.old}: ${uk.protocolPage.missingSum}`, `${t.new}: 2`]);
  });

  it('shows only the new value of what was created', async () => {
    pages = [[entry({ action: 'created', changes: [change('fund_name', null, 'Тестовий фонд')] })]];
    open();
    await headings();
    expect(valuesOf('fund_name')).toEqual(['Тестовий фонд']);
  });

  it('says there is nothing', async () => {
    open();
    expect(await screen.findByText(t.empty)).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: t.more })).toBeNull();
  });

  it('appends the next page', async () => {
    pages = [[entry({ section: 'requisites' })], [entry({ section: 'template' })]];
    open();
    fireEvent.click(await screen.findByRole('button', { name: t.more }));
    expect(await screen.findByText(t.headings.template.changed)).toBeInTheDocument();
    expect(await headings()).toEqual([t.headings.requisites.changed, t.headings.template.changed]);
    expect(screen.queryByRole('button', { name: t.more })).toBeNull();
  });

  const failSecondPage = (status: number, code?: string) =>
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) =>
      String(input).includes('cursor=') ? new Response(JSON.stringify({ status, code }), { status }) : answer(input)));

  it('keeps the loaded entries when the next page fails, and reads it again', async () => {
    pages = [[entry({ section: 'requisites' })], [entry({ section: 'template' })]];
    open();
    await headings();
    failSecondPage(500);
    fireEvent.click(screen.getByRole('button', { name: t.more }));
    expect(await screen.findByRole('alert')).toHaveTextContent(uk.association.requestFailed);
    expect(await headings()).toEqual([t.headings.requisites.changed]);
    expect(screen.queryByRole('button', { name: t.more })).toBeNull();
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => answer(input)));
    fireEvent.click(screen.getByRole('button', { name: uk.association.retry }));
    expect(await screen.findByText(t.headings.template.changed)).toBeInTheDocument();
    expect(await headings()).toEqual([t.headings.requisites.changed, t.headings.template.changed]);
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it.each([
    [401, 'identity.session_required', '/sign-in'],
    [403, 'identity.not_current_member', '/no-access'],
  ])('leaves the list on a %s of the next page', async (status, code, path) => {
    pages = [[entry({})], [entry({})]];
    const router = open();
    await headings();
    failSecondPage(status, code);
    fireEvent.click(screen.getByRole('button', { name: t.more }));
    await vi.waitFor(() => expect(router.state.location.pathname).toBe(path));
  });

  it('shows nothing when the next page finds the association disabled', async () => {
    pages = [[entry({})], [entry({})]];
    open();
    await headings();
    failSecondPage(403, 'identity.association_disabled');
    fireEvent.click(screen.getByRole('button', { name: t.more }));
    await vi.waitFor(() => expect(screen.queryByRole('heading')).toBeNull());
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it('holds «Показати ще» while the list is read again on opening', async () => {
    pages = [[entry({})], [entry({})]];
    const client = new QueryClient();
    open(client);
    await headings();
    cleanup();
    vi.stubGlobal('fetch', vi.fn(() => new Promise<Response>(() => {})));
    open(client);
    expect(await screen.findByRole('button', { name: t.more })).toBeDisabled();
  });

  it('says a failed read and reads again', async () => {
    refusal = { status: 500 };
    open();
    expect(await screen.findByRole('alert')).toHaveTextContent(uk.association.requestFailed);
    refusal = undefined;
    fireEvent.click(screen.getByRole('button', { name: uk.association.retry }));
    expect(await screen.findByText(t.empty)).toBeInTheDocument();
  });

  it('leaves to the layout the words of a disabled association', async () => {
    refusal = { status: 403, code: 'identity.association_disabled' };
    open();
    await vi.waitFor(() => expect(fetch).toHaveBeenCalled());
    await vi.waitFor(() => expect(screen.queryByRole('heading')).toBeNull());
    expect(screen.queryByRole('alert')).toBeNull();
  });
});
