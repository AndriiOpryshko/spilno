import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRouter, RouterProvider } from '@tanstack/react-router';
import { act, cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import type { SignedCopyCheck } from '@/api/gen/model';
import { uk } from '@/i18n/uk';
import { routeTree } from '@/routeTree.gen';
import { starsIn } from '@/test/required-marks';

// Signing with the scan, correcting and the history, through the real route tree over a fake API (T29).
const t = uk.signedCopy;

const association = '00000000-0000-7000-8000-000000000001';
const protocolId = '00000000-0000-7000-8000-00000000a001';
const itemId = '00000000-0000-7000-8000-00000000a101';
const oneId = '00000000-0000-7000-8000-00000000b001';
const twoId = '00000000-0000-7000-8000-00000000b002';
const laterId = '00000000-0000-7000-8000-00000000b003';
const base = `/api/governance/associations/${association}`;
const signedPath = `/o/${association}/registry/${protocolId}`;
const protocolPagePath = `/o/${association}/protocols/${protocolId}`;

const board = [
  { id: oneId, full_name: 'Test User One' },
  { id: twoId, full_name: 'Test User Two' },
];
const file = (id: string, original_name: string) => ({ id, original_name, media_type: 'application/pdf', size_bytes: 10, sha256: 'x', uploaded_by_member_id: oneId, created_at: '2027-01-13T10:00:00Z' });
const printCopy = (id: string, voided_at: string | null) => ({ id, protocol_revision: 3, number: 14, file: file(`f-${id}`, 'protocol-14.pdf'), requested_by_member_id: oneId, created_at: '2027-01-10T10:00:00Z', voided_at });

const protocol = (state: string) => ({
  id: protocolId,
  meeting: { id: 'm1', held_at: '2027-01-12T10:00:00Z', meeting_date: '2027-01-12', chair_board_member_id: oneId },
  state,
  proposing_available: false,
  revision: 4,
  number: 14,
  copied_from_protocol_id: null,
  created_by_member_id: oneId,
  created_at: '2027-01-09T10:00:00Z',
  roster_in_force: board,
  agenda_items: [{ id: itemId, position: 1, case_id: null, subject: 'Покрівля', description: null, documents: [], report_fragments: [], motion_fragments: [], proposal: null, outdated_proposal: false, fragments: [], wording_author_member_id: oneId, wording_revised_at: '2027-01-09T10:00:00Z', slots: [] }],
  documents: [],
  before_pdf: [],
  // The poll's tally must never reach the form.
  poll_rounds: [{ id: 'r1', round_number: 1, protocol_revision: 3, label: 'x', opened_by_member_id: oneId, created_at: '2027-01-10T10:00:00Z', closed_at: '2027-01-10T12:00:00Z', closed_by_member_id: oneId, members_not_voted: null, items: [{ agenda_item_id: itemId, tally: { for: 2, against: 0, abstain: 0 }, votes: [] }] }],
  print_copies: [printCopy('old', '2027-01-10T12:00:00Z'), printCopy('current', null)],
  transitions: [],
});

const version = (id: string, reason: string | null, scan: string, over: Record<string, unknown> = {}) => ({
  id,
  reason,
  meeting_facts: {
    signed_scan: file(`scan-${id}`, scan),
    present_member_ids: [oneId],
    item_votes: [{ agenda_item_id: itemId, votes_for: 1, votes_against: 0, votes_abstained: 0 }],
    has_handwritten_corrections: false,
    corrections_note: null,
    entered_by_member_id: oneId,
    entered_at: '2027-01-13T10:00:00Z',
    ...over,
  },
});

const signedProtocol = (versions = [version('v1', null, 'first.pdf')]) => ({
  protocol_id: protocolId,
  number: 14,
  paper_number: 14,
  meeting_date: '2027-01-12',
  association: { name: 'ОСББ «Тестове»', code: '00000000', address: 'вул. Тестова, 1', phone: null, email: null, iban: null, bank: null },
  board,
  chair_member_id: oneId,
  items: [{ id: itemId, position: 1, subject: 'Покрівля', report: '', motion: '', decision: 'Затвердити.' }],
  documents: [],
  print_copy: printCopy('current', null),
  versions,
  poll_history: [],
});

const json = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': status >= 400 ? 'application/problem+json' : 'application/json' } });
const problem = (status: number, code?: string, pointers: string[] = []) =>
  json(status, { type: 'about:blank', title: 'SERVER TITLE', status, code, detail: 'SERVER DETAIL', errors: pointers.map((pointer) => ({ pointer, detail: 'SERVER FIELD' })) });

let state: string;
let signed: ReturnType<typeof signedProtocol>;
let position: string;
let save: () => Response | Promise<Response>;
let check: (signal: AbortSignal) => Response | Promise<Response>;
let sent: FormData[];
let checks: AbortSignal[];

function fakeApi(input: RequestInfo | URL, init?: RequestInit): Promise<Response> {
  const path = new URL(String(input), 'http://localhost').pathname;
  const ok = (body: unknown) => Promise.resolve(json(200, body));
  if (path.endsWith('/identity/session')) return ok({ account_id: oneId, email: 'user-1@example.test', is_operator: false });
  if (path.endsWith('/identity/memberships')) return ok({ items: [{ association_id: association, association_name: 'ОСББ «Тестове»', association_state: 'connected', board_member_id: oneId, position }], next_cursor: null });
  if (path === `${base}/board-members`) return ok({ items: [...board, { id: laterId, full_name: 'Test User Later' }], next_cursor: null });
  if (path.endsWith('/signed-copy/check')) {
    checks.push(init!.signal!);
    return Promise.resolve(check(init!.signal!));
  }
  if (init?.method === 'POST') {
    sent.push(init.body as FormData);
    return Promise.resolve(save());
  }
  if (path === `${base}/protocols/${protocolId}`) return ok(protocol(state));
  if (path === `${base}/registry/protocols/${protocolId}`) return ok(signed);
  return Promise.resolve(json(404, {}));
}

function open(initial: string) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  const router = createRouter({ routeTree, context: { queryClient }, history: createMemoryHistory({ initialEntries: [initial] }) });
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
  return router;
}

beforeEach(() => {
  state = 'ready_for_signing';
  signed = signedProtocol();
  position = 'member';
  sent = [];
  checks = [];
  save = () => {
    state = 'signed';
    return json(201, signed);
  };
  check = () => json(200, { differences: [], unreadable: [] });
  vi.stubGlobal('fetch', vi.fn(fakeApi));
});
afterEach(() => {
  cleanup();
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

const dialog = () => screen.getByRole('dialog', { name: new RegExp(`^(${t.upload}|${t.correct})$`) });
const form = () => within(dialog());
const openSign = async () => {
  const router = open(protocolPagePath);
  fireEvent.click(await screen.findByRole('button', { name: t.upload }));
  return router;
};
const openCorrect = async () => {
  const router = open(signedPath);
  fireEvent.click(await screen.findByRole('button', { name: t.correct }));
  return router;
};
const scan = (name = 'scan.pdf') => new File(['%PDF-1.4'], name, { type: 'application/pdf' });
const fileInput = () => dialog().querySelector<HTMLInputElement>('input[type="file"]')!;
const choose = (f = scan()) => fireEvent.change(fileInput(), { target: { files: [f] } });
const person = (name: string) => form().getByRole('checkbox', { name });
const count = (label: string) => form().getByRole('spinbutton', { name: label });
const fill = (label: string, value: string) => fireEvent.change(count(label), { target: { value } });
const submit = () => form().getByRole('button', { name: new RegExp(`^(${t.submit}|${t.save}|${t.sending})$`) });
const fillAll = async () => {
  choose();
  fireEvent.click(person('Test User One'));
  fill(t.for, '2');
  fill(t.against, '0');
  fill(t.abstain, '0');
  await waitFor(() => expect(submit()).toBeEnabled());
};
// The request validator takes `meeting_facts` only as a JSON part and `scan` as a file.
async function facts(data: FormData) {
  const part = data.get('meeting_facts') as File;
  expect(part.type).toBe('application/json');
  const text = await new Promise<string>((resolve) => {
    const reader = new FileReader();
    reader.onload = () => resolve(reader.result as string);
    reader.readAsText(part);
  });
  return JSON.parse(text) as Record<string, unknown>;
}

describe('«Завантажити підписаний скан» (AC-14, AC-34, AC-15, AC-41)', () => {
  it('starts empty, says Gemini reads the scan, and takes nothing from the poll', async () => {
    await openSign();
    expect(dialog()).toHaveTextContent(t.gemini);
    expect(dialog()).toHaveTextContent(t.fromPaper);
    for (const m of board) expect(person(m.full_name)).not.toBeChecked();
    for (const label of [t.for, t.against, t.abstain]) expect(count(label)).toHaveValue(null);
    expect(person(t.corrected)).not.toBeChecked();
    expect(checks).toHaveLength(0);
    // The required groups carry the mark, outside their names' text.
    for (const legend of dialog().querySelectorAll('legend')) expect(starsIn(legend)).toBe(1);
  });

  it('names every missing fact at once, on its field, and goes to the first', async () => {
    await openSign();
    fireEvent.click(person(t.corrected));
    fireEvent.click(submit());
    for (const text of [t.fileMissing, t.presentMissing, t.votesMissing, t.noteMissing]) expect(form().getByText(text)).toBeInTheDocument();
    expect(fileInput()).toHaveAccessibleDescription(new RegExp(t.fileMissing));
    expect(count(t.for)).toHaveAccessibleDescription(t.votesMissing);
    await waitFor(() => expect(fileInput()).toHaveFocus());
    expect(sent).toHaveLength(0);
  });

  it('sends the facts with 0 as a value, the current print copy, once, then shows the signed page', async () => {
    const router = await openSign();
    await fillAll();
    fireEvent.click(person(t.corrected));
    fireEvent.change(form().getByRole('textbox', { name: t.note }), { target: { value: 'Виправлено суму' } });
    fireEvent.click(submit());
    fireEvent.click(submit());
    await waitFor(() => expect(router.state.location.pathname).toBe(signedPath));
    expect(sent).toHaveLength(1);
    expect(sent[0]!.get('print_copy_id')).toBe('current');
    expect((sent[0]!.get('scan') as File).name).toBe('scan.pdf');
    expect(await facts(sent[0]!)).toEqual({
      present_member_ids: [oneId],
      item_votes: [{ agenda_item_id: itemId, votes_for: 2, votes_against: 0, votes_abstained: 0 }],
      has_handwritten_corrections: true,
      corrections_note: 'Виправлено суму',
    });
    expect(await screen.findByRole('heading', { level: 1, name: 'Протокол № 14' })).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).toBeNull();
  });

  it('refuses a wrong file in the browser and does not check it', async () => {
    await openSign();
    choose(new File(['x'], 'scan.txt', { type: 'text/plain' }));
    expect(form().getByText(uk.documents.fileInvalid)).toBeInTheDocument();
    expect(checks).toHaveLength(0);
  });

  it('puts the pointers of a 422 on the same fields', async () => {
    save = () => problem(422, 'governance.meeting_facts_missing', ['/meeting_facts/present_member_ids', `/meeting_facts/item_votes/${itemId}`]);
    await openSign();
    await fillAll();
    fireEvent.click(submit());
    expect(await form().findByText(t.presentMissing)).toBeInTheDocument();
    expect(count(t.for)).toHaveAccessibleDescription(t.votesMissing);
    await waitFor(() => expect(person('Test User One')).toHaveFocus());
    expect(form().queryByRole('alert')).toBeNull();
    expect(count(t.for)).toHaveValue(2);
  });

  it.each([
    ['a count by its place', ['/meeting_facts/item_votes/0/votes_for'], t.votesMissing],
    ['nothing on a field', ['/meeting_facts'], t.refusal.invalid!],
  ])('words a validator 422 without a code, naming %s, and keeps the values', async (_, pointers, words) => {
    save = () => problem(422, undefined, pointers);
    await openSign();
    await fillAll();
    fireEvent.click(submit());
    expect(await form().findByText(words)).toBeInTheDocument();
    expect(count(t.for)).toHaveValue(2);
  });

  it.each([
    [409, 'governance.not_ready_for_signing'],
    [409, 'governance.draft_revision_conflict'],
    [409, 'governance.transition_not_allowed'],
    [409, 'governance.drive_not_connected'],
    [409, 'governance.storage_moving'],
    [422, 'governance.file_invalid'],
    [503, 'governance.storage_unavailable'],
  ])('words the refusal %i %s and keeps what was typed', async (status, code) => {
    save = () => problem(status, code);
    await openSign();
    await fillAll();
    fireEvent.click(submit());
    const shared: Record<string, string> = { 'governance.drive_not_connected': uk.storage.notConnected, 'governance.storage_moving': uk.storage.moving };
    const words = shared[code] ?? t.refusal[code] ?? uk.protocolPage.refusal[code]!;
    expect(await form().findByText(words)).toBeInTheDocument();
    expect(count(t.for)).toHaveValue(2);
    expect(person('Test User One')).toBeChecked();
    expect(document.body).not.toHaveTextContent('SERVER');
  });

  it('keeps the form of a protocol signed meanwhile and leads to it on request', async () => {
    save = () => {
      state = 'signed';
      return problem(409, 'governance.protocol_locked');
    };
    const router = await openSign();
    await fillAll();
    fireEvent.click(submit());
    fireEvent.click(await form().findByRole('button', { name: t.openSigned }));
    await waitFor(() => expect(router.state.location.pathname).toBe(signedPath));
  });

  it('says honestly that a lost answer is unknown, and does not send by itself', async () => {
    save = () => Promise.reject(new TypeError('Failed to fetch'));
    await openSign();
    await fillAll();
    fireEvent.click(submit());
    expect(await form().findByText(t.cut)).toBeInTheDocument();
    expect(sent).toHaveLength(1);
    expect(count(t.for)).toHaveValue(2);
  });

  it('tells that a lost answer had signed it, and offers no second try', async () => {
    save = () => {
      state = 'signed';
      return Promise.reject(new TypeError('Failed to fetch'));
    };
    await openSign();
    await fillAll();
    fireEvent.click(submit());
    expect(await form().findByText(t.signedAlready)).toBeInTheDocument();
    expect(submit()).toBeDisabled();
  });

  it('asks before closing with typed values, and closes an untouched one at once', async () => {
    await openSign();
    fireEvent.click(form().getByRole('button', { name: uk.protocolPage.cancel }));
    expect(screen.queryByRole('dialog')).toBeNull();
    fireEvent.click(screen.getByRole('button', { name: t.upload }));
    fill(t.for, '1');
    fireEvent.click(form().getByRole('button', { name: uk.protocolPage.cancel }));
    const ask = within(await screen.findByRole('dialog', { name: t.leave.title }));
    fireEvent.click(ask.getByRole('button', { name: uk.protocolPage.leave.stay }));
    expect(count(t.for)).toHaveValue(1);
    fireEvent.click(form().getByRole('button', { name: uk.protocolPage.cancel }));
    fireEvent.click(within(await screen.findByRole('dialog', { name: t.leave.title })).getByRole('button', { name: uk.protocolPage.leave.go }));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
  });

  it('has no button for a ревізор', async () => {
    position = 'auditor';
    open(protocolPagePath);
    await screen.findByRole('heading', { level: 1 });
    await screen.findByRole('list', { name: uk.protocolPage.board });
    expect(screen.queryByRole('button', { name: t.upload })).toBeNull();
  });
});

describe('the check of the chosen scan (AC-142, AC-143, AC-144)', () => {
  const answer = (body: SignedCopyCheck) => () => json(200, body);

  it('says it is checking and holds the button, then that the scan looks right, filling nothing', async () => {
    let release!: (r: Response) => void;
    check = () => new Promise<Response>((resolve) => (release = resolve));
    await openSign();
    choose();
    expect(form().getByText(t.checking)).toBeInTheDocument();
    expect(submit()).toBeDisabled();
    expect(submit()).toHaveAccessibleDescription(t.wait);
    await act(async () => release(json(200, { differences: [], unreadable: [] })));
    expect(await form().findByText(t.matches)).toBeInTheDocument();
    expect(submit()).toBeEnabled();
    for (const m of board) expect(person(m.full_name)).not.toBeChecked();
    expect(count(t.for)).toHaveValue(null);
  });

  it('names every difference with both values and needs a confirmation', async () => {
    check = answer({
      differences: [
        { kind: 'number', on_scan: '13', expected: '14' },
        { kind: 'meeting_date', on_scan: '2026-10-29', expected: '2026-11-05' },
        { kind: 'items', on_scan: null, expected: 'Покрівля' },
        { kind: 'draft_mark', on_scan: null, expected: null },
        { kind: 'signatures', on_scan: null, expected: null },
      ],
      unreadable: ['association'],
    });
    await openSign();
    await fillAll();
    for (const text of [
      'на скані № 13, у протоколі № 14',
      'на скані дата 29.10.2026, у протоколі 05.11.2026',
      t.difference.itemMissing('Покрівля'),
      t.difference.draft_mark,
      t.difference.signatures,
      t.unreadable(t.kind.association),
    ])
      expect(await form().findByText(text)).toBeInTheDocument();
    fireEvent.click(submit());
    expect(form().getByText(t.confirmMissing)).toBeInTheDocument();
    expect(sent).toHaveLength(0);
    fireEvent.click(person(t.confirm));
    fireEvent.click(submit());
    await waitFor(() => expect(sent).toHaveLength(1));
  });

  it('lists an unreadable value apart, with no confirmation', async () => {
    check = answer({ differences: [], unreadable: ['number', 'meeting_date'] });
    await openSign();
    await fillAll();
    expect(await form().findByText(t.unreadable('номер, дата засідання'))).toBeInTheDocument();
    expect(form().queryByText(t.matches)).toBeNull();
    expect(form().queryByRole('checkbox', { name: t.confirm })).toBeNull();
    fireEvent.click(submit());
    await waitFor(() => expect(sent).toHaveLength(1));
  });

  it.each([
    ['governance.reading_unavailable', () => problem(503, 'governance.reading_unavailable')],
    ['governance.reading_refused', () => problem(503, 'governance.reading_refused')],
    ['governance.reading_limit_reached', () => problem(429, 'governance.reading_limit_reached')],
    ['governance.reading_timeout', () => problem(503, 'governance.reading_timeout')],
    ['governance.document_unreadable', () => problem(422, 'governance.document_unreadable')],
    ['network', () => Promise.reject(new TypeError('Failed to fetch'))],
  ])('is not checked on %s and still lets the upload through', async (reason, respond) => {
    check = respond;
    await openSign();
    await fillAll();
    expect(await form().findByText(t.notChecked)).toBeInTheDocument();
    expect(dialog()).toHaveTextContent(t.notCheckedReason[reason]!);
    expect(form().getByRole('status').querySelector('[role="status"]')).toBeNull();
    fireEvent.click(submit());
    await waitFor(() => expect(sent).toHaveLength(1));
  });

  it('gives up after 60 seconds', async () => {
    check = () => new Promise<Response>(() => {});
    await openSign();
    vi.useFakeTimers();
    choose();
    act(() => vi.advanceTimersByTime(59_999));
    expect(submit()).toBeDisabled();
    act(() => vi.advanceTimersByTime(1));
    expect(form().getByText(t.notChecked)).toBeInTheDocument();
    expect(dialog()).toHaveTextContent(t.notCheckedReason['governance.reading_timeout']!);
    expect(checks[0]!.aborted).toBe(true);
    expect(submit()).toBeEnabled();
  });

  it('drops the answer about an earlier file and resets the confirmation', async () => {
    const release: ((r: Response) => void)[] = [];
    check = () => new Promise<Response>((resolve) => release.push(resolve));
    const wrong = () => json(200, { differences: [{ kind: 'number', on_scan: '13', expected: '14' }], unreadable: [] });
    await openSign();
    choose(scan('one.pdf'));
    await act(async () => release[0]!(wrong()));
    fireEvent.click(person(t.confirm));
    choose(scan('two.pdf'));
    expect(form().queryByText(t.differs)).toBeNull();
    choose(scan('three.pdf'));
    expect(checks[1]!.aborted).toBe(true);
    await act(async () => release[1]!(json(200, { differences: [], unreadable: [] })));
    expect(form().queryByText(t.matches)).toBeNull();
    expect(form().getByText(t.checking)).toBeInTheDocument();
    await act(async () => release[2]!(wrong()));
    expect(await form().findByRole('checkbox', { name: t.confirm })).not.toBeChecked();
  });
});

describe('«Виправити скан чи дані» (AC-136, AC-137, AC-141)', () => {
  const reason = (value: string) => fireEvent.change(form().getByRole('textbox', { name: t.reason }), { target: { value } });

  beforeEach(() => {
    state = 'signed';
    save = () => {
      signed = signedProtocol([version('v2', 'Помилка в голосах', 'first.pdf'), ...signed.versions]);
      return json(201, signed);
    };
  });

  it('starts from the current facts, keeps the scan, needs a reason and sends the version it replaces', async () => {
    await openCorrect();
    expect(person('Test User One')).toBeChecked();
    expect(person('Test User Two')).not.toBeChecked();
    expect(count(t.for)).toHaveValue(1);
    expect(dialog()).toHaveTextContent(t.keepScan('first.pdf'));
    expect(dialog()).toHaveTextContent(t.gemini);
    fireEvent.click(submit());
    expect(form().getByText(t.reasonMissing)).toBeInTheDocument();
    expect(sent).toHaveLength(0);
    reason('Помилка в голосах');
    fill(t.for, '2');
    fireEvent.click(submit());
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(sent[0]!.get('version_id')).toBe('v1');
    expect(sent[0]!.get('reason')).toBe('Помилка в голосах');
    expect(sent[0]!.has('scan')).toBe(false);
    expect(await facts(sent[0]!)).toMatchObject({ present_member_ids: [oneId], item_votes: [{ votes_for: 2 }] });
    expect(checks).toHaveLength(0);
    expect(await screen.findByRole('heading', { name: uk.registry.signed.history })).toBeInTheDocument();
  });

  it('checks a new file and sends it', async () => {
    await openCorrect();
    choose(scan('new.pdf'));
    expect(await form().findByText(t.matches)).toBeInTheDocument();
    reason('Не той файл');
    fireEvent.click(submit());
    await waitFor(() => expect(sent).toHaveLength(1));
    expect((sent[0]!.get('scan') as File).name).toBe('new.pdf');
    expect((sent[0]!.get('scan') as File).type).toBe('application/pdf');
    await facts(sent[0]!);
  });

  it('keeps the typed values when somebody else corrected, and replaces the new version only on the next press', async () => {
    const ok = save;
    save = () => {
      signed = signedProtocol([version('v9', 'Чужа причина', 'other.pdf'), ...signed.versions]);
      save = ok;
      return problem(409, 'governance.signed_copy_changed');
    };
    await openCorrect();
    reason('Моя причина');
    fill(t.for, '2');
    fireEvent.click(submit());
    expect(await form().findByText(t.changed)).toBeInTheDocument();
    expect(dialog()).toHaveTextContent('Чужа причина');
    expect(count(t.for)).toHaveValue(2);
    expect(sent).toHaveLength(1);
    fireEvent.click(submit());
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(sent.map((s) => s.get('version_id'))).toEqual(['v1', 'v9']);
  });

  it('says honestly what a lost answer left', async () => {
    save = () => Promise.reject(new TypeError('Failed to fetch'));
    await openCorrect();
    reason('Причина');
    fireEvent.click(submit());
    expect(await form().findByText(t.cutUnchanged)).toBeInTheDocument();
  });

  it.each([[409, 'governance.storage_moving']])('words the refusal %i %s and keeps what was typed', async (status, code) => {
    save = () => problem(status, code);
    await openCorrect();
    reason('Причина');
    choose();
    await waitFor(() => expect(submit()).toBeEnabled());
    fireEvent.click(submit());
    expect(await form().findByText(uk.storage.moving)).toBeInTheDocument();
    expect(form().getByRole('textbox', { name: t.reason })).toHaveValue('Причина');
  });

  it('words a validator 422 on the reason and keeps the values', async () => {
    save = () => problem(422, undefined, ['/reason']);
    await openCorrect();
    reason('Причина');
    fireEvent.click(submit());
    expect(await form().findByText(t.reasonMissing)).toBeInTheDocument();
    expect(form().getByRole('textbox', { name: t.reason })).toHaveValue('Причина');
  });

  it('puts the server pointer of the reason on its field', async () => {
    save = () => problem(422, 'governance.reason_required', ['/reason']);
    await openCorrect();
    reason('   x');
    fireEvent.click(submit());
    expect(await form().findByText(t.reasonMissing)).toBeInTheDocument();
    await waitFor(() => expect(form().getByRole('textbox', { name: t.reason })).toHaveFocus());
  });
});

describe('the signed page and its history (AC-136, AC-139, AC-140)', () => {
  beforeEach(() => {
    state = 'signed';
  });

  it('shows the requisites, the board, who was present and both numbers only when they differ', async () => {
    open(signedPath);
    await screen.findByRole('heading', { level: 1, name: 'Протокол № 14' });
    expect(screen.queryByText(uk.registry.paper(14))).toBeNull();
    expect(screen.getByRole('region', { name: uk.registry.signed.requisites })).toHaveTextContent('вул. Тестова, 1');
    expect(within(screen.getByRole('list', { name: uk.registry.signed.presentTitle })).getAllByRole('listitem').map((li) => li.textContent)).toEqual(['Test User One']);
    expect(screen.queryByRole('heading', { name: uk.registry.signed.history })).toBeNull();
    cleanup();
    signed = { ...signedProtocol(), number: 15 };
    open(signedPath);
    await screen.findByRole('heading', { level: 1, name: 'Протокол № 15' });
    expect(screen.getByText(uk.registry.paper(14))).toBeInTheDocument();
  });

  it('keeps each earlier version with its scan and the reason that replaced it', async () => {
    signed = signedProtocol([
      version('v3', 'третя причина', 'third.pdf', { entered_by_member_id: laterId }),
      version('v2', 'друга причина', 'second.pdf'),
      version('v1', null, 'first.pdf'),
    ]);
    open(signedPath);
    const second = await screen.findByRole('article', { name: uk.registry.signed.earlier(2) });
    expect(second).toHaveTextContent(uk.registry.signed.replaced('третя причина'));
    expect(second).toHaveTextContent('second.pdf');
    const first = screen.getByRole('article', { name: uk.registry.signed.earlier(1) });
    expect(first).toHaveTextContent(uk.registry.signed.replaced('друга причина'));
    expect(within(first).getByRole('link').getAttribute('href')).toContain('scan-v1');
    // Not on the printed board: the name comes from the roster.
    expect(await screen.findByText(/Чинна версія: Test User Later/)).toBeInTheDocument();
  });
});
