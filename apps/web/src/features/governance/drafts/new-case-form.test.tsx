import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRootRoute, createRoute, createRouter, RouterProvider } from '@tanstack/react-router';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { getCreateCaseUrl, getListCasesQueryKey } from '@/api/gen/endpoints/governance/governance';
import { uk } from '@/i18n/uk';

import { NewCaseForm } from './new-case-form';

const id = '00000000-0000-7000-8000-000000000001';
const caseId = '00000000-0000-7000-8000-000000000c01';
const t = uk.newCase;

const json = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': status >= 400 ? 'application/problem+json' : 'application/json' } });
const problem = (status: number, code?: string, errors?: { pointer: string; detail: string }[], detail = 'server text') =>
  json(status, { type: 'about:blank', title: 'Server title', status, ...(code ? { code } : {}), detail, errors });

let write: () => Response;
let bodies: unknown[];

function open() {
  const onCreated = vi.fn();
  const onClose = vi.fn();
  const queryClient = new QueryClient({ defaultOptions: { mutations: { retry: false } } });
  const root = createRootRoute();
  const page = (path: string, component: () => React.ReactNode) => createRoute({ getParentRoute: () => root, path, component });
  const router = createRouter({
    routeTree: root.addChildren([
      page('/', () => <NewCaseForm associationId={id} onCreated={onCreated} onClose={onClose} />),
      page('/sign-in', () => null),
      page('/no-access', () => null),
    ]),
    history: createMemoryHistory({ initialEntries: ['/'] }),
  });
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
  return { router, onCreated, onClose, queryClient };
}

const submit = async (title = 'Покрівля') => {
  fireEvent.change(await screen.findByLabelText(t.field), { target: { value: title } });
  fireEvent.click(screen.getByRole('button', { name: t.submit }));
};

beforeEach(() => {
  bodies = [];
  write = () => json(201, { id: caseId, title: 'Покрівля', created_by_member_id: id, created_at: '2026-10-20T09:00:00Z' });
  vi.stubGlobal(
    'fetch',
    vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
      if (String(input) !== getCreateCaseUrl(id)) return Promise.resolve(json(404, {}));
      bodies.push(JSON.parse(String(init?.body)));
      return Promise.resolve(write());
    }),
  );
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe('NewCaseForm (T37a B2)', () => {
  it('creates the справа, drops the cached list and hands its id over', async () => {
    const { onCreated, queryClient } = open();
    const listKey = [...getListCasesQueryKey(id), 'pages'];
    queryClient.setQueryData(listKey, {});
    await submit();
    await waitFor(() => expect(onCreated).toHaveBeenCalledWith(caseId));
    expect(bodies).toEqual([{ title: 'Покрівля' }]);
    expect(queryClient.getQueryState(listKey)?.isInvalidated).toBe(true);
  });

  it('drops the cached list when the dialog was closed before the answer, and opens nothing (review T37a)', async () => {
    let answer: (response: Response) => void = () => {};
    vi.stubGlobal('fetch', vi.fn(() => new Promise<Response>((resolve) => (answer = resolve))));
    const { onCreated, queryClient } = open();
    const listKey = [...getListCasesQueryKey(id), 'pages'];
    queryClient.setQueryData(listKey, {});
    await submit();
    await waitFor(() => expect(fetch).toHaveBeenCalled());
    cleanup();
    answer(write());
    await waitFor(() => expect(queryClient.getQueryState(listKey)?.isInvalidated).toBe(true));
    expect(onCreated).not.toHaveBeenCalled();
  });

  it('closes on Escape', async () => {
    const { onClose } = open();
    fireEvent.keyDown(await screen.findByRole('dialog'), { key: 'Escape' });
    expect(onClose).toHaveBeenCalled();
  });

  it('names a 422 title next to the input', async () => {
    write = () => problem(422, undefined, [{ pointer: '/title', detail: 'minimum string length is 1' }]);
    const { onCreated } = open();
    await submit('');
    expect(await screen.findByText(t.fieldErrors.title!)).toBeInTheDocument();
    expect(screen.getByLabelText(t.field)).toHaveAttribute('aria-invalid', 'true');
    expect(screen.queryByText(/minimum string/)).toBeNull();
    expect(onCreated).not.toHaveBeenCalled();
  });

  it('shows a pointer of no field at the top', async () => {
    write = () => problem(422, undefined, [{ pointer: '/other', detail: 'unexpected' }]);
    open();
    await submit();
    expect(await screen.findByRole('alert')).toHaveTextContent(t.refusedFields('other'));
  });

  for (const [name, response, text] of [
    ['a вимкнене ОСББ', () => problem(403, 'identity.association_disabled', undefined, 'борг'), uk.association.disabled('борг')],
    ['a 404', () => problem(404, 'governance.not_found'), t.notFound],
    ['a 500', () => problem(500), t.failed],
  ] as const) {
    it(`says its own text for ${name}`, async () => {
      write = response;
      open();
      await submit();
      expect(await screen.findByRole('alert')).toHaveTextContent(text);
      expect(screen.queryByText(/server text/)).toBeNull();
    });
  }

  for (const [status, code, path] of [
    [401, 'identity.session_required', '/sign-in'],
    [403, 'identity.not_current_member', '/no-access'],
  ] as const) {
    it(`leads ${status} to ${path}`, async () => {
      write = () => problem(status, code);
      const { router } = open();
      await submit();
      await waitFor(() => expect(router.state.location.pathname).toBe(path));
    });
  }
});
