import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRootRoute, createRouter, RouterProvider } from '@tanstack/react-router';
import { act, fireEvent, render, screen, within } from '@testing-library/react';
import type { ReactNode } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { getListChangeHistoryQueryKey } from '@/api/gen/endpoints/governance/governance';
import type { StorageConnection } from '@/api/gen/model';
import { DocumentUpload } from '@/features/governance/documents/document-upload';
import { uk } from '@/i18n/uk';
import { membershipsOf } from '@/test/memberships';

import { StorageLine } from './storage-line';
import { StorageMoveBanner } from './storage-move';
import { connectionOf, moveOf, newAccount, oldAccount, unreadable } from './storage-move.fixtures';

const t = uk.storage.move;
const associationId = '00000000-0000-7000-8000-000000000002';

const json = (status: number, body: unknown) => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': status < 400 ? 'application/json' : 'application/problem+json' } });
const problem = (status: number, code: string) => json(status, { type: 'about:blank', title: 'x', status, code, detail: 'server text' });

type Write = (method: string, url: string, body: unknown) => Response;

// `current` is what the next read answers; a test changes it between reads.
function stubApi(current: () => StorageConnection | Response, { write, position = 'head' }: { write?: Write; position?: 'head' | 'auditor' } = {}) {
  const writes: [string, string, unknown][] = [];
  const reads = { storage: 0 };
  vi.stubGlobal(
    'fetch',
    vi.fn(async (url: string, init?: RequestInit) => {
      if (url.endsWith('/identity/session')) return json(200, { account_id: 'a1', email: 'user-1@example.test', is_operator: false, hosted: false });
      if (url.includes('/identity/memberships')) return json(200, membershipsOf(associationId, position));
      if (init?.method && init.method !== 'GET') {
        const body: unknown = init.body ? JSON.parse(init.body as string) : undefined;
        writes.push([init.method, url.split('/storage-connection')[1]!, body]);
        return write!(init.method, url, body);
      }
      reads.storage += 1;
      const answer = current();
      return answer instanceof Response ? answer : json(200, answer);
    }),
  );
  return { writes, reads };
}

function show(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  const router = createRouter({
    routeTree: createRootRoute({ component: () => <QueryClientProvider client={client}>{ui}</QueryClientProvider> }),
    history: createMemoryHistory({ initialEntries: ['/'] }),
  });
  render(<RouterProvider router={router} />);
  return client;
}
const tab = () => show(<StorageLine associationId={associationId} fromSettings />);
const button = (name: string) => screen.queryByRole('button', { name });
const press = async (name: string) => fireEvent.click(await screen.findByRole('button', { name }));
const confirm = async (name: string) => fireEvent.click(within(await screen.findByRole('dialog')).getByRole('button', { name }));

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
  sessionStorage.clear();
});

describe('a proposed move (AC-60, AC-61)', () => {
  const proposed = connectionOf({ move: moveOf({ state: 'proposed', files_total: 21, bytes_total: 5 * 1024 * 1024 }) });

  it('shows both addresses, the number and size of files, starts with the shown address and offers another account', async () => {
    const running = connectionOf({ move: moveOf() });
    const { writes } = stubApi(() => proposed, { write: () => json(200, running) });
    tab();
    expect(await screen.findByRole('heading', { name: t.proposedTitle })).toBeInTheDocument();
    expect(screen.getByText(oldAccount)).toBeInTheDocument();
    expect(screen.getByText(newAccount)).toBeInTheDocument();
    expect(screen.getByText('21 файл, 5 МБ')).toBeInTheDocument();
    expect(screen.getByText(t.plan(oldAccount))).toBeInTheDocument();
    expect(await screen.findByRole('link', { name: t.otherAccount })).toHaveAttribute('href', `/api/identity/associations/${associationId}/storage-connection/authorization`);
    expect(screen.queryByRole('link', { name: uk.storage.reconnectOrChange })).toBeNull();
    await press(t.start);
    expect(await screen.findByRole('heading', { name: t.runningTitle })).toBeInTheDocument();
    expect(writes).toEqual([['POST', '/move', { google_account_email: newAccount }]]);
  });

  it('is cancelled by one press (AC-67)', async () => {
    const { writes } = stubApi(() => proposed, { write: () => json(200, connectionOf()) });
    tab();
    await press(uk.confirmDelete.cancel);
    expect(await screen.findByRole('link', { name: uk.storage.reconnectOrChange })).toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: t.proposedTitle })).toBeNull();
    expect(writes).toEqual([['DELETE', '/move', undefined]]);
  });

  it.each([
    ['identity.storage_move_changed', 409],
    ['identity.storage_move_not_found', 404],
  ])('reads again and says the state changed on %s (AC-61, AC-69)', async (code, status) => {
    let now = proposed;
    stubApi(() => now, {
      write: () => {
        now = connectionOf({ move: moveOf({ state: 'proposed', google_account_email: 'third@example.test' }) });
        return problem(status, code);
      },
    });
    tab();
    await press(t.start);
    expect(await screen.findByRole('alert')).toHaveTextContent(t.changed);
    expect(await screen.findByText('third@example.test')).toBeInTheDocument();
  });

  it('says a proposed account is by now a member\'s own (AC-61)', async () => {
    stubApi(() => proposed, { write: () => problem(409, 'identity.storage_account_personal') });
    tab();
    await press(t.start);
    expect(await screen.findByRole('alert')).toHaveTextContent(uk.storage.personalAccount);
  });

  it.each([
    [1, 'файл'],
    [2, 'файли'],
    [5, 'файлів'],
    [11, 'файлів'],
    [12, 'файлів'],
    [22, 'файли'],
  ])('counts %i %s', (files, word) => {
    expect(t.sizeOf(files, '1 МБ')).toBe(`${files} ${word}, 1 МБ`);
  });

  it('words a refusal of a ревізор-to-be and a failure', async () => {
    stubApi(() => proposed, { write: () => problem(403, 'identity.board_only') });
    tab();
    await press(t.start);
    expect(await screen.findByRole('alert')).toHaveTextContent(uk.association.boardOnly);
  });

  it('is only a link on the card of one association', async () => {
    stubApi(() => proposed);
    show(<StorageLine associationId={associationId} />);
    expect(await screen.findByRole('link', { name: t.proposedLink(newAccount) })).toHaveAttribute('href', `/o/${associationId}/settings?tab=storage`);
    expect(screen.queryByRole('heading', { name: t.proposedTitle })).toBeNull();
  });
});

describe('a running move (AC-63, AC-64, AC-68)', () => {
  it('shows the progress on an accessible progressbar, says the page may be closed and offers no other consent', async () => {
    stubApi(() => connectionOf({ move: moveOf({ files_total: 10, files_copied: 3, bytes_total: 4 * 1024 * 1024, bytes_copied: 1024 * 1024 }) }));
    tab();
    expect(await screen.findByText('3 з 10 файлів, 1 МБ з 4 МБ')).toBeInTheDocument();
    const bar = screen.getByRole('progressbar', { name: t.progressLabel });
    expect(bar).toHaveAttribute('value', String(1024 * 1024));
    expect(bar).toHaveAttribute('max', String(4 * 1024 * 1024));
    expect(screen.getByText(t.canClose)).toBeInTheDocument();
    expect(screen.queryByRole('link')).toBeNull();
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it.each([
    ['source_access_lost', t.problem.source_access_lost(oldAccount), t.reconnect(oldAccount)],
    ['target_access_lost', t.problem.target_access_lost(oldAccount, newAccount), t.reconnect(newAccount)],
    ['target_full', t.problem.target_full(oldAccount, newAccount), null],
    ['storage_unavailable', t.problem.storage_unavailable(), null],
  ] as const)('tells %s with the way on', async (code, text, link) => {
    stubApi(() => connectionOf({ move: moveOf({ problem: code }) }));
    tab();
    expect(await screen.findByRole('alert')).toHaveTextContent(text);
    if (link) expect(await screen.findByRole('link', { name: link })).toHaveAttribute('href', `/api/identity/associations/${associationId}/storage-connection/authorization`);
    else expect(screen.queryByRole('link')).toBeNull();
  });

  it('is cancelled only after a confirmation that names what stays (AC-67)', async () => {
    const { writes } = stubApi(() => connectionOf({ move: moveOf() }), { write: () => json(200, connectionOf()) });
    tab();
    await press(t.cancel);
    expect(await screen.findByText(t.cancelText(oldAccount, newAccount))).toBeInTheDocument();
    expect(writes).toEqual([]);
    await confirm(t.cancel);
    expect(await screen.findByRole('link', { name: uk.storage.reconnectOrChange })).toBeInTheDocument();
    expect(writes).toEqual([['DELETE', '/move', undefined]]);
  });

  it('shows a ревізор everything and no action (AC-69)', async () => {
    stubApi(() => connectionOf({ move: moveOf({ problem: 'source_access_lost' }) }), { position: 'auditor' });
    tab();
    expect(await screen.findByRole('alert')).toBeInTheDocument();
    expect(screen.getByRole('progressbar')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: t.cancel })).toBeNull();
    expect(screen.queryByRole('link')).toBeNull();
  });
});

describe('a move that waits for a decision (AC-66)', () => {
  const attention = connectionOf({ move: moveOf({ state: 'attention', unreadable_files: unreadable }) });
  const ids = unreadable.map((f) => f.file_id);

  it('lists the files with the reason and a link to the document', async () => {
    stubApi(() => attention);
    tab();
    const list = await screen.findByRole('list', { name: t.unreadableLabel });
    expect(within(list).getAllByRole('listitem').map((li) => li.textContent)).toEqual([
      `Кошторис.pdfнемає в старому акаунті${t.openDocument}`,
      'Протокол № 3.pdfзмінено',
    ]);
    expect(within(list).getByRole('link', { name: t.openDocumentLabel('Кошторис.pdf') })).toHaveAttribute('href', `/o/${associationId}/documents/${unreadable[0]!.document_id}`);
  });

  it('checks again', async () => {
    const { writes } = stubApi(() => attention, { write: () => json(200, connectionOf({ move: moveOf() })) });
    tab();
    await press(t.recheck);
    expect(await screen.findByRole('heading', { name: t.runningTitle })).toBeInTheDocument();
    expect(writes).toEqual([['POST', '/move', { google_account_email: newAccount }]]);
  });

  // With the banner, which is the one that polls, as on the settings page.
  it('finishes without exactly the shown files, after a confirmation, and follows the move to the switch', async () => {
    let now = attention;
    const { writes } = stubApi(() => now, { write: () => json(200, (now = connectionOf({ move: moveOf() }))) });
    show(
      <>
        <StorageMoveBanner associationId={associationId} />
        <StorageLine associationId={associationId} fromSettings />
      </>,
    );
    await press(t.finish);
    expect(writes).toEqual([]);
    vi.useFakeTimers({ shouldAdvanceTime: true });
    await confirm(t.finish);
    expect(await screen.findByRole('heading', { name: t.runningTitle })).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).toBeNull();
    expect(writes).toEqual([['POST', '/move/completion', { google_account_email: newAccount, file_ids: ids }]]);
    now = connectionOf({ google_account_email: newAccount, moved_from_account_email: oldAccount });
    await act(() => vi.advanceTimersByTimeAsync(3000));
    expect(await screen.findByText(t.moved(oldAccount))).toBeInTheDocument();
  });

  it('closes the finish window when the move is by now to another account', async () => {
    let now = attention;
    stubApi(() => now);
    const client = tab();
    await press(t.finish);
    expect(screen.getByRole('dialog')).toBeInTheDocument();
    now = connectionOf({ move: moveOf({ state: 'attention', unreadable_files: unreadable, google_account_email: 'third@example.test' }) });
    await act(() => client.invalidateQueries());
    await vi.waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(screen.getByText('third@example.test')).toBeInTheDocument();
  });

  it('names a file Google does not let download', async () => {
    stubApi(() => connectionOf({ move: moveOf({ state: 'attention', unreadable_files: [{ ...unreadable[1]!, reason: 'refused' }] }) }));
    tab();
    expect(await screen.findByRole('list', { name: t.unreadableLabel })).toHaveTextContent('Google не віддає файл');
  });

  it('says the state changed and reads again when the list is no longer that one', async () => {
    let now = attention;
    stubApi(() => now, {
      write: () => {
        now = connectionOf({ move: moveOf({ state: 'attention', unreadable_files: unreadable.slice(1) }) });
        return problem(409, 'identity.storage_move_changed');
      },
    });
    tab();
    await press(t.finish);
    await confirm(t.finish);
    expect(await screen.findByText(t.changed)).toBeInTheDocument();
    expect(await screen.findByRole('list', { name: t.unreadableLabel })).not.toHaveTextContent('Кошторис');
    expect(screen.queryByRole('dialog')).toBeNull();
  });

  it('shows a ревізор the list and no action', async () => {
    stubApi(() => attention, { position: 'auditor' });
    tab();
    expect(await screen.findByRole('list', { name: t.unreadableLabel })).toBeInTheDocument();
    for (const name of [t.recheck, t.finish, t.cancel]) expect(button(name)).toBeNull();
  });
});

describe('after a move (AC-65, AC-66)', () => {
  it('says the old folder may be deleted by hand', async () => {
    stubApi(() => connectionOf({ moved_from_account_email: oldAccount }));
    tab();
    expect(await screen.findByText(t.moved(oldAccount))).toBeInTheDocument();
    expect(screen.queryByRole('list')).toBeNull();
  });

  it('warns not to delete the folder of an account that keeps a left file, letter case ignored', async () => {
    stubApi(() => connectionOf({ moved_from_account_email: oldAccount.toUpperCase(), left_files: [{ ...unreadable[0]!, google_account_email: oldAccount }] }));
    tab();
    expect(await screen.findByText(t.movedKeep(oldAccount.toUpperCase()))).toBeInTheDocument();
    expect(screen.queryByText(t.moved(oldAccount.toUpperCase()))).toBeNull();
    expect(screen.getByRole('list', { name: t.leftTitle })).toHaveTextContent(`Кошторис.pdfнемає в старому акаунті · ${oldAccount}`);
  });

  it.each(['proposed', 'running', 'attention'] as const)('does not say the old folder may be deleted while a move back to it is %s', async (state) => {
    stubApi(() =>
      connectionOf({
        google_account_email: newAccount,
        moved_from_account_email: oldAccount,
        move: moveOf({ state, google_account_email: oldAccount }),
        left_files: [{ ...unreadable[1]!, google_account_email: 'first@example.test' }],
      }),
    );
    tab();
    expect(await screen.findByRole('list', { name: t.leftTitle })).toHaveTextContent('first@example.test');
    expect(screen.queryByText(t.moved(oldAccount))).toBeNull();
  });

  it('keeps naming files left in an earlier account', async () => {
    stubApi(() => connectionOf({ left_files: [{ ...unreadable[1]!, google_account_email: 'first@example.test' }] }));
    tab();
    expect(await screen.findByRole('list', { name: t.leftTitle })).toHaveTextContent('first@example.test');
    expect(screen.getByText(t.leftText)).toBeInTheDocument();
  });
});

describe('the banner (AC-62, AC-63)', () => {
  const banner = () => show(<StorageMoveBanner associationId={associationId} />);
  const flush = () => act(() => vi.advanceTimersByTimeAsync(100));
  const later = () => act(() => vi.advanceTimersByTimeAsync(3000));

  it('reads again every 3 s while running and stops when the move is over', async () => {
    vi.useFakeTimers();
    let now = connectionOf({ move: moveOf({ files_total: 5, files_copied: 1 }) });
    const { reads } = stubApi(() => now);
    const client = banner();
    const invalidated = vi.spyOn(client, 'invalidateQueries');
    await flush();
    expect(screen.getByRole('status')).toHaveTextContent(t.bannerRunning(1, 5));
    expect(screen.getByRole('status')).toHaveTextContent(t.viewOnly);
    expect(screen.getByRole('link', { name: t.details })).toHaveAttribute('href', `/o/${associationId}/settings?tab=storage`);
    now = connectionOf({ move: moveOf({ files_total: 5, files_copied: 2 }) });
    await later();
    expect(screen.getByRole('status')).toHaveTextContent(t.bannerRunning(2, 5));
    expect(invalidated).not.toHaveBeenCalled();
    now = connectionOf();
    await later();
    expect(screen.queryByRole('status')).toBeNull();
    expect(invalidated).toHaveBeenCalledWith({ queryKey: getListChangeHistoryQueryKey(associationId) });
    const before = reads.storage;
    await later();
    expect(reads.storage).toBe(before);
  });

  it('tells a move that waits, without polling', async () => {
    vi.useFakeTimers();
    const { reads } = stubApi(() => connectionOf({ move: moveOf({ state: 'attention', files_total: 5, files_copied: 3 }) }));
    banner();
    await flush();
    expect(screen.getByRole('status')).toHaveTextContent(t.bannerAttention(3, 5));
    await later();
    expect(reads.storage).toBe(1);
  });

  it.each([
    ['a proposal', () => connectionOf({ move: moveOf({ state: 'proposed' }) })],
    ['no move', () => connectionOf()],
    ['a вимкнене ОСББ', () => problem(403, 'identity.association_disabled')],
    ['a server without Google', () => problem(501, 'x')],
  ])('is silent about %s', async (_, answer) => {
    vi.useFakeTimers();
    const { reads } = stubApi(answer);
    banner();
    await flush();
    await later();
    expect(reads.storage).toBe(1);
    expect(screen.queryByRole('status')).toBeNull();
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it('keeps the last answer through a passing failure and drops it on a refusal', async () => {
    vi.useFakeTimers();
    let now: StorageConnection | Response = connectionOf({ move: moveOf() });
    stubApi(() => (now instanceof Response ? now.clone() : now));
    banner();
    await flush();
    now = problem(500, 'x');
    await later();
    expect(screen.getByRole('status')).toBeInTheDocument();
    now = problem(403, 'identity.association_disabled');
    await later();
    expect(screen.queryByRole('status')).toBeNull();
  });
});

describe('a poll that fails under the storage section (AC-63)', () => {
  it('keeps the section and its open window through a passing failure, not through a refusal', async () => {
    let now: StorageConnection | Response = connectionOf({ move: moveOf() });
    stubApi(() => (now instanceof Response ? now.clone() : now));
    const client = tab();
    await press(t.cancel);
    // The answer reaches the screen a tick after the read is over.
    const readAgain = () =>
      act(async () => {
        await client.invalidateQueries();
        await new Promise((resolve) => setTimeout(resolve, 10));
      });
    now = problem(500, 'x');
    await readAgain();
    expect(screen.getByRole('dialog')).toBeInTheDocument();
    expect(button(uk.association.retry)).toBeNull();
    now = problem(403, 'identity.association_disabled');
    await readAgain();
    await vi.waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
  });
});

describe('the upload form during a move (AC-62)', () => {
  it.each([
    ['running', true],
    ['attention', true],
    ['proposed', false],
  ] as const)('%s: blocked %s', async (state, blocked) => {
    const { reads } = stubApi(() => connectionOf({ move: moveOf({ state }) }));
    show(<DocumentUpload associationId={associationId} onUploaded={() => {}} />);
    const send = await screen.findByRole('button', { name: uk.documents.upload });
    await vi.waitFor(() => expect(reads.storage).toBe(1));
    if (blocked) await vi.waitFor(() => expect(send).toBeDisabled());
    else expect(send).toBeEnabled();
    if (blocked) expect(screen.getByText(uk.storage.moving)).toBeInTheDocument();
  });
});
