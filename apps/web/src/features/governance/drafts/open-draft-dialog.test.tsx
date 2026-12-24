import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRootRoute, createRoute, createRouter, RouterProvider } from '@tanstack/react-router';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { uk } from '@/i18n/uk';

import { OpenDraftDialog } from './open-draft-dialog';

// The open-draft dialog (T37a B3, B4, B5) over a fake API that answers like the server.
const t = uk.openDraft;
const associationId = '00000000-0000-7000-8000-000000000001';
const caseId = '00000000-0000-7000-8000-000000000c01';
const base = `/api/governance/associations/${associationId}`;
const meeting = (id: string, title: string, held: string) => ({ id, title, held_at: held });
const june = meeting('00000000-0000-7000-8000-00000000f001', 'Червневе', '2026-06-10T15:00:00Z');
const may = meeting('00000000-0000-7000-8000-00000000f002', 'Травневе', '2026-05-10T15:00:00Z');
const newId = '00000000-0000-7000-8000-00000000f009';
const chairId = '00000000-0000-7000-8000-00000000b001';
const protocolId = '00000000-0000-7000-8000-00000000a001';

const json = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': status >= 400 ? 'application/problem+json' : 'application/json' } });
const problem = (status: number, code?: string, pointers: string[] = []) =>
  json(status, { type: 'about:blank', title: 'СЕРВЕРНИЙ TITLE', status, code, detail: 'СЕРВЕРНИЙ DETAIL', errors: pointers.map((pointer) => ({ pointer, detail: 'СЕРВЕРНИЙ FIELD' })) });

type Call = { method: string; path: string; search: string; body: Record<string, unknown> | null };
let calls: Call[];
let meetings: ReturnType<typeof meeting>[];
let answers: { list?: () => Response; board?: () => Response; create?: () => Response; add: Array<() => Response> };
const onOpened = vi.fn();

function fakeApi(input: RequestInfo | URL, init?: RequestInit) {
  const url = new URL(String(input), 'http://localhost');
  const path = url.pathname;
  const method = init?.method ?? 'GET';
  calls.push({ method, path, search: url.search, body: init?.body ? (JSON.parse(String(init.body)) as Record<string, unknown>) : null });
  if (path === `${base}/meetings` && method === 'GET') return Promise.resolve(answers.list?.() ?? json(200, { items: meetings, next_cursor: null }));
  if (path === `${base}/board-members`) {
    return Promise.resolve(answers.board?.() ?? json(200, { items: [{ id: chairId, full_name: 'Тестовий Голова' }], next_cursor: null }));
  }
  if (path === `${base}/meetings` && method === 'POST') {
    if (answers.create) return Promise.resolve(answers.create());
    const created = meeting(newId, 'Нові збори', '2026-07-01T07:00:00Z');
    meetings = [created, ...meetings];
    return Promise.resolve(json(201, created));
  }
  if (path.endsWith('/agenda-items')) return Promise.resolve(answers.add.shift()?.() ?? json(201, { id: protocolId }));
  return Promise.resolve(json(404, {}));
}

function open() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  const root = createRootRoute();
  const page = (path: string, component: () => React.ReactNode) => createRoute({ getParentRoute: () => root, path, component });
  const routeTree = root.addChildren([
    page('/', () => <OpenDraftDialog associationId={associationId} caseId={caseId} onOpened={onOpened} onClose={vi.fn()} />),
    page('/sign-in', () => <p>sign-in page</p>),
    page('/no-access', () => <p>no-access page</p>),
    page('/o/$associationId/settings', () => <p>settings page</p>),
  ]);
  const router = createRouter({ routeTree, history: createMemoryHistory({ initialEntries: ['/'] }) });
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router as never} />
    </QueryClientProvider>,
  );
  return { router, queryClient };
}

// A re-read takes real time, as over a network.
async function reread(queryClient: QueryClient) {
  const answer = json(200, { items: meetings, next_cursor: null });
  answers.list = () => answer;
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    await new Promise((resolve) => setTimeout(resolve, 50));
    return fakeApi(input, init);
  }));
  await queryClient.refetchQueries();
}

const submit = () => fireEvent.click(screen.getByRole('button', { name: t.submit }));
const select = () => screen.getByLabelText<HTMLSelectElement>(t.meeting);
const loaded = async () => {
  await screen.findByRole('option', { name: /Червневе/ });
};
const chooseNew = async (title = 'Нові збори', at = '2026-07-01T10:00') => {
  await loaded();
  fireEvent.change(select(), { target: { value: 'new' } });
  fireEvent.change(screen.getByLabelText(t.meetingTitle), { target: { value: title } });
  fireEvent.change(screen.getByLabelText(t.heldAt), { target: { value: at } });
};
const posts = (end: string) => calls.filter((c) => c.method === 'POST' && c.path.endsWith(end));
const expectAlert = async (text: string) => {
  await waitFor(() => expect(screen.getAllByRole('alert').map((a) => a.textContent).join('|')).toContain(text));
  expect(document.body.textContent).not.toContain('СЕРВЕРНИЙ');
};

beforeEach(() => {
  calls = [];
  meetings = [june, may];
  answers = { add: [] };
  onOpened.mockReset();
  vi.stubGlobal('fetch', vi.fn(fakeApi));
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  vi.unstubAllEnvs();
});

describe('choosing the meeting (B3)', () => {
  it('offers the meetings of the first page as they come, newest first, or a new one', async () => {
    open();
    await loaded();
    const options = within(select()).getAllByRole('option').map((o) => o.textContent);
    expect(options).toEqual([t.meetingOption('Червневе', '10.06.2026'), t.meetingOption('Травневе', '10.05.2026'), t.newMeeting]);
    expect(select().value).toBe(june.id);
    expect(screen.queryByLabelText(t.meetingTitle)).toBeNull();
  });

  it('opens the draft of an existing meeting without creating one', async () => {
    open();
    await loaded();
    fireEvent.change(select(), { target: { value: may.id } });
    submit();
    await waitFor(() => expect(onOpened).toHaveBeenCalledWith(protocolId));
    expect(posts('/agenda-items')).toEqual([expect.objectContaining({ path: `${base}/meetings/${may.id}/agenda-items`, body: { case_id: caseId } })]);
    expect(posts('/meetings')).toEqual([]);
  });

  it('creates a meeting with a chair from the board in force on that date, then opens its draft', async () => {
    open();
    await chooseNew();
    await screen.findByRole('option', { name: 'Тестовий Голова' });
    expect(calls.some((c) => c.path.endsWith('/board-members') && c.search.includes('on=2026-07-01'))).toBe(true);
    fireEvent.change(screen.getByLabelText(t.chair), { target: { value: chairId } });
    submit();
    await waitFor(() => expect(onOpened).toHaveBeenCalledWith(protocolId));
    expect(posts('/meetings')[0]?.body).toEqual({ title: 'Нові збори', held_at: '2026-07-01T07:00:00.000Z', chair_board_member_id: chairId });
    expect(posts('/agenda-items')[0]?.path).toBe(`${base}/meetings/${newId}/agenda-items`);
  });

  it('starts on a new meeting when there are none, and sends no chair when none is chosen', async () => {
    meetings = [];
    open();
    fireEvent.change(await screen.findByLabelText(t.meetingTitle), { target: { value: 'Перші' } });
    fireEvent.change(screen.getByLabelText(t.heldAt), { target: { value: '2026-07-01T10:00' } });
    submit();
    await waitFor(() => expect(onOpened).toHaveBeenCalled());
    expect(posts('/meetings')[0]?.body).toEqual({ title: 'Перші', held_at: '2026-07-01T07:00:00.000Z', chair_board_member_id: null });
  });

  it.each([
    ['America/New_York', '2026-07-15T18:30', '2026-07-15T15:30:00.000Z'],
    ['America/New_York', '2026-01-15T18:30', '2026-01-15T16:30:00.000Z'],
    ['Asia/Tokyo', '2026-07-15T00:30', '2026-07-14T21:30:00.000Z'],
    ['Asia/Tokyo', '2026-01-15T00:30', '2026-01-14T22:30:00.000Z'],
    ['UTC', '2026-10-25T12:00', '2026-10-25T10:00:00.000Z'],
    ['UTC', '2026-03-29T02:30', '2026-03-29T00:30:00.000Z'],
  ])('reads the typed time as Kyiv time in a %s browser: %s', async (zone, typed, sent) => {
    vi.stubEnv('TZ', zone);
    open();
    await chooseNew('Збори', typed);
    submit();
    await waitFor(() => expect(onOpened).toHaveBeenCalled());
    expect(posts('/meetings')[0]?.body?.held_at).toBe(sent);
  });

  it('asks for the date and time before anything is sent', async () => {
    open();
    await chooseNew('Збори', '');
    submit();
    expect(await screen.findByText(t.fieldErrors.held_at!)).toBeInTheDocument();
    expect(posts('/meetings')).toEqual([]);
  });
});

describe('no double meeting (B4)', () => {
  it('reuses the created meeting on a retry after the draft was refused', async () => {
    answers.add = [() => problem(409, 'governance.draft_revision_conflict')];
    open();
    await chooseNew();
    submit();
    await expectAlert(t.refusal['governance.draft_revision_conflict']!);
    expect(screen.getByText(t.meetingCreated)).toBeInTheDocument();
    expect(select().value).toBe(newId);
    submit();
    await waitFor(() => expect(onOpened).toHaveBeenCalledWith(protocolId));
    expect(posts('/meetings')).toHaveLength(1);
    expect(posts('/agenda-items').map((c) => c.path)).toEqual(Array(2).fill(`${base}/meetings/${newId}/agenda-items`));
  });
});

describe('the retry note and the chosen chair', () => {
  it('drops the retry note when the next submit would not reuse the created meeting', async () => {
    answers.add = [() => problem(409, 'governance.draft_revision_conflict'), () => problem(409, 'governance.protocol_locked')];
    open();
    await chooseNew();
    submit();
    await screen.findByText(t.meetingCreated);
    fireEvent.change(select(), { target: { value: june.id } });
    submit();
    await expectAlert(t.refusal['governance.protocol_locked']!);
    expect(screen.queryByText(t.meetingCreated)).toBeNull();
    answers.create = () => problem(500);
    fireEvent.change(select(), { target: { value: 'new' } });
    submit();
    await expectAlert(t.meetingFailed);
    expect(screen.queryByText(t.meetingCreated)).toBeNull();
  });

  it('keeps the chosen chair when only the time changes, and asks again for another date', async () => {
    open();
    await chooseNew();
    await screen.findByRole('option', { name: 'Тестовий Голова' });
    const chair = () => screen.getByLabelText<HTMLSelectElement>(t.chair);
    fireEvent.change(chair(), { target: { value: chairId } });
    fireEvent.change(screen.getByLabelText(t.heldAt), { target: { value: '2026-07-01T18:00' } });
    expect(chair().value).toBe(chairId);
    fireEvent.change(screen.getByLabelText(t.heldAt), { target: { value: '2026-07-02T18:00' } });
    expect(chair().value).toBe('');
  });
});

describe('refusals (B5)', () => {
  it('names every missing setting and links to the settings', async () => {
    answers.add = [() => problem(409, 'governance.settings_missing', ['/meeting_form', '/signers', '/register_start_number'])];
    const { router } = open();
    await loaded();
    submit();
    const names = ['meeting_form', 'signers', 'register_start_number'].map((n) => t.settingNames[n]).join(', ');
    await expectAlert(t.settingsMissing(names));
    const link = screen.getByRole('link', { name: t.settingsLink });
    expect(link.getAttribute('href')).toBe(`/o/${associationId}/settings`);
    fireEvent.click(link);
    await waitFor(() => expect(router.state.location.pathname).toBe(`/o/${associationId}/settings`));
  });

  it.each(['governance.protocol_locked', 'governance.transition_not_allowed', 'governance.draft_revision_conflict'])('says its own sentence for %s', async (code) => {
    answers.add = [() => problem(409, code)];
    open();
    await loaded();
    submit();
    await expectAlert(t.refusal[code]!);
    expect(onOpened).not.toHaveBeenCalled();
  });

  it('shows the reason of a вимкнене ОСББ', async () => {
    answers.add = [() => problem(403, 'identity.association_disabled')];
    open();
    await loaded();
    submit();
    await waitFor(() => expect(screen.getByRole('alert')).toHaveTextContent(uk.association.disabled('СЕРВЕРНИЙ DETAIL')));
  });

  const targets = {
    'meetings read': (r: () => Response) => (answers.list = r),
    'board read': (r: () => Response) => (answers.board = r),
    'meeting write': (r: () => Response) => (answers.create = r),
    'draft write': (r: () => Response) => (answers.add = [r]),
  };
  const reach = async (target: keyof typeof targets) => {
    if (target === 'meetings read') return;
    if (target === 'draft write') await loaded();
    else await chooseNew();
    if (target !== 'board read') submit();
  };

  describe.each(Object.keys(targets) as (keyof typeof targets)[])('%s', (target) => {
    it.each([
      [401, 'identity.session_required', '/sign-in'],
      [403, 'identity.not_current_member', '/no-access'],
    ])('leads %i %s to %s', async (status, code, to) => {
      targets[target](() => problem(status, code));
      const { router } = open();
      await reach(target);
      await waitFor(() => expect(router.state.location.pathname).toBe(to));
    });

    it('has its own text for 404', async () => {
      targets[target](() => problem(404));
      open();
      await reach(target);
      await expectAlert(t.notFound);
    });
  });

  it.each([
    ['meetings read', t.meetingsFailed],
    ['board read', t.boardFailed],
    ['meeting write', t.meetingFailed],
    ['draft write', t.failed],
  ] as const)('says that the %s failed', async (target, text) => {
    targets[target](() => problem(500));
    open();
    await reach(target);
    await expectAlert(text);
  });

  it('names the fields of a 422 without a code next to their inputs', async () => {
    answers.create = () => problem(422, undefined, ['/title', '/held_at', '/chair_board_member_id']);
    open();
    await chooseNew();
    submit();
    expect(await screen.findByText(t.fieldErrors.title!)).toBeInTheDocument();
    expect(screen.getByText(t.fieldErrors.held_at!)).toBeInTheDocument();
    expect(screen.getByText(t.fieldErrors.chair_board_member_id!)).toBeInTheDocument();
    expect(screen.getByLabelText(t.meetingTitle)).toHaveAttribute('aria-invalid', 'true');
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it('shows at the top a field that is not on screen', async () => {
    answers.add = [() => problem(422, undefined, ['/case_id'])];
    open();
    await loaded();
    submit();
    await expectAlert(t.refusedFields(t.fieldNames.case_id!));
  });
});

describe('a re-read of the meetings (review T37a)', () => {
  const newer = meeting('00000000-0000-7000-8000-00000000f003', 'Позачергове', '2026-08-10T15:00:00Z');

  it('keeps the meeting offered at the first load', async () => {
    const { queryClient } = open();
    await loaded();
    meetings = [newer, ...meetings];
    await reread(queryClient);
    await screen.findByRole('option', { name: /Позачергове/ });
    expect(select().value).toBe(june.id);
  });

  it('keeps the new meeting chosen and what was typed into it', async () => {
    meetings = [];
    const { queryClient } = open();
    fireEvent.change(await screen.findByLabelText(t.meetingTitle), { target: { value: 'Мої збори' } });
    meetings = [newer];
    await reread(queryClient);
    await screen.findByRole('option', { name: /Позачергове/ });
    expect(select().value).toBe('new');
    expect(screen.getByLabelText(t.meetingTitle)).toHaveValue('Мої збори');
  });
});
