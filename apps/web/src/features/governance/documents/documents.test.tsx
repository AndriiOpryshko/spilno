import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createBrowserHistory, createMemoryHistory, createRouter, RouterProvider } from '@tanstack/react-router';
import { act, cleanup, configure, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import {
  getConfirmDocumentAmountUrl,
  getDownloadFileUrl,
  getGetProtocolQueryKey,
  getListProtocolsQueryKey,
  getGetDocumentQueryKey,
  getGetDocumentUrl,
  getListDocumentsUrl,
  getReadDocumentUrl,
  getSaveDocumentCardUrl,
  getSplitDocumentUrl,
  getUploadDocumentUrl,
} from '@/api/gen/endpoints/governance/governance';
import type { DocumentCard, DocumentReading, DocumentReadingPart, LibraryDocumentDetail } from '@/api/gen/model';
import { formatDateTime, uk } from '@/i18n/uk';
import { markedIn, starsIn } from '@/test/required-marks';
import { routeTree } from '@/routeTree.gen';

// The document library and the card (US-14) through the real route tree, on the generated client.
const t = uk.documents;
// The routes are lazy chunks: the first one of a cold run takes longer than the default second.
configure({ asyncUtilTimeout: 5000 });
const association = '00000000-0000-7000-8000-000000000001';
const member = '00000000-0000-7000-8000-00000000b001';
const v1 = '00000000-0000-7000-8000-000000000d01';
const v2 = '00000000-0000-7000-8000-000000000d02';
const uploaded = '00000000-0000-7000-8000-000000000d03';
const listPath = `/o/${association}/documents`;
const cardPath = (id: string) => `${listPath}/${id}`;

const amount = (kopiyky: number | null, at: string | null = null) => ({ amount_kopiyky: kopiyky, confirmed_by_member_id: at ? member : null, confirmed_at: at });
const card = (over: Partial<DocumentCard> = {}): DocumentCard => ({
  revision: 2,
  kind: 'estimate',
  number: '14',
  document_date: '2027-01-08',
  counterparty: 'ТОВ «Приклад-Сервіс»', counterparty_code: '12345678',
  subject: 'Заміна насоса',
  due_text: null,
  description: null,
  currency: 'UAH',
  net: amount(4275000),
  vat: amount(855000),
  total: amount(5130000),
  amounts_state: 'needs_review',
  reading_id: null,
  ...over,
});
const document = (id: string, over: Partial<LibraryDocumentDetail> = {}): LibraryDocumentDetail => ({
  id,
  used_in: [],
  file: {
    id: id.replace('000d0', '000700'),
    original_name: `koshtorys-${id.slice(-1)}.pdf`,
    media_type: 'application/pdf',
    size_bytes: 10,
    sha256: 'x',
    uploaded_by_member_id: member,
    created_at: '2027-01-10T09:10:00Z',
  },
  card: card(),
  created_by_member_id: member,
  created_at: '2027-01-10T09:10:00Z',
  reading_available: false,
  reading: null,
  card_reading: null,
  superseded: false,
  versions: [{ id, previous_version_id: null, created_at: '2027-01-10T09:10:00Z' }],
  ...over,
});
const emptyCard = card({ revision: 0, kind: null, number: null, document_date: null, counterparty: null, counterparty_code: null, subject: null, net: amount(null), vat: amount(null), total: amount(null), amounts_state: 'no_card' });

let documents: Record<string, LibraryDocumentDetail>;
let calls: string[];
let bodies: unknown[];
let listAnswer: (params: URLSearchParams) => Response | Promise<Response>;
let writeAnswer: () => Response;
let readAnswer: () => Response | Promise<Response>;
let uploadAnswer: () => Response;
let fileAnswer: () => Response;
let disabled: boolean;
let position: 'member' | 'auditor';
// Unset: the session is a self-hosted one only when it says so.
let hosted: boolean | undefined;
let created: string[];
let revoked: string[];
let queryClient: QueryClient;

const json = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': status >= 400 ? 'application/problem+json' : 'application/json' } });
const problem = (status: number, code: string | undefined, errors?: { pointer: string; detail: string }[]) =>
  json(status, { type: 'about:blank', title: 'Problem', status, code, detail: 'server text', errors });

function fakeApi(input: RequestInfo | URL, init?: RequestInit) {
  const url = new URL(String(input), 'http://localhost');
  const path = url.pathname;
  const method = init?.method ?? 'GET';
  calls.push(`${method} ${path}${url.search}`);
  if (path.endsWith('/identity/session')) return Promise.resolve(json(200, { account_id: member, email: 'user-1@example.test', is_operator: false, hosted }));
  if (path.endsWith('/identity/memberships')) {
    return Promise.resolve(
      json(200, { items: [{ association_id: association, association_name: 'ОСББ «Липки»', association_state: disabled ? 'disabled' : 'connected', board_member_id: member, position }], next_cursor: null }),
    );
  }
  if (path.includes('/identity/associations/')) return Promise.resolve(disabled ? problem(403, 'identity.association_disabled') : json(404, {}));
  if (disabled) return Promise.resolve(problem(403, 'identity.association_disabled'));
  if (path.endsWith('/board-members')) return Promise.resolve(json(200, { items: [{ id: member, full_name: 'Тестова Особа' }], next_cursor: null }));
  if (path.includes('/files/')) return Promise.resolve(fileAnswer());
  if (path === getListDocumentsUrl(association) && method === 'GET') return Promise.resolve(listAnswer(url.searchParams));
  if (path === getUploadDocumentUrl(association) && method === 'POST') {
    const form = init?.body as FormData;
    bodies.push({ file: (form.get('file') as File).name, previous: form.get('previous_version_id') });
    return Promise.resolve(uploadAnswer());
  }
  if (path === getReadDocumentUrl(association, v2) && method === 'POST') return Promise.resolve(readAnswer());
  if (method === 'PUT' || method === 'POST') {
    bodies.push(JSON.parse(String(init?.body)));
    return Promise.resolve(writeAnswer());
  }
  const found = Object.values(documents).find((d) => path === getGetDocumentUrl(association, d.id));
  return Promise.resolve(found ? json(200, found) : problem(404, 'governance.not_found'));
}

function open(initial: string, history = createMemoryHistory({ initialEntries: [initial] })) {
  queryClient = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  const router = createRouter({ routeTree, context: { queryClient }, history });
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
  return router;
}

const input = (label: string) => screen.getByLabelText(label, { selector: 'input, textarea, select' }) as HTMLInputElement;
const type = (label: string, value: string) => fireEvent.change(input(label), { target: { value } });
const click = (name: string) => fireEvent.click(screen.getByRole('button', { name }));
const confirmButton = () => screen.getByRole('button', { name: t.confirm });
const whyOf = (element: HTMLElement) => window.document.getElementById(element.getAttribute('aria-describedby') ?? '')?.textContent;
const openCard = async (id = v2) => {
  const router = open(cardPath(id));
  await screen.findByRole('button', { name: t.save });
  return router;
};
const refetchCard = () => act(() => queryClient.refetchQueries({ queryKey: getGetDocumentQueryKey(association, v2) }));
const attach = (label: string, file: File) => fireEvent.change(screen.getByLabelText(label), { target: { files: [file] } });
const pdf = () => new File(['%PDF'], 'new.pdf', { type: 'application/pdf' });

beforeEach(() => {
  calls = [];
  bodies = [];
  created = [];
  revoked = [];
  disabled = false;
  position = 'member';
  hosted = undefined;
  documents = { [v2]: document(v2) };
  listAnswer = () => json(200, { items: Object.values(documents), next_cursor: null });
  writeAnswer = () => json(200, documents[v2]);
  readAnswer = () => answerWith(reading());
  uploadAnswer = () => {
    documents[uploaded] = document(uploaded, { card: emptyCard });
    return json(201, documents[uploaded]);
  };
  fileAnswer = () => new Response('%PDF', { status: 200 });
  vi.stubGlobal('fetch', vi.fn(fakeApi));
  URL.createObjectURL = vi.fn((blob: Blob) => {
    created.push(`blob:${created.length} ${blob.type}`);
    return `blob:${created.length - 1}`;
  });
  URL.revokeObjectURL = vi.fn((url: string) => void revoked.push(url));
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe('the menu and the library (AC-45, AC-53)', () => {
  it('links «Документи» in the navigation', async () => {
    open(listPath);
    const links = await screen.findAllByRole('link', { name: uk.nav.documents });
    expect(links[0]!.getAttribute('href')).toBe(listPath);
  });

  it('lists a document by type and number with its counterparty, date, total and state, else by file name', async () => {
    documents[v1] = document(v1, { card: emptyCard });
    open(listPath);
    const row = await screen.findByRole('link', { name: /Кошторис № 14/ });
    expect(row.getAttribute('href')).toBe(cardPath(v2));
    expect(row.textContent!.replace(/\s/g, ' ')).toMatch(/ТОВ «Приклад-Сервіс» · від 08\.01\.2027 · Сума до сплати 51 300,00 грн.*Перевірте суми/);
    expect(screen.getByRole('link', { name: /koshtorys-1\.pdf.*Заповніть картку/ })).toBeInTheDocument();
  });

  it.each([
    ['needs_review', 'Перевірте суми'],
    ['no_amounts', 'Без сум'],
    ['confirmed', 'Підтверджено'],
    ['no_card', 'Заповніть картку'],
  ] as const)('names the state %s', async (state, label) => {
    documents = { [v2]: document(v2, { card: card({ amounts_state: state }) }) };
    open(listPath);
    expect(await screen.findByRole('link', { name: new RegExp(label) })).toBeInTheDocument();
  });

  it('sends search, type and «Лише непідтверджені» to the API, and says when nothing matches without flashing', async () => {
    let release: () => void = () => {};
    listAnswer = (params) => {
      if (!params.get('q')) return json(200, { items: [documents[v2]], next_cursor: null });
      return new Promise<Response>((resolve) => (release = () => resolve(json(200, { items: [], next_cursor: null }))));
    };
    open(listPath);
    await screen.findByRole('link', { name: /№ 14/ });
    type(t.search, ' насос ');
    await waitFor(() => expect(calls).toContain(`GET ${getListDocumentsUrl(association, { q: 'насос' })}`));
    // The shown rows stay while the new search is read.
    expect(screen.getByRole('link', { name: /№ 14/ })).toBeInTheDocument();
    expect(screen.queryByText(t.noMatch)).toBeNull();
    await act(async () => release());
    expect(await screen.findByText(t.noMatch)).toBeInTheDocument();
    expect(screen.queryByText(t.empty)).toBeNull();

    type(t.type, 'invoice');
    fireEvent.click(screen.getByLabelText(t.unconfirmedOnly));
    await waitFor(() => expect(calls).toContain(`GET ${getListDocumentsUrl(association, { q: 'насос', kind: 'invoice', unconfirmed: true })}`));
  });

  it('pages by next_cursor with «Показати ще»', async () => {
    documents[v1] = document(v1, { card: emptyCard });
    listAnswer = (params) => json(200, params.get('cursor') ? { items: [documents[v1]], next_cursor: null } : { items: [documents[v2]], next_cursor: 'c2' });
    open(listPath);
    fireEvent.click(await screen.findByRole('button', { name: t.more }));
    expect(await screen.findByRole('link', { name: /koshtorys-1/ })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: /№ 14/ })).toBeInTheDocument();
    expect(calls).toContain(`GET ${getListDocumentsUrl(association, { cursor: 'c2' })}`);
    await waitFor(() => expect(screen.queryByRole('button', { name: t.more })).toBeNull());
  });

  it('keeps the loaded rows when «Показати ще» fails, and pages again', async () => {
    documents[v1] = document(v1, { card: emptyCard });
    let fail = true;
    listAnswer = (params) => {
      if (!params.get('cursor')) return json(200, { items: [documents[v2]], next_cursor: 'c2' });
      return fail ? problem(500, undefined) : json(200, { items: [documents[v1]], next_cursor: null });
    };
    open(listPath);
    fireEvent.click(await screen.findByRole('button', { name: t.more }));
    await screen.findByRole('alert');
    expect(screen.getByRole('link', { name: /№ 14/ })).toBeInTheDocument();
    fail = false;
    click(t.more);
    expect(await screen.findByRole('link', { name: /koshtorys-1/ })).toBeInTheDocument();
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it('says that the library is empty', async () => {
    documents = {};
    open(listPath);
    expect(await screen.findByText(t.empty)).toBeInTheDocument();
  });

  it('shows no error and no upload in a вимкнене ОСББ', async () => {
    disabled = true;
    open(listPath);
    await waitFor(() => expect(calls.some((c) => c.includes('/documents'))).toBe(true));
    await waitFor(() => expect(screen.queryByRole('button', { name: t.upload })).toBeNull());
    expect(screen.queryByText(uk.association.requestFailed)).toBeNull();
  });
});

describe('upload (AC-45)', () => {
  it('opens the card of the uploaded document', async () => {
    const router = open(listPath);
    await screen.findByRole('link', { name: /№ 14/ });
    attach(t.fileLabel, pdf());
    click(t.upload);
    await waitFor(() => expect(router.state.location.pathname).toBe(cardPath(uploaded)));
    expect(bodies).toEqual([{ file: 'new.pdf', previous: null }]);
    expect(await screen.findByRole('button', { name: t.save })).toBeInTheDocument();
    expect(input(t.fields.number).value).toBe('');
  });

  it.each([
    ['another kind', new File(['x'], 'a.txt', { type: 'text/plain' }), t.fileInvalid],
    ['an empty file', new File([], 'a.pdf', { type: 'application/pdf' }), t.fileEmpty],
    ['over 20 MB', new File([new Uint8Array(20 * 1024 * 1024 + 1)], 'a.pdf', { type: 'application/pdf' }), t.fileInvalid],
    ['no name', new File(['x'], '', { type: 'application/pdf' }), t.fileNameInvalid],
    ['a long name', new File(['x'], `${'a'.repeat(256)}.pdf`, { type: 'application/pdf' }), t.fileNameInvalid],
  ])('refuses %s without a request', async (_, file, text) => {
    open(listPath);
    await screen.findByRole('link', { name: /№ 14/ });
    attach(t.fileLabel, file);
    click(t.upload);
    expect(await screen.findByRole('alert')).toHaveTextContent(text);
    expect(bodies).toEqual([]);
  });

  it('counts the name in characters like the server: 255 astral symbols go through', async () => {
    open(listPath);
    await screen.findByRole('link', { name: /№ 14/ });
    attach(t.fileLabel, new File(['x'], `${'😀'.repeat(251)}.pdf`, { type: 'application/pdf' }));
    click(t.upload);
    await waitFor(() => expect(bodies).toHaveLength(1));
  });

  it.each([
    [413, undefined, t.fileInvalid],
    [422, 'governance.file_invalid', t.fileInvalid],
    [403, 'identity.association_disabled', uk.association.disabled('server text')],
    [409, 'governance.drive_not_connected', uk.storage.notConnected],
    [503, 'governance.storage_unavailable', t.refusal['governance.storage_unavailable']!],
  ])('explains a %i refusal of the server', async (status, code, text) => {
    uploadAnswer = () => problem(status, code);
    open(listPath);
    await screen.findByRole('link', { name: /№ 14/ });
    attach(t.fileLabel, pdf());
    click(t.upload);
    expect(await screen.findByRole('alert')).toHaveTextContent(text);
  });

  it('reads the library again when the person has left during the upload', async () => {
    let release: () => void = () => {};
    const answer = uploadAnswer;
    uploadAnswer = () => new Promise<Response>((resolve) => (release = () => resolve(answer()))) as unknown as Response;
    const router = open(listPath);
    await screen.findByRole('link', { name: /№ 14/ });
    attach(t.fileLabel, pdf());
    click(t.upload);
    await screen.findByRole('button', { name: t.uploading });
    await act(() => router.navigate({ to: cardPath(v2) }));
    await screen.findByRole('button', { name: t.save });
    await act(async () => release());
    await waitFor(() => expect(queryClient.getQueryData(getGetDocumentQueryKey(association, uploaded))).toBeDefined());
    expect(router.state.location.pathname).toBe(cardPath(v2));
  });
});

describe('versions (AC-47)', () => {
  const versions = [
    { id: v1, previous_version_id: null, created_at: '2027-01-08T09:10:00Z' },
    { id: v2, previous_version_id: v1, created_at: '2027-01-10T09:10:00Z' },
  ];

  it('shows a replaced version read-only with the way to the latest one', async () => {
    documents = { [v1]: document(v1, { superseded: true, versions }), [v2]: document(v2, { versions }) };
    await openCard(v1);
    expect(screen.getByRole('link', { name: t.latest }).getAttribute('href')).toBe(cardPath(v2));
    for (const label of [t.type, t.fields.number, t.fields.description, t.amount.total]) expect(input(label)).toBeDisabled();
    const buttons = [screen.getByRole('button', { name: t.save }), confirmButton(), screen.getByRole('button', { name: t.uploadVersion })];
    for (const button of buttons) {
      expect(button).toBeDisabled();
      expect(whyOf(button)).toBe(t.replaced);
    }
    expect(screen.getByRole('link', { name: t.version(2, '10.01.2027') }).getAttribute('href')).toBe(cardPath(v2));
  });

  it('uploads a new version with previous_version_id and opens it', async () => {
    const router = await openCard();
    attach(t.newVersionFile, pdf());
    click(t.uploadVersion);
    await waitFor(() => expect(router.state.location.pathname).toBe(cardPath(uploaded)));
    expect(bodies).toEqual([{ file: 'new.pdf', previous: v2 }]);
  });

  it('locks the card while its new version is uploading', async () => {
    uploadAnswer = () => new Promise<Response>(() => {}) as unknown as Response;
    await openCard();
    attach(t.newVersionFile, pdf());
    click(t.uploadVersion);
    await waitFor(() => expect(input(t.fields.number)).toBeDisabled());
    for (const label of [t.type, t.fields.document_date, t.fields.description, t.amount.total]) expect(input(label)).toBeDisabled();
    expect(screen.getByRole('button', { name: t.save })).toBeDisabled();
    expect(confirmButton()).toBeDisabled();
  });

  it('numbers two versions that replace the same one alike, as the справа does', async () => {
    const branched = [...versions, { id: uploaded, previous_version_id: v1, created_at: '2027-01-11T09:10:00Z' }];
    documents = { [v2]: document(v2, { versions: branched }) };
    await openCard();
    expect(screen.getByRole('link', { name: t.version(2, '10.01.2027') })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: t.version(2, '11.01.2027') })).toBeInTheDocument();
  });

  it('explains an upload over a version that is already replaced', async () => {
    uploadAnswer = () => problem(409, 'governance.document_superseded');
    await openCard();
    attach(t.newVersionFile, pdf());
    click(t.uploadVersion);
    expect(await screen.findByRole('alert')).toHaveTextContent(t.refusal['governance.document_superseded']!);
  });
});

describe('the card (AC-48, AC-49, AC-50)', () => {
  it('saves every field with the amounts as integers of kopiyky', async () => {
    await openCard();
    click(t.manual);
    type(t.type, 'invoice');
    type(t.fields.number, '208');
    type(t.fields.counterparty, '');
    type(t.fields.due_text, 'до 1 березня');
    type(t.fields.description, 'примітка');
    type(t.amount.net, '42 750,5');
    type(t.amount.vat, '0');
    click(t.save);
    await waitFor(() => expect(bodies).toHaveLength(1));
    expect(calls).toContain(`PUT ${getSaveDocumentCardUrl(association, v2)}`);
    expect(bodies[0]).toEqual({
      card_revision: 2,
      reading_id: null,
      kind: 'invoice',
      number: '208',
      document_date: '2027-01-08',
      counterparty: null,
      counterparty_code: '12345678',
      subject: 'Заміна насоса',
      due_text: 'до 1 березня',
      description: 'примітка',
      net_kopiyky: 4275050,
      vat_kopiyky: 0,
      total_kopiyky: 5130000,
    });
  });

  it('explains an amount that does not parse at its field and sends nothing', async () => {
    await openCard();
    click(t.manual);
    type(t.amount.vat, '-5');
    click(t.save);
    expect(input(t.amount.vat)).toHaveAccessibleDescription(t.badAmount);
    expect(bodies).toEqual([]);
  });

  it('shows every field error of a 422 at its field, in Ukrainian', async () => {
    const fields = Object.keys(t.fieldErrors);
    writeAnswer = () => problem(422, undefined, fields.map((f) => ({ pointer: `/${f}`, detail: 'server text' })));
    await openCard();
    click(t.manual);
    click(t.save);
    await waitFor(() => expect(input(t.fields.number)).toHaveAccessibleDescription(t.fieldErrors.number!));
    for (const [label, field] of [
      [t.type, 'kind'],
      [t.fields.document_date, 'document_date'],
      [t.fields.counterparty, 'counterparty'],
      [t.fields.subject, 'subject'],
      [t.fields.due_text, 'due_text'],
      [t.fields.description, 'description'],
      [t.amount.net, 'net_kopiyky'],
      [t.amount.vat, 'vat_kopiyky'],
      [t.amount.total, 'total_kopiyky'],
    ] as const) {
      expect(input(label)).toHaveAccessibleDescription(t.fieldErrors[field]!);
    }
    expect(screen.queryByText('server text')).toBeNull();
  });

  it('leaves too long text to the server instead of cutting it', async () => {
    await openCard();
    for (const label of [t.fields.number, t.fields.counterparty, t.fields.subject, t.fields.due_text, t.fields.description]) {
      expect(input(label)).not.toHaveAttribute('maxlength');
    }
  });

  it('refuses a partly typed date at its field and sends nothing', async () => {
    documents = { [v2]: document(v2, { card: card({ document_date: null }) }) };
    await openCard();
    Object.defineProperty(input(t.fields.document_date), 'validity', { value: { badInput: true } });
    click(t.save);
    expect(input(t.fields.document_date)).toHaveAccessibleDescription(t.fieldErrors.document_date!);
    expect(bodies).toEqual([]);
  });

  it('does not blame the storage for a save the server cannot take now', async () => {
    writeAnswer = () => problem(503, undefined);
    await openCard();
    click(t.save);
    expect(await screen.findByRole('alert')).toHaveTextContent(t.failed);
  });

  it('says how the three amounts add up', async () => {
    await openCard();
    click(t.manual);
    const line = () => screen.getByRole('status').textContent!.replace(/\s/g, ' ');
    expect(line()).toBe(t.matches);
    type(t.amount.total, '51 300,01');
    expect(line()).toBe(t.differs('0,01 грн'));
    type(t.amount.vat, '');
    expect(line()).toBe(t.missing);
  });

  it('says in sight that a saved card is not a confirmed one, also while the person types', async () => {
    await openCard();
    expect(screen.getByText(t.confirmHint)).toBeInTheDocument();
    type(t.fields.number, '15');
    expect(screen.getByText(t.confirmHint)).toBeInTheDocument();
    // One sum: no add-up line.
    expect(screen.queryByRole('status')).toBeNull();
  });

  it('splits ПДВ out of the one sum, half a kopiyka up, and sends nulls when unchecked', async () => {
    documents = { [v2]: document(v2, { card: emptyCard }) };
    await openCard();
    type(t.amount.total, '100');
    fireEvent.click(screen.getByLabelText(t.withVat));
    expect(screen.getByText(/^Без ПДВ:/).textContent).toBe(t.split('83,33', '16,67'));
    click(t.save);
    await waitFor(() => expect(bodies[0]).toMatchObject({ net_kopiyky: 8333, vat_kopiyky: 1667, total_kopiyky: 10000 }));
    fireEvent.click(screen.getByLabelText(t.withVat));
    type(t.amount.total, '100');
    click(t.save);
    await waitFor(() => expect(bodies[1]).toMatchObject({ net_kopiyky: null, vat_kopiyky: null, total_kopiyky: 10000 }));
  });

  it('splits 0,03 грн into ПДВ 0,01 and 0,02 without it', async () => {
    documents = { [v2]: document(v2, { card: emptyCard }) };
    await openCard();
    type(t.amount.total, '0,03');
    fireEvent.click(screen.getByLabelText(t.withVat));
    expect(screen.getByText(/^Без ПДВ:/).textContent).toBe(t.split('0,02', '0,01'));
  });

  it('opens a card that is not 20% in manual mode, unchanged, and says why it cannot be confirmed', async () => {
    documents = { [v2]: document(v2, { card: card({ total: amount(5130001) }) }) };
    await openCard();
    expect(input(t.amount.net).value.replace(/\s/g, '')).toBe('42750,00');
    expect(screen.queryByLabelText(t.withVat)).toBeNull();
    expect(screen.queryByText(t.confirmHint)).toBeNull();
    expect(confirmButton()).toBeDisabled();
    // The reason is the difference, not «save first»: opening changed nothing.
    expect(whyOf(confirmButton())).toBe(screen.getByRole('status').textContent);
  });

  it('confirms all sums with the shown revision and then says when and who', async () => {
    const at = '2027-01-10T12:05:00Z';
    writeAnswer = () => json(200, document(v2, { card: card({ revision: 3, net: amount(4275000, at), vat: amount(855000, at), total: amount(5130000, at), amounts_state: 'confirmed' }) }));
    await openCard();
    click(t.confirm);
    await waitFor(() => expect(bodies).toEqual([{ card_revision: 2, amount: 'all' }]));
    expect(calls).toContain(`POST ${getConfirmDocumentAmountUrl(association, v2)}`);
    expect(await screen.findByText(`${t.confirmed(formatDateTime(at))} · Тестова Особа`)).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: t.confirm })).toBeNull();
    expect(screen.queryByText(t.confirmHint)).toBeNull();
    // Editing the amount takes the mark off the screen; saving it is what drops the confirmation.
    type(t.amount.total, '1');
    expect(screen.queryByText(new RegExp(t.confirmed(formatDateTime(at))))).toBeNull();
  });

  it('says why «Підтвердити» is off: no sums, unsaved edits', async () => {
    documents = { [v2]: document(v2, { card: emptyCard }) };
    await openCard();
    expect(confirmButton()).toBeDisabled();
    expect(whyOf(confirmButton())).toBe(t.emptyAmount);
    cleanup();
    documents = { [v2]: document(v2) };
    await openCard();
    expect(confirmButton()).toBeEnabled();
    type(t.fields.number, '15');
    expect(confirmButton()).toBeDisabled();
    expect(whyOf(confirmButton())).toBe(t.saveFirst);
    expect(screen.getByRole('button', { name: t.uploadVersion })).toBeDisabled();
  });

  it('shows no error in a вимкнене ОСББ and answers a missing document', async () => {
    open(cardPath(v1));
    expect(await screen.findByRole('alert')).toHaveTextContent(t.notFound);
    cleanup();
    disabled = true;
    open(cardPath(v2));
    await waitFor(() => expect(calls).toContain(`GET ${getGetDocumentUrl(association, v2)}`));
    await waitFor(() => expect(screen.queryByText(uk.association.requestFailed)).toBeNull());
    expect(screen.queryByRole('button', { name: t.save })).toBeNull();
  });
});

describe('two people with one card (AC-51)', () => {
  const theirs = () => {
    documents = { [v2]: document(v2, { card: card({ revision: 3, number: '99' }) }) };
  };

  it('keeps what was typed and sends the old revision after a background refetch, and after a refused save', async () => {
    writeAnswer = () => problem(409, 'governance.document_card_conflict');
    await openCard();
    type(t.fields.subject, 'мій текст');
    theirs();
    await refetchCard();
    expect(input(t.fields.subject).value).toBe('мій текст');
    expect(input(t.fields.number).value).toBe('14');
    click(t.save);
    expect(await screen.findByRole('alert')).toHaveTextContent(t.refusal['governance.document_card_conflict']!);
    expect(bodies[0]).toMatchObject({ card_revision: 2, subject: 'мій текст' });
    expect(input(t.fields.subject).value).toBe('мій текст');
    click(t.loadCurrent);
    await waitFor(() => expect(input(t.fields.number).value).toBe('99'));
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it('keeps the screen after a refused confirmation until the current card is asked for', async () => {
    writeAnswer = () => {
      theirs();
      return problem(409, 'governance.document_card_conflict');
    };
    await openCard();
    click(t.confirm);
    expect(await screen.findByRole('alert')).toHaveTextContent(t.refusal['governance.document_card_conflict']!);
    expect(input(t.fields.number).value).toBe('14');
    type(t.fields.subject, 'мій текст');
    await refetchCard();
    expect(input(t.fields.subject).value).toBe('мій текст');
    expect(input(t.fields.number).value).toBe('14');
    click(t.loadCurrent);
    await waitFor(() => expect(input(t.fields.number).value).toBe('99'));
  });
});

describe('leaving a card with unsaved fields', () => {
  const versions = [
    { id: v1, previous_version_id: null, created_at: '2027-01-08T09:10:00Z' },
    { id: v2, previous_version_id: v1, created_at: '2027-01-10T09:10:00Z' },
  ];
  const leave = uk.protocolPage.leave;

  it('asks on tab close only while something is typed', async () => {
    // Only a browser history listens to the window.
    window.history.replaceState(null, '', cardPath(v2));
    const history = createBrowserHistory();
    open(cardPath(v2), history);
    await screen.findByRole('button', { name: t.save });
    const unload = () => {
      const event = new Event('beforeunload', { cancelable: true });
      window.dispatchEvent(event);
      return event.defaultPrevented;
    };
    expect(unload()).toBe(false);
    type(t.fields.number, '15');
    expect(unload()).toBe(true);
    cleanup();
    history.destroy();
    window.history.replaceState(null, '', '/');
  });

  it('asks first on a link; leaving drops what was typed', async () => {
    documents = { [v1]: document(v1, { versions, superseded: true }), [v2]: document(v2, { versions }) };
    const router = await openCard(v1);
    fireEvent.click(screen.getByRole('link', { name: t.latest }));
    await waitFor(() => expect(input(t.fields.number)).toBeEnabled());
    type(t.fields.number, '15');
    fireEvent.click(screen.getByRole('link', { name: t.version(1, '08.01.2027') }));
    let dialog = await screen.findByRole('dialog', { name: leave.title });
    fireEvent.click(within(dialog).getByRole('button', { name: leave.stay }));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(router.state.location.pathname).toBe(cardPath(v2));
    expect(input(t.fields.number).value).toBe('15');
    fireEvent.click(screen.getByRole('link', { name: t.version(1, '08.01.2027') }));
    dialog = await screen.findByRole('dialog', { name: leave.title });
    fireEvent.click(within(dialog).getByRole('button', { name: leave.go }));
    await waitFor(() => expect(router.state.location.pathname).toBe(cardPath(v1)));
    expect(input(t.fields.number).value).toBe('14');
  });

  it('holds nobody who has lost the access', async () => {
    const router = await openCard();
    type(t.fields.number, '15');
    await act(() => router.navigate({ to: '/sign-in' }));
    expect(screen.queryByRole('dialog')).toBeNull();
    expect(router.state.location.pathname).not.toBe(cardPath(v2));
  });

  it('does not ask after the document is deleted', async () => {
    const router = await openCard();
    type(t.fields.number, '15');
    vi.stubGlobal('fetch', vi.fn((url: RequestInfo | URL, init?: RequestInit) => {
      if (init?.method !== 'DELETE') return fakeApi(url, init);
      documents = {};
      return Promise.resolve(new Response(null, { status: 204 }));
    }));
    click(t.delete);
    fireEvent.click(within(await screen.findByRole('dialog')).getByRole('button', { name: uk.confirmDelete.confirm }));
    await waitFor(() => expect(router.state.location.pathname).toBe(listPath));
    expect(screen.queryByRole('dialog', { name: leave.title })).toBeNull();
  });

  it('replaces a cached card with «Такого документа немає» when the document is gone', async () => {
    await openCard();
    documents = {};
    await refetchCard();
    expect(await screen.findByRole('alert')).toHaveTextContent(t.notFound);
    expect(screen.queryByRole('button', { name: t.save })).toBeNull();
    expect(screen.queryByText('Кошторис № 14')).toBeNull();
  });
});

describe('the document beside the card (AC-54)', () => {
  it('shows a PDF in a frame and frees its URL on leaving', async () => {
    await openCard();
    const frame = await screen.findByTitle('koshtorys-2.pdf');
    expect(frame.tagName).toBe('IFRAME');
    await waitFor(() => expect(frame.getAttribute('src')).toBe(`blob:${created.length - 1}#navpanes=0&toolbar=0`));
    expect(created.at(-1)).toContain('application/pdf');
    expect(screen.getByRole('link', { name: t.download }).getAttribute('href')).toBe(getDownloadFileUrl(association, documents[v2]!.file.id));
    cleanup();
    expect(revoked).toEqual(created.map((_, i) => `blob:${i}`));
  });

  it('says that a PDF cannot be shown in a browser without a PDF viewer, and fetches nothing into a frame', async () => {
    vi.stubGlobal('navigator', Object.create(navigator, { pdfViewerEnabled: { value: false } }));
    await openCard();
    expect(await screen.findByRole('alert')).toHaveTextContent(t.previewFailed);
    expect(screen.queryByTitle('koshtorys-2.pdf')).toBeNull();
    expect(screen.queryByRole('button', { name: t.previewRetry })).toBeNull();
    expect(screen.getByRole('link', { name: t.download })).toBeInTheDocument();
    expect(created).toHaveLength(0);
  });

  it('shows an image with its name as the alternative text', async () => {
    const d = document(v2);
    documents = { [v2]: { ...d, file: { ...d.file, original_name: 'photo.png', media_type: 'image/png' } } };
    await openCard();
    const image = await screen.findByRole('img', { name: 'photo.png' });
    await waitFor(() => expect(image.getAttribute('src')).toBe(`blob:${created.length - 1}`));
    expect(created.at(-1)).toContain('image/png');
  });

  it('says that an image the browser cannot decode cannot be shown, and shows another file', async () => {
    const d = document(v2);
    documents = { [v1]: document(v1), [v2]: { ...d, file: { ...d.file, original_name: 'photo.png', media_type: 'image/png' } } };
    const router = await openCard();
    fireEvent.error(await screen.findByRole('img', { name: 'photo.png' }));
    expect(await screen.findByRole('alert')).toHaveTextContent(t.previewFailed);
    expect(screen.queryByRole('img', { name: 'photo.png' })).toBeNull();
    expect(screen.queryByRole('button', { name: t.previewRetry })).toBeNull();
    expect(screen.getByRole('link', { name: t.download })).toBeInTheDocument();
    await act(() => router.navigate({ to: cardPath(v1) }));
    expect(await screen.findByTitle('koshtorys-1.pdf')).toBeInTheDocument();
    expect(screen.queryByText(t.previewFailed)).toBeNull();
  });

  it('says that it cannot be shown, retries, and leaves the card usable with a download link', async () => {
    fileAnswer = () => problem(503, 'governance.storage_unavailable');
    await openCard();
    expect(await screen.findByRole('alert')).toHaveTextContent(t.previewFailed);
    expect(screen.getByRole('link', { name: t.download })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: t.save })).toBeEnabled();
    fileAnswer = () => new Response('%PDF', { status: 200 });
    click(t.previewRetry);
    expect(await screen.findByTitle('koshtorys-2.pdf')).toBeInTheDocument();
    expect(within(screen.getByRole('main')).queryByText(t.previewFailed)).toBeNull();
  });
});

describe('the protocols that use a document (AC-58)', () => {
  const p1 = '00000000-0000-7000-8000-00000000a001';
  const p2 = '00000000-0000-7000-8000-00000000a002';
  const protocols = `/o/${association}/protocols`;
  const used = [
    { protocol_id: p2, meeting_date: '2027-01-12', state: 'draft' as const },
    { protocol_id: p1, meeting_date: '2026-12-15', state: 'signed' as const },
  ];
  const hrefsOf = (links: HTMLElement[]) => links.map((a) => a.getAttribute('href'));

  it('shows them in the library, a link per meeting date, and a dash when there is none', async () => {
    documents = { [v2]: document(v2, { used_in: used }), [v1]: document(v1) };
    open(listPath);
    const [first, second] = within(await screen.findByRole('list', { name: t.title })).getAllByRole('listitem');
    expect(first).toHaveTextContent(`${t.usedIn}: 12.01.2027, 15.12.2026`);
    expect(hrefsOf(within(first!).getAllByRole('link'))).toEqual([cardPath(v2), `${protocols}/${p2}`, `${protocols}/${p1}`]);
    expect(second).toHaveTextContent(`${t.usedIn}: —`);
  });

  it('names them on the card, and nothing when there is none', async () => {
    documents = { [v2]: document(v2, { used_in: used }) };
    await openCard();
    expect(screen.getByRole('link', { name: '12.01.2027' }).getAttribute('href')).toBe(`${protocols}/${p2}`);
    expect(screen.getByRole('main')).toHaveTextContent(`${t.usedInCard} 12.01.2027, 15.12.2026`);
    cleanup();
    documents = { [v2]: document(v2) };
    await openCard();
    expect(screen.getByRole('main')).not.toHaveTextContent(t.usedInCard);
  });

  it('leads back to the protocol it was opened from, across versions and a new version', async () => {
    const versions = [
      { id: v1, previous_version_id: null, created_at: '2027-01-08T09:10:00Z' },
      { id: v2, previous_version_id: v1, created_at: '2027-01-10T09:10:00Z' },
    ];
    documents = { [v1]: document(v1, { superseded: true, versions }), [v2]: document(v2, { versions }) };
    const router = open(`${cardPath(v1)}?protocol=${p1}`);
    await screen.findByRole('button', { name: t.save });
    const back = () => screen.getByRole('link', { name: t.backToProtocol });
    expect(back().getAttribute('href')).toBe(`${protocols}/${p1}`);
    expect(within(screen.getByRole('navigation', { name: 'Breadcrumbs' })).queryByRole('link', { name: uk.nav.documents })).toBeNull();
    fireEvent.click(screen.getByRole('link', { name: t.latest }));
    await waitFor(() => expect(router.state.location.pathname).toBe(cardPath(v2)));
    expect(router.state.location.search).toEqual({ protocol: p1 });
    await screen.findByRole('button', { name: t.save });
    attach(t.newVersionFile, pdf());
    click(t.uploadVersion);
    await waitFor(() => expect(router.state.location.pathname).toBe(cardPath(uploaded)));
    expect(router.state.location.search).toEqual({ protocol: p1 });
    expect(back().getAttribute('href')).toBe(`${protocols}/${p1}`);
  });

  it('ignores a protocol in the address that is not an id', async () => {
    open(`${cardPath(v2)}?protocol=../../settings`);
    await screen.findByRole('button', { name: t.save });
    expect(screen.queryByRole('link', { name: t.backToProtocol })).toBeNull();
    expect(within(screen.getByRole('navigation', { name: 'Breadcrumbs' })).getByRole('link', { name: uk.nav.documents })).toBeInTheDocument();
  });

  it('reads the protocols again after a card is saved: a чернетка shows its values', async () => {
    await openCard();
    const keys = [getGetProtocolQueryKey(association, p1), getListProtocolsQueryKey(association)];
    for (const key of keys) queryClient.setQueryData(key, {});
    click(t.save);
    await waitFor(() => expect(keys.map((key) => queryClient.getQueryState(key)?.isInvalidated)).toEqual([true, true]));
  });
});

describe('deleting a document', () => {
  const dialog = async () => {
    click(uk.documents.delete);
    return screen.findByRole('dialog', { name: t.deleteTitle('Кошторис № 14') });
  };
  const remove = async () => fireEvent.click(within(await dialog()).getByRole('button', { name: uk.confirmDelete.confirm }));
  const deletions = () => calls.filter((c) => c.startsWith('DELETE'));

  it('asks first, then goes to the library and does not read the deleted document again', async () => {
    const router = await openCard();
    vi.stubGlobal('fetch', vi.fn((url: RequestInfo | URL, init?: RequestInit) => {
      if (init?.method !== 'DELETE') return fakeApi(url, init);
      calls.push(`DELETE ${String(url)}`);
      documents = {};
      return Promise.resolve(new Response(null, { status: 204 }));
    }));
    await remove();
    await waitFor(() => expect(router.state.location.pathname).toBe(listPath));
    expect(await screen.findByText(t.empty)).toBeInTheDocument();
    expect(deletions()).toEqual([`DELETE ${getGetDocumentUrl(association, v2)}`]);
    expect(calls.slice(calls.indexOf(deletions()[0]!)).filter((c) => c === `GET ${getGetDocumentUrl(association, v2)}`)).toEqual([]);
  });

  it.each([
    ['says in a self-hosted installation that the history keeps the file name', false, true],
    ['says nothing of a history in the hosted one', true, false],
  ])('%s', async (_, isHosted, kept) => {
    hosted = isHosted;
    await openCard();
    const shown = await dialog();
    await waitFor(() => expect(calls.some((c) => c.endsWith('/identity/session'))).toBe(true));
    if (kept) await waitFor(() => expect(shown).toHaveTextContent(`${t.deleteText} ${t.historyKeeps}`));
    else {
      expect(shown).toHaveTextContent(t.deleteText);
      expect(shown).not.toHaveTextContent(t.historyKeeps);
    }
  });

  it('says why the server refused', async () => {
    await openCard();
    vi.stubGlobal('fetch', vi.fn((url: RequestInfo | URL, init?: RequestInit) =>
      init?.method === 'DELETE' ? Promise.resolve(problem(409, 'governance.document_in_use')) : fakeApi(url, init)));
    await remove();
    expect(await screen.findByRole('alert')).toHaveTextContent(t.deleteRefusal['governance.document_in_use']);
    // No protocol is named: a decision template may be what holds it.
    expect(screen.getByRole('alert')).toHaveTextContent('шаблон рішень');
  });

  it('words a delete refused because the files are being moved', async () => {
    await openCard();
    vi.stubGlobal('fetch', vi.fn((url: RequestInfo | URL, init?: RequestInit) =>
      init?.method === 'DELETE' ? Promise.resolve(problem(409, 'governance.storage_moving')) : fakeApi(url, init)));
    await remove();
    expect(await screen.findByRole('alert')).toHaveTextContent(uk.storage.moving);
  });

  it('keeps delete and split off with the reason while the files are being moved', async () => {
    documents = { [v2]: document(v2, { card: card(), reading: reading({ page_count: 2, parts: [1, 2].map((n) => ({ ...reading(), first_page: n, last_page: n, amounts_issue: null })) }) }) };
    vi.stubGlobal('fetch', vi.fn((url: RequestInfo | URL, init?: RequestInit) =>
      String(url).endsWith('/storage-connection') ? Promise.resolve(json(200, { move: { state: 'running' } })) : fakeApi(url, init)));
    await openCard();
    await waitFor(() => expect(screen.getByRole('button', { name: uk.documents.delete })).toHaveAttribute('aria-disabled', 'true'));
    expect(screen.getByRole('button', { name: uk.documents.delete })).toHaveAccessibleDescription(uk.storage.moving);
    const split = screen.getByRole('button', { name: t.parts.split });
    expect(split).toBeDisabled();
    expect(split).toHaveAccessibleDescription(uk.storage.moving);
  });

  it('keeps the dialog with the reason open when the refreshed card turns out to be in use', async () => {
    await openCard();
    vi.stubGlobal('fetch', vi.fn((url: RequestInfo | URL, init?: RequestInit) => {
      if (init?.method !== 'DELETE') return fakeApi(url, init);
      documents = { [v2]: document(v2, { used_in: [{ protocol_id: v1, meeting_date: '2027-03-03', state: 'draft' }] }) };
      return Promise.resolve(problem(409, 'governance.document_in_use'));
    }));
    await remove();
    await screen.findByText(new RegExp(`${t.usedInCard}`));
    const open_ = screen.getByRole('dialog');
    expect(within(open_).getByRole('alert')).toHaveTextContent(t.deleteRefusal['governance.document_in_use']);
    fireEvent.click(within(open_).getByRole('button', { name: uk.confirmDelete.cancel }));
    await waitFor(() => expect(screen.getByRole('button', { name: uk.documents.delete })).toHaveAttribute('aria-disabled', 'true'));
  });

  it('sends nothing when the dialog is cancelled', async () => {
    await openCard();
    fireEvent.click(within(await dialog()).getByRole('button', { name: uk.confirmDelete.cancel }));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(deletions()).toEqual([]);
  });

  it('deletes from the library list, which is read again without it', async () => {
    open(listPath);
    vi.stubGlobal('fetch', vi.fn((url: RequestInfo | URL, init?: RequestInit) => {
      if (init?.method !== 'DELETE') return fakeApi(url, init);
      calls.push(`DELETE ${String(url)}`);
      documents = {};
      return Promise.resolve(new Response(null, { status: 204 }));
    }));
    fireEvent.click(await screen.findByRole('button', { name: t.deleteLabel('Кошторис № 14') }));
    fireEvent.click(within(await screen.findByRole('dialog')).getByRole('button', { name: uk.confirmDelete.confirm }));
    expect(await screen.findByText(t.empty)).toBeInTheDocument();
    expect(deletions()).toEqual([`DELETE ${getGetDocumentUrl(association, v2)}`]);
  });

  it('is off with the dates on a document that protocols use, in the library too', async () => {
    documents = { [v2]: document(v2, { used_in: [{ protocol_id: v1, meeting_date: '2027-03-03', state: 'draft' }] }) };
    open(listPath);
    const button = await screen.findByRole('button', { name: t.deleteLabel('Кошторис № 14') });
    expect(button).toHaveAttribute('aria-disabled', 'true');
    expect(whyOf(button)).toBe(t.deleteUsed('03.03.2027'));
  });
});

const reading = (over: Partial<DocumentReading> = {}): DocumentReading => ({
  id: '00000000-0000-7000-8000-000000000e01',
  kind: 'invoice',
  number: '208',
  document_date: '2027-02-01',
  counterparty: 'ПП «Модель»', counterparty_code: null,
  subject: 'Ремонт даху',
  due_text: null,
  net_kopiyky: null,
  vat_kopiyky: 200000,
  total_kopiyky: 1200000,
  amounts_issue: null,
  page_count: null,
  parts: [],
  unsaved: true,
  finished_at: '2027-02-02T10:00:00Z',
  ...over,
});
// The server stores the reading; the card stays.
const answerWith = (result: DocumentReading) => {
  documents[v2] = { ...documents[v2]!, reading: result };
  return json(200, documents[v2]);
};

describe('«Заповнити з документа» (US-16)', () => {
  const readCalls = () => calls.filter((c) => c === `POST ${getReadDocumentUrl(association, v2)}`);
  const readButton = () => screen.getByRole('button', { name: t.read });
  const setup = (over: Partial<LibraryDocumentDetail> = {}) => {
    documents = { [v2]: document(v2, { card: emptyCard, reading_available: true, ...over }) };
  };
  const described = (label: string) => expect(input(label)).toHaveAccessibleDescription(t.fromModel);
  const plain = (label: string) => input(label).value.replace(/\s/g, '');
  const readFilled = async () => {
    await waitFor(() => expect(input(t.fields.number).value).toBe('208'));
  };

  it('reads an empty form at once, marks what the model gave and saves nothing by itself (AC-69, AC-70, AC-72)', async () => {
    setup();
    await openCard();
    type(t.fields.description, 'мій опис');
    expect(whyOf(readButton())).toBe(t.readHint);
    fireEvent.click(readButton());
    expect(screen.queryByRole('dialog')).toBeNull();
    await readFilled();
    expect(readCalls()).toHaveLength(1);
    expect(calls.some((c) => c.startsWith('PUT'))).toBe(false);
    expect(input(t.type).value).toBe('invoice');
    expect(input(t.fields.description).value).toBe('мій опис');
    // 20 % printed without «Без ПДВ»: one sum with ПДВ, one mark.
    expect(screen.getByLabelText(t.withVat)).toBeChecked();
    expect(plain(t.amount.total)).toBe('12000,00');
    expect(screen.getByText(/^Без ПДВ:/).textContent).toBe(t.split(input(t.amount.total).value.replace('12', '10'), input(t.amount.total).value.replace('12', '2')));
    expect(screen.getAllByText(t.fromModel)).toHaveLength(6);
    described(t.type);
    described(t.fields.number);
    described(t.amount.total);
    expect(input(t.fields.description)).not.toHaveAccessibleDescription();
    expect(confirmButton()).toBeDisabled();
    expect(screen.queryByText(t.offer)).toBeNull();

    type(t.fields.number, '209');
    expect(input(t.fields.number)).not.toHaveAccessibleDescription();
    type(t.fields.number, '208');
    described(t.fields.number);

    click(t.save);
    await waitFor(() => expect(bodies).toHaveLength(1));
    expect(bodies[0]).toEqual({
      card_revision: 0,
      reading_id: reading().id,
      kind: 'invoice',
      number: '208',
      document_date: '2027-02-01',
      counterparty: 'ПП «Модель»', counterparty_code: null,
      subject: 'Ремонт даху',
      due_text: null,
      description: 'мій опис',
      net_kopiyky: 1000000,
      vat_kopiyky: 200000,
      total_kopiyky: 1200000,
    });
  });

  it('asks first when something is filled; closing sends nothing; «Замінити всі» replaces what was found (AC-71)', async () => {
    setup({ card: card() });
    await openCard();
    fireEvent.click(readButton());
    const dialog = screen.getByRole('dialog', { name: t.replaceTitle });
    expect(dialog).toHaveAccessibleDescription(`${t.replaceSends} ${t.replaceText}`);
    fireEvent.click(within(dialog).getByRole('button', { name: uk.confirmDelete.cancel }));
    expect(screen.queryByRole('dialog')).toBeNull();
    expect(readCalls()).toHaveLength(0);

    fireEvent.click(readButton());
    click(t.replaceAll);
    await readFilled();
    expect(input(t.fields.counterparty).value).toBe('ПП «Модель»');
    expect(plain(t.amount.total)).toBe('12000,00');
    click(t.save);
    await waitFor(() => expect(bodies[0]).toMatchObject({ card_revision: 2, reading_id: reading().id, total_kopiyky: 1200000 }));
  });

  it('«Лише порожні» changes no filled field, and an unchanged confirmed sum stays confirmed (AC-71)', async () => {
    const at = '2027-01-10T12:05:00Z';
    const confirmed = card({ number: null, net: amount(4275000, at), vat: amount(855000, at), total: amount(5130000, at), amounts_state: 'confirmed' });
    setup({ card: confirmed });
    writeAnswer = () => json(200, document(v2, { reading_available: true, card: { ...confirmed, revision: 3, number: '208', reading_id: reading().id }, card_reading: reading() }));
    await openCard();
    fireEvent.click(readButton());
    click(t.onlyEmpty);
    await readFilled();
    expect(input(t.fields.counterparty).value).toBe('ТОВ «Приклад-Сервіс»');
    expect(plain(t.amount.total)).toBe('51300,00');
    described(t.fields.number);
    click(t.save);
    // Retried: the form is drawn once more when the answer reaches the cache.
    await waitFor(() => expect(screen.getByText(`${t.confirmed(formatDateTime(at))} · Тестова Особа`)).toBeInTheDocument());
    expect(bodies[0]).toMatchObject({ number: '208', total_kopiyky: 5130000, reading_id: reading().id });
  });

  it('marks a saved card by card_reading, also after a newer unsaved reading (AC-72)', async () => {
    const own = reading({ id: '00000000-0000-7000-8000-000000000e00', number: '14' });
    setup({ card: card({ reading_id: own.id }), card_reading: own, reading: reading() });
    await openCard();
    described(t.fields.number);
    expect(input(t.fields.counterparty)).not.toHaveAccessibleDescription();
    type(t.fields.number, '15');
    expect(input(t.fields.number)).not.toHaveAccessibleDescription();
    click(t.save);
    await waitFor(() => expect(bodies[0]).toMatchObject({ reading_id: own.id }));
  });

  it.each(['several_totals', 'other_currency', 'unreadable'] as const)('keeps the sums and says why: %s (AC-73)', async (issue) => {
    setup({ card: card() });
    readAnswer = () => answerWith(reading({ amounts_issue: issue, vat_kopiyky: null, total_kopiyky: null }));
    await openCard();
    fireEvent.click(readButton());
    click(t.replaceAll);
    await readFilled();
    expect(plain(t.amount.total)).toBe('51300,00');
    // Above the sums it speaks of.
    expect(screen.getByText(t.amountsIssue[issue]).compareDocumentPosition(input(t.amount.total))).toBe(Node.DOCUMENT_POSITION_FOLLOWING);
  });

  it('opens other printed sums in «Ввести вручну» as printed (AC-73)', async () => {
    setup();
    readAnswer = () => answerWith(reading({ vat_kopiyky: 70000, total_kopiyky: 1070000 }));
    await openCard();
    fireEvent.click(readButton());
    await readFilled();
    expect(screen.queryByLabelText(t.withVat)).toBeNull();
    expect(input(t.amount.net).value).toBe('');
    expect(plain(t.amount.vat)).toBe('700,00');
    expect(plain(t.amount.total)).toBe('10700,00');
  });

  it('says that the model found nothing new, and still says why there are no sums', async () => {
    setup({ card: card() });
    readAnswer = () =>
      answerWith(reading({ kind: null, number: '14', document_date: null, counterparty: null, counterparty_code: null, subject: null, vat_kopiyky: null, total_kopiyky: null, amounts_issue: 'unreadable' }));
    await openCard();
    fireEvent.click(readButton());
    click(t.replaceAll);
    expect(await screen.findByText(t.noNews)).toHaveAttribute('role', 'status');
    expect(screen.getByText(t.amountsIssue.unreadable)).toBeInTheDocument();
    expect(screen.queryByText(t.offer)).toBeNull();
  });

  it('locks the form while reading, also a form opened again (AC-75)', async () => {
    setup();
    let release: () => void = () => {};
    readAnswer = () => new Promise((resolve) => (release = () => resolve(answerWith(reading()))));
    const router = await openCard();
    fireEvent.click(readButton());
    const locked = async () => {
      const button = await screen.findByRole('button', { name: t.readingNow });
      expect(button).toBeDisabled();
      expect(screen.getByRole('status')).toHaveTextContent(t.readingStatus);
      // The wait is said in the words of the proposal's.
      expect(screen.getByRole('status')).toHaveTextContent('це може тривати до хвилини');
      // And on screen: «Читаємо…» alone looks stuck for half a minute.
      expect(screen.getByRole('status')).not.toHaveClass('sr-only');
      for (const label of [t.type, t.fields.document_date, t.fields.number, t.fields.description, t.amount.total]) expect(input(label)).toBeDisabled();
      expect(screen.getByRole('button', { name: t.save })).toBeDisabled();
      expect(confirmButton()).toBeDisabled();
      expect(screen.getByRole('button', { name: t.uploadVersion })).toBeDisabled();
    };
    await locked();
    await act(() => router.navigate({ to: '/o/$associationId/documents', params: { associationId: association } }));
    await act(() => router.navigate({ to: '/o/$associationId/documents/$documentId', params: { associationId: association, documentId: v2 } }));
    await locked();
    await act(async () => release());
    // The answer came to a form that did not press: it is offered.
    expect(await screen.findByText(t.offer)).toBeInTheDocument();
    expect(input(t.fields.number).value).toBe('');
    expect(input(t.fields.number)).toBeEnabled();
    expect(readCalls()).toHaveLength(1);
  });

  it('never fills another version with a late answer', async () => {
    setup({ versions: [v1, v2].map((id) => ({ id, previous_version_id: null, created_at: '2027-01-10T09:10:00Z' })) });
    documents[v1] = document(v1, { card: emptyCard, superseded: true });
    let release: () => void = () => {};
    readAnswer = () => new Promise((resolve) => (release = () => resolve(answerWith(reading()))));
    const router = await openCard(v1);
    const go = (documentId: string) => act(() => router.navigate({ to: '/o/$associationId/documents/$documentId', params: { associationId: association, documentId } }));
    await go(v2);
    fireEvent.click(await screen.findByRole('button', { name: t.read }));
    await go(v1);
    await act(async () => release());
    await waitFor(() => expect(queryClient.isMutating()).toBe(0));
    expect(input(t.fields.number).value).toBe('');
  });

  it('refuses the save over a card changed meanwhile and keeps what is on screen (AC-51)', async () => {
    setup({ card: card() });
    readAnswer = () => {
      documents[v2] = { ...documents[v2]!, card: card({ revision: 3, number: '99' }) };
      return answerWith(reading({ due_text: null }));
    };
    writeAnswer = () => problem(409, 'governance.document_card_conflict');
    await openCard();
    fireEvent.click(readButton());
    click(t.onlyEmpty);
    await screen.findByText(t.noNews);
    expect(input(t.fields.number).value).toBe('14');
    click(t.save);
    expect(await screen.findByRole('alert')).toHaveTextContent(t.refusal['governance.document_card_conflict']!);
    expect(bodies[0]).toMatchObject({ card_revision: 2, number: '14' });
    expect(input(t.fields.number).value).toBe('14');
  });

  it('offers a reading that was never saved without a new request (AC-76)', async () => {
    setup({ reading: reading() });
    await openCard();
    expect(screen.getByText(t.offer).closest('[role]')).toHaveAttribute('role', 'status');
    click(t.offerShow);
    await readFilled();
    described(t.fields.number);
    expect(screen.queryByText(t.offer)).toBeNull();
    expect(readCalls()).toHaveLength(0);
    click(t.save);
    await waitFor(() => expect(bodies[0]).toMatchObject({ reading_id: reading().id, number: '208' }));
  });

  it('asks replace or only empty for an offer over a filled card, without the Google words', async () => {
    setup({ card: card(), reading: reading() });
    await openCard();
    click(t.offerShow);
    expect(screen.getByRole('dialog')).toHaveAccessibleDescription(t.replaceText);
    click(t.onlyEmpty);
    expect(input(t.fields.number).value).toBe('14');
    expect(screen.queryByText(t.offer)).toBeNull();
    expect(readCalls()).toHaveLength(0);
  });

  it.each([
    ['a saved or confirmed card', { reading: reading({ unsaved: false }) }],
    ['a replaced version', { reading: reading(), superseded: true }],
    ['only a reason about the sums', { reading: reading({ kind: null, number: null, document_date: null, counterparty: null, counterparty_code: null, subject: null, vat_kopiyky: null, total_kopiyky: null, amounts_issue: 'unreadable' }) }],
  ])('offers nothing for %s', async (_, over) => {
    setup(over);
    await openCard();
    expect(screen.queryByText(t.offer)).toBeNull();
    expect(readButton()).toBeInTheDocument();
  });

  it.each([
    ['reading is off', { reading_available: false }, t.readOff],
    ['the version is replaced', { superseded: true }, t.replaced],
  ])('is off with the reason when %s (AC-74)', async (_, over, why) => {
    setup(over);
    await openCard();
    expect(readButton()).toBeDisabled();
    expect(whyOf(readButton())).toBe(why);
  });

  it('leaves manual entry working with reading off', async () => {
    setup({ reading_available: false });
    await openCard();
    type(t.fields.number, '5');
    click(t.save);
    await waitFor(() => expect(bodies[0]).toMatchObject({ number: '5', reading_id: null }));
  });

  it.each([
    [409, 'governance.reading_in_progress', t.refusal['governance.reading_in_progress']!],
    [409, 'governance.document_superseded', t.refusal['governance.document_superseded']!],
    [409, 'governance.drive_not_connected', uk.storage.notConnected],
    [422, 'governance.document_unreadable', t.refusal['governance.document_unreadable']!],
    [429, 'governance.reading_limit_reached', t.refusal['governance.reading_limit_reached']!],
    [503, 'governance.reading_unavailable', t.refusal['governance.reading_unavailable']!],
    [503, 'governance.reading_timeout', 'Модель не встигла відповісти, нічого не змінено. Натисніть ще раз або заповніть картку вручну.'],
    [503, 'governance.reading_refused', t.refusal['governance.reading_refused']!],
    [503, 'governance.storage_unavailable', t.refusal['governance.storage_unavailable']!],
    [404, 'governance.not_found', t.notFound],
    [500, undefined, t.readFailed],
  ] as const)('says what happened on %i %s and keeps what was typed (AC-74, AC-75)', async (status, code, text) => {
    setup();
    readAnswer = () => problem(status, code);
    await openCard();
    type(t.fields.description, 'мій опис');
    type(t.fields.number, '5');
    fireEvent.click(readButton());
    click(t.replaceAll);
    expect(await screen.findByRole('alert')).toHaveTextContent(text);
    expect(screen.queryByText('server text')).toBeNull();
    expect(input(t.fields.number).value).toBe('5');
    expect(input(t.fields.description).value).toBe('мій опис');
    expect(screen.getByRole('button', { name: t.save })).toBeEnabled();
    if (code === 'governance.document_superseded') expect(screen.getByRole('button', { name: t.loadCurrent })).toBeInTheDocument();
  });

  it('reads the card again when the answer is lost, so that a stored reading is offered', async () => {
    setup();
    readAnswer = () => {
      documents[v2] = { ...documents[v2]!, reading: reading() };
      return Promise.reject(new TypeError('Failed to fetch'));
    };
    await openCard();
    fireEvent.click(readButton());
    expect(await screen.findByText(t.offer)).toBeInTheDocument();
    expect(screen.getByText(t.readFailed)).toBeInTheDocument();
  });
});

describe('a file with several documents (AC-78–AC-81)', () => {
  const s = t.parts;
  const n1 = '00000000-0000-7000-8000-000000000d11';
  const n2 = '00000000-0000-7000-8000-000000000d12';
  const part = (first: number, last: number, over: Partial<DocumentReadingPart> = {}): DocumentReadingPart => ({
    first_page: first,
    last_page: last,
    kind: 'invoice',
    number: '208',
    document_date: '2027-02-01',
    counterparty: 'ТОВ «Приклад-Дах»', counterparty_code: null,
    subject: 'Ремонт даху',
    due_text: null,
    net_kopiyky: null,
    vat_kopiyky: null,
    total_kopiyky: 1200000,
    amounts_issue: null,
    ...over,
  });
  const several = (over: Partial<DocumentReading> = {}) =>
    reading({
      id: '00000000-0000-7000-8000-000000000e22',
      kind: null,
      number: null,
      document_date: null,
      counterparty: null, counterparty_code: null,
      subject: null,
      vat_kopiyky: null,
      total_kopiyky: null,
      page_count: 3,
      parts: [part(1, 1), part(2, 3, { kind: 'estimate', number: null, counterparty: null, counterparty_code: null, total_kopiyky: null })],
      ...over,
    });
  const setup = (over: Partial<LibraryDocumentDetail> = {}) => {
    documents = { [v2]: document(v2, { card: emptyCard, reading_available: true, reading: several(), ...over }) };
  };
  const created = (id: string, over: Partial<DocumentReading> = {}) =>
    document(id, { card: emptyCard, reading_available: true, reading: reading({ id: id.replace('000d', '000e'), ...over }) });
  const splitsTo = (first = created(n1), second = created(n2, { kind: 'estimate', number: '7' })) => {
    writeAnswer = () => {
      documents = { [n1]: first, [n2]: second };
      return json(201, { items: [first, second] });
    };
  };
  const page = (n: number, label: string) => screen.getByLabelText(`${s.document(n)}, ${label}`) as HTMLInputElement;
  const move = (n: number, label: string, value: string) => fireEvent.change(page(n, label), { target: { value } });
  const splitButton = () => screen.getByRole('button', { name: s.split }) as HTMLButtonElement;
  const offer = () => screen.getByRole('region', { name: s.title(2) });

  it('names every document and leaves the form alone (AC-78)', async () => {
    setup({ reading: null });
    readAnswer = () => answerWith(several());
    await openCard();
    type(t.fields.number, '5');
    click(t.read);
    click(t.replaceAll);
    await screen.findByRole('region', { name: s.title(2) });
    const text = offer().textContent!.replace(/\s/g, ' ');
    expect(text).toContain('1. Рахунок № 208Сума до сплати 12 000,00 грн · ТОВ «Приклад-Дах»');
    expect(text).toContain(`2. Кошторис ${s.noNumber}${s.noSum} · ${s.noCounterparty}`);
    expect([page(1, s.from), page(1, s.to), page(2, s.from), page(2, s.to)].map((i) => i.value)).toEqual(['1', '1', '2', '3']);
    expect(input(t.fields.number).value).toBe('5');
    expect(input(t.type).value).toBe('');
    expect(screen.queryByText(t.noNews)).toBeNull();
    expect(screen.queryByText(t.offer)).toBeNull();
    expect(screen.queryByText(t.fromModel)).toBeNull();
    expect(screen.getByRole('status')).toHaveTextContent(s.title(2));
    expect(offer().textContent).toContain(s.cardGoes);
    click(t.save);
    await waitFor(() => expect(bodies[0]).toMatchObject({ number: '5', reading_id: null }));
  });

  it('says in a self-hosted installation that the history keeps the original', async () => {
    hosted = false;
    setup();
    await openCard();
    await waitFor(() => expect(offer()).toHaveTextContent(t.historyKeeps));
  });

  it('marks both page numbers of every part, with one note', async () => {
    setup();
    await openCard();
    expect(markedIn(offer())).toEqual([1, 2].flatMap((n) => [s.from, s.to].map((label) => `${s.document(n)}, ${label}`)));
    expect(starsIn(offer())).toBe(4);
    expect(within(offer()).getAllByText(uk.requiredNote)).toHaveLength(1);
  });

  it('stays after a saved card, and closes and opens again without a request', async () => {
    setup({ card: card(), reading: several({ unsaved: false }) });
    await openCard();
    move(1, s.to, '2');
    const before = calls.length;
    click(s.close);
    expect(screen.queryByRole('button', { name: s.split })).toBeNull();
    click(s.show);
    expect(page(1, s.to).value).toBe('2');
    expect(calls).toHaveLength(before);
    await refetchCard();
    expect(page(1, s.to).value).toBe('2');
  });

  it('is not offered on a replaced version', async () => {
    setup({ superseded: true });
    await openCard();
    expect(screen.queryByRole('region', { name: s.title(2) })).toBeNull();
  });

  it('blocks a missing page and an impossible range with the reason, allows overlap and says what a moved border means', async () => {
    setup();
    await openCard();
    expect(offer().textContent).not.toContain(s.cardGoes);
    expect(screen.queryByText(s.moved)).toBeNull();
    move(2, s.from, '3');
    expect(screen.getByText(s.missingPages('2'))).toBeInTheDocument();
    expect(splitButton()).toBeDisabled();
    expect(whyOf(splitButton())).toBe(s.missingPages('2'));
    expect(page(2, s.from)).toHaveAccessibleDescription(`${s.moved} ${s.missingPages('2')}`);
    for (const bad of ['4', '0', '', '1.5']) {
      move(2, s.from, bad);
      expect(page(2, s.from)).toBeInvalid();
      expect(page(2, s.from)).toHaveAccessibleDescription(`${s.wrongRange(3)} ${s.moved}`);
      expect(whyOf(splitButton())).toBe(s.fixRanges);
      expect(splitButton()).toBeDisabled();
    }
    move(2, s.from, '1');
    expect(splitButton()).toBeEnabled();
    expect(screen.getByText(s.moved)).toBeInTheDocument();
  });

  it.each([
    ['a file that cannot be cut', { reading: several({ page_count: null }) }, s.cannotCut],
    ['a document with versions', { versions: [v1, v2].map((id) => ({ id, previous_version_id: null, created_at: '2027-01-10T09:10:00Z' })) }, s.hasVersions],
  ])('names the documents of %s without offering to split', async (_, over, why) => {
    setup(over);
    await openCard();
    expect(offer().textContent).toContain(why);
    expect(offer().textContent).toContain('Рахунок № 208');
    expect(offer().textContent).toContain(s.pages(2, 3));
    expect(screen.queryByRole('button', { name: s.split })).toBeNull();
    expect(screen.queryByLabelText(`${s.document(1)}, ${s.from}`)).toBeNull();
    expect(starsIn(offer())).toBe(0);
    expect(within(offer()).queryByText(uk.requiredNote)).toBeNull();
  });

  it('splits and opens one window with every new document, without reading the original again (AC-79, AC-82)', async () => {
    setup({ card: card() });
    splitsTo();
    const router = open(`${cardPath(v2)}?protocol=${v1}`);
    await screen.findByRole('button', { name: s.split });
    type(t.fields.number, '5');
    move(2, s.from, '1');
    click(s.split);
    await waitFor(() => expect(router.state.location.pathname).toBe(`${listPath}/split`));
    expect(router.state.location.search).toEqual({ ids: `${n1},${n2}`, protocol: v1 });
    expect(calls).toContain(`POST ${getSplitDocumentUrl(association, v2)}`);
    expect(bodies[0]).toEqual({ reading_id: several().id, card_revision: 2, parts: [{ first_page: 1, last_page: 1 }, { first_page: 1, last_page: 3 }] });
    expect(await screen.findByRole('region', { name: 'Рахунок № 208' })).toBeInTheDocument();
    expect(screen.getByRole('region', { name: 'Кошторис № 7' })).toBeInTheDocument();
    expect(calls.filter((c) => c === `GET ${getGetDocumentUrl(association, v2)}`)).toHaveLength(1);
    expect(bodies).toHaveLength(1);
    expect(screen.queryByRole('dialog')).toBeNull();
  });

  it('offers a document found without values among the others and opens it as an empty card to read', async () => {
    const nothing = { kind: null, number: null, document_date: null, counterparty: null, counterparty_code: null, subject: null, vat_kopiyky: null, total_kopiyky: null };
    setup({ reading: several({ parts: [part(1, 1), part(2, 2, { kind: 'estimate', number: '7' }), part(3, 3, nothing)] }) });
    const n3 = '00000000-0000-7000-8000-000000000d13';
    const [first, second, third] = [created(n1), created(n2, { kind: 'estimate', number: '7' }), created(n3, nothing)];
    writeAnswer = () => {
      documents = { [n1]: first, [n2]: second, [n3]: third };
      return json(201, { items: [first, second, third] });
    };
    open(cardPath(v2));
    const found = await screen.findByRole('region', { name: s.title(3) });
    expect(found.textContent).toContain(`3. ${s.noKind} ${s.noNumber}${s.noSum} · ${s.noCounterparty}`);
    click(s.split);
    const empty = await screen.findByRole('region', { name: third.file.original_name });
    expect(within(empty).getByRole('button', { name: t.read })).toBeInTheDocument();
    expect((within(empty).getByLabelText(t.fields.number) as HTMLInputElement).value).toBe('');
  });

  it('keeps the marks of a model on a saved card for a ревізор', async () => {
    position = 'auditor';
    documents = { [v2]: document(v2, { card: card({ number: '208' }), card_reading: reading(), reading_available: true }) };
    open(cardPath(v2));
    await screen.findByLabelText(t.fields.number);
    expect(input(t.fields.number)).toHaveAccessibleDescription(t.fromModel);
  });

  it('words a split refused to someone who became a reader', async () => {
    setup();
    await openCard();
    writeAnswer = () => problem(403, 'identity.board_only');
    click(s.split);
    expect(await screen.findByText(uk.association.boardOnly)).toBeInTheDocument();
  });

  it('locks the form, reading and upload while splitting', async () => {
    setup();
    vi.stubGlobal('fetch', vi.fn((url: RequestInfo | URL, init?: RequestInit) => (init?.method === 'POST' ? new Promise(() => {}) : fakeApi(url, init))));
    await openCard();
    click(s.split);
    expect(await screen.findByRole('button', { name: s.splitting })).toBeDisabled();
    expect(input(t.fields.number)).toBeDisabled();
    expect(page(1, s.from)).toBeDisabled();
    for (const name of [t.save, t.read, t.uploadVersion]) expect(screen.getByRole('button', { name })).toBeDisabled();
  });

  it.each([
    [409, 'governance.storage_moving', undefined, uk.storage.moving, false],
    [409, 'governance.document_not_splittable', undefined, s.refusal['governance.document_not_splittable']!, false],
    [409, 'governance.document_superseded', undefined, s.refusal['governance.document_superseded']!, true],
    [409, 'governance.document_in_text', undefined, s.refusal['governance.document_in_text']!, false],
    [409, 'governance.document_in_use', undefined, s.refusal['governance.document_in_use']!, false],
    [409, 'governance.document_card_conflict', undefined, s.refusal['governance.document_card_conflict']!, true],
    [409, 'governance.drive_not_connected', undefined, uk.storage.notConnected, false],
    [422, 'governance.document_unreadable', undefined, s.refusal['governance.document_unreadable']!, false],
    [422, undefined, '/parts', s.badPages, false],
    [422, undefined, '/reading_id', s.newerReading, true],
    [503, 'governance.storage_unavailable', undefined, s.refusal['governance.storage_unavailable']!, false],
    [404, 'governance.not_found', undefined, t.notFound, false],
    [500, undefined, undefined, s.failed, false],
    [0, undefined, undefined, s.failed, false],
  ] as const)('says what happened on %i %s %s and keeps what was typed', async (status, code, pointer, text, loads) => {
    setup();
    writeAnswer = () => {
      if (!status) throw new TypeError('Failed to fetch');
      return problem(status, code, pointer ? [{ pointer, detail: 'server text' }] : undefined);
    };
    await openCard();
    type(t.fields.number, '5');
    move(1, s.to, '2');
    click(s.split);
    expect(await screen.findByRole('alert')).toHaveTextContent(text);
    expect(screen.queryByText('server text')).toBeNull();
    expect(input(t.fields.number).value).toBe('5');
    expect(page(1, s.to).value).toBe('2');
    expect(splitButton()).toBeEnabled();
    expect(!!screen.queryByRole('button', { name: t.loadCurrent })).toBe(loads);
    const reread = () => expect(calls.filter((c) => c === `GET ${getGetDocumentUrl(association, v2)}`)).toHaveLength(2);
    if (status === 0 || status === 500) await waitFor(reread);
  });
});

describe('«ЄДРПОУ контрагента» (AC-96)', () => {
  const code = () => input(t.fields.counterparty_code);

  it('saves eight digits, and nothing for an empty field', async () => {
    await openCard();
    expect(code().value).toBe('12345678');
    type(t.fields.counterparty_code, ' 00000000 ');
    click(t.save);
    await waitFor(() => expect(bodies[0]).toMatchObject({ counterparty_code: '00000000' }));
    cleanup();
    documents = { [v2]: document(v2, { card: card({ counterparty_code: null }) }) };
    await openCard();
    type(t.fields.number, '15');
    click(t.save);
    await waitFor(() => expect(bodies[1]).toMatchObject({ counterparty_code: null }));
  });

  it.each([
    ['1234567', t.fieldErrors.counterparty_code!],
    ['123456789', t.fieldErrors.counterparty_code!],
    ['1234abcd', t.fieldErrors.counterparty_code!],
    ['1234567890', t.taxNumber],
  ])('refuses %s before anything is sent', async (value, words) => {
    await openCard();
    type(t.fields.counterparty_code, value);
    click(t.save);
    expect(code()).toHaveAccessibleDescription(words);
    expect(code()).toHaveAttribute('aria-invalid', 'true');
    expect(bodies).toEqual([]);
  });

  it('shows the server’s refusal at the field', async () => {
    writeAnswer = () => problem(422, undefined, [{ pointer: '/counterparty_code', detail: 'server text' }]);
    await openCard();
    type(t.fields.counterparty_code, '00000000');
    click(t.save);
    await waitFor(() => expect(code()).toHaveAccessibleDescription(t.fieldErrors.counterparty_code!));
    expect(screen.queryByText('server text')).toBeNull();
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it('is filled by a reading and marked as the model’s', async () => {
    documents = { [v2]: document(v2, { card: emptyCard, reading_available: true }) };
    readAnswer = () => answerWith(reading({ counterparty_code: '00000000' }));
    await openCard();
    click(t.read);
    await waitFor(() => expect(code().value).toBe('00000000'));
    expect(code()).toHaveAccessibleDescription(t.fromModel);
  });
});
