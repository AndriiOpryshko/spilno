import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRootRoute, createRoute, createRouter, RouterProvider } from '@tanstack/react-router';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { getDownloadFileUrl } from '@/api/gen/endpoints/governance/governance';
import { uk } from '@/i18n/uk';
import { membershipsOf } from '@/test/memberships';

import { DecisionTemplates } from './decision-templates';
import { FromExample } from './from-example';
import { ProtocolLayouts } from './protocol-layouts';

const id = '00000000-0000-7000-8000-000000000001';
const base = `/api/governance/associations/${id}`;
const t = uk.fromExample;
const names = uk.protocolPage.proposal.part;

const json = (status: number, body: unknown) =>
  new Response(status === 204 ? null : JSON.stringify(body), { status, headers: { 'Content-Type': status >= 400 ? 'application/problem+json' : 'application/json' } });
const problem = (status: number, code?: string, errors: [string, string][] = []) =>
  json(status, { status, code, detail: 'SERVER DETAIL', errors: errors.map(([pointer, detail]) => ({ pointer, detail })) });

const reading = {
  recognised: true,
  whole_text: 'увесь {сума_рахунка}',
  layout: 'Вигляд {назва_осбб}',
  questions: [{ name: 'Про дах', report: 'Рахунок на {сума_рахунка}.', motion: 'Оплатити.', decision: 'Оплатити {сума_рахунка} для {особа}.' }],
  facts: [
    { variable: '{сума_рахунка}', text: '7 320,00 грн' },
    { variable: '{особа}', text: 'Тестенко Т.Т.' },
  ],
};
const composed = {
  layout: 'Вигляд {назва_осбб}',
  questions: [
    { name: 'Про дах', report: null, motion: 'Оплатити.', decision: 'Оплатити 7 777,00 грн.' },
    { name: 'Про замок', report: null, motion: null, decision: 'Замінити замок.' },
  ],
  new_facts: ['7 777,00 грн'],
};
const file = (id: string) => ({ id, original_name: 'старий.docx', media_type: 'application/pdf', size_bytes: 10, sha256: 'a'.repeat(64), uploaded_by_member_id: null, created_at: '2026-12-01T00:00:00Z' });

type Sent = { path: string; method: string; body: unknown };
let sent: Sent[];
let answers: Record<string, (body: unknown, n: number) => Response>;
let position: 'head' | 'auditor';
let templates: unknown[];
let composing: boolean;
let layouts: unknown[];
const calls = (suffix: string) => sent.filter((s) => s.path.endsWith(suffix));

function fakeApi(input: RequestInfo | URL, init?: RequestInit) {
  const path = new URL(String(input), 'http://localhost').pathname;
  const method = init?.method ?? 'GET';
  if (path.endsWith('/identity/memberships')) return Promise.resolve(json(200, membershipsOf(id, position)));
  if (path.endsWith('/identity/session')) return Promise.resolve(json(200, { account_id: 'a', email: 'user-1@example.test', is_operator: false, hosted: false }));
  if (path.endsWith('/sample-previews')) return Promise.resolve(new Response('pages', { status: 200, headers: { 'Content-Type': 'application/pdf' } }));
  if (method === 'GET') {
    if (path === `${base}/decision-templates`) return Promise.resolve(json(200, { items: templates, composing_available: composing }));
    if (path === `${base}/protocol-layouts`) return Promise.resolve(json(200, { items: layouts, standard_body: 'стандарт' }));
    return Promise.resolve(json(404, {}));
  }
  const body = init?.body instanceof FormData ? init.body : init?.body ? JSON.parse(String(init.body)) : undefined;
  sent.push({ path: path.slice(base.length), method, body });
  const answer = answers[path.slice(base.length)];
  return Promise.resolve(answer ? answer(body, calls(path.slice(base.length)).length) : json(404, {}));
}

// pdfjs is faked: a «PDF» is either the pieces of its pages as JSON, or the words of a preview.
vi.mock('pdfjs-dist/legacy/build/pdf.mjs', () => ({
  GlobalWorkerOptions: {},
  getDocument: ({ data }: { data: ArrayBuffer }) => {
    const raw = new TextDecoder().decode(data);
    const pages = raw.startsWith('[') ? (JSON.parse(raw) as [string, number][][]) : [[[raw, 100]] as [string, number][]];
    const page = (n: number) => ({
      getViewport: ({ scale }: { scale: number }) => ({ width: 600 * scale, height: 800 * scale }),
      render: () => ({ promise: Promise.resolve() }),
      getTextContent: () => Promise.resolve({ items: pages[n - 1]!.map(([str, y]) => ({ str, transform: [1, 0, 0, 1, 50, y], width: 100, height: 10 })) }),
    });
    return { promise: Promise.resolve({ numPages: pages.length, getPage: (n: number) => Promise.resolve(page(n)) }), destroy: () => Promise.resolve() };
  },
}));

function open(element: () => React.ReactNode = () => <FromExample associationId={id} onClose={() => {}} />) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  const root = createRootRoute();
  const page = (path: string, component: () => React.ReactNode) => createRoute({ getParentRoute: () => root, path, component });
  const router = createRouter({
    routeTree: root.addChildren([page('/', element), page('/other', () => null), page('/o/$associationId/roster', () => null)]),
    history: createMemoryHistory({ initialEntries: ['/'] }),
  });
  render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
  return router;
}

const press = (name: string) => fireEvent.click(screen.getByRole('button', { name }));
const type = (element: HTMLElement, value: string) => fireEvent.change(element, { target: { value } });
const value = (element: HTMLElement) => (element as HTMLTextAreaElement).value;
const question = (n: number) => within(screen.getByRole('group', { name: t.question(n) }));

async function choose(name: string, content: string, type_: string, size?: number) {
  const chosen = new File([content], name, { type: type_ });
  if (size) Object.defineProperty(chosen, 'size', { value: size });
  fireEvent.change(await screen.findByLabelText(t.file), { target: { files: [chosen] } });
  press(t.read);
  return chosen;
}
const docxType = 'application/vnd.openxmlformats-officedocument.wordprocessingml.document';
async function chooseDocx() {
  const chosen = await choose('старий.docx', 'docx', docxType);
  await screen.findByRole('button', { name: t.compose });
  return chosen;
}
async function toAnswer() {
  await chooseDocx();
  press(t.compose);
  await screen.findByRole('button', { name: t.save });
}

beforeEach(() => {
  sent = [];
  position = 'head';
  templates = [];
  composing = true;
  layouts = [];
  answers = {
    '/example-readings': () => json(200, reading),
    '/sample-compositions': () => json(200, composed),
    '/scan-compositions': () => json(200, composed),
    '/decision-templates': (_, n) => json(201, { id: `t${n}` }),
    '/protocol-layouts': () => json(201, { id: 'l1' }),
    '/example-files': () => json(201, file('f1')),
  };
  vi.stubGlobal('fetch', vi.fn(fakeApi));
  vi.stubGlobal(
    'ResizeObserver',
    class {
      constructor(private cb: (e: { contentRect: { width: number } }[]) => void) {}
      observe() {
        this.cb([{ contentRect: { width: 600 } }]);
      }
      disconnect() {}
    },
  );
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe('the ways in', () => {
  it('sends a .docx as a file and shows its texts with the facts, nothing to the model', async () => {
    open();
    await chooseDocx();
    expect((calls('/example-readings')[0]!.body as FormData).get('file')).toBeInstanceOf(File);
    expect(value(question(1).getByLabelText(names.decision))).toBe('Оплатити {сума_рахунка} для {особа}.');
    expect(screen.getByText(t.notSent)).toBeInTheDocument();
    expect(sent.map((s) => s.path)).toEqual(['/example-readings']);
  });

  it('takes the text out of a PDF line by line and sends it as text', async () => {
    open();
    await choose('a.pdf', JSON.stringify([[['Слухали про дах будинку', 700], ['Вирішили оплатити рахунок', 686]]]), 'application/pdf');
    await screen.findByRole('button', { name: t.compose });
    const body = calls('/example-readings')[0]!.body as FormData;
    expect(body.get('text')).toBe('Слухали про дах будинку\nВирішили оплатити рахунок');
    expect(body.has('file')).toBe(false);
  });

  it('sends pasted text', async () => {
    open();
    type(await screen.findByLabelText(t.paste), 'Протокол');
    press(t.readPasted);
    await screen.findByRole('button', { name: t.compose });
    expect((calls('/example-readings')[0]!.body as FormData).get('text')).toBe('Протокол');
    // Pasted text has no original to keep.
    press(t.withoutModel);
    expect(screen.queryByLabelText(t.keep)).not.toBeInTheDocument();
  });

  it.each([
    ['a .doc', 'a.doc', 'application/msword', undefined, t.invalid.old_doc],
    ['another kind', 'a.txt', 'text/plain', undefined, t.kind],
    ['a .docx over 10 MB', 'a.docx', docxType, 11 * 1024 * 1024, t.invalid.too_large],
    ['a PDF over 20 MB', 'a.pdf', 'application/pdf', 21 * 1024 * 1024, t.kind],
  ])('refuses %s with its reason and no request', async (_, name, mime, size, words) => {
    open();
    await choose(name, 'x', mime, size);
    expect(await screen.findByText(words!)).toBeInTheDocument();
    expect(sent).toEqual([]);
  });

  it('refuses a PDF of too many pages', async () => {
    open();
    await choose('a.pdf', JSON.stringify(Array(31).fill([['сторінка', 1]])), 'application/pdf');
    expect(await screen.findByText(t.tooManyPages(30))).toBeInTheDocument();
    expect(sent).toEqual([]);
  });

  it('says our words for a refusal of the reading, not the server’s', async () => {
    answers['/example-readings'] = () => problem(422, 'governance.example_invalid', [['/file', 'not_docx']]);
    open();
    await choose('a.docx', 'x', docxType);
    expect(await screen.findByText(t.invalid.not_docx!)).toBeInTheDocument();
    expect(screen.queryByText('SERVER DETAIL')).not.toBeInTheDocument();
  });
});

describe('the texts before the model', () => {
  it('sends exactly what stands in the fields', async () => {
    open();
    await chooseDocx();
    type(question(1).getByLabelText(names.motion), '  Оплатити  рахунок.\n');
    type(question(1).getByLabelText(names.report), '');
    press(t.compose);
    await screen.findByRole('button', { name: t.save });
    expect(calls('/sample-compositions')[0]!.body).toEqual({
      layout: 'Вигляд {назва_осбб}',
      questions: [{ name: 'Про дах', report: null, motion: '  Оплатити  рахунок.\n', decision: 'Оплатити {сума_рахунка} для {особа}.' }],
    });
  });

  it('puts a fact back everywhere and takes it again', async () => {
    open();
    await chooseDocx();
    press(t.backLabel('{сума_рахунка}'));
    expect(value(question(1).getByLabelText(names.decision))).toBe('Оплатити 7 320,00 грн для {особа}.');
    expect(value(question(1).getByLabelText(names.report))).toBe('Рахунок на 7 320,00 грн.');
    press(t.takeLabel('{сума_рахунка}'));
    expect(value(question(1).getByLabelText(names.report))).toBe('Рахунок на {сума_рахунка}.');
  });

  it('replaces the selected words by a variable and lists it', async () => {
    open();
    await chooseDocx();
    const motion = question(1).getByLabelText<HTMLTextAreaElement>(names.motion);
    type(screen.getByLabelText(t.variable), 'роботи');
    press(t.replace);
    expect(screen.getByText(t.noSelection)).toBeInTheDocument();
    fireEvent.focus(motion);
    motion.setSelectionRange(0, 'Оплатити'.length);
    press(t.replace);
    expect(motion.value).toBe('{роботи}.');
    press(t.backLabel('{роботи}'));
    expect(motion.value).toBe('Оплатити.');
  });

  it('shows the whole text to be divided by hand when the parts are not recognised', async () => {
    answers['/example-readings'] = () => json(200, { recognised: false, whole_text: 'Увесь {особа}', layout: null, questions: [], facts: [] });
    open();
    await chooseDocx();
    expect(value(screen.getByLabelText(t.whole))).toBe('Увесь {особа}');
    press(t.compose);
    expect(screen.getByText(t.nothing)).toBeInTheDocument();
    type(question(1).getByLabelText(names.decision), 'Вирішили одне.');
    press(t.addQuestion);
    type(question(2).getByLabelText(t.questionName), 'Друге');
    press(t.compose);
    await screen.findByRole('button', { name: t.save });
    expect(calls('/sample-compositions')[0]!.body).toEqual({
      layout: null,
      questions: [
        { name: '', report: null, motion: null, decision: 'Вирішили одне.' },
        { name: 'Друге', report: null, motion: null, decision: null },
      ],
    });
  });

  it('says beforehand that no model is configured: neither button asks, the text is still saved', async () => {
    composing = false;
    open();
    await choose('скан.jpg', 'x', 'image/jpeg');
    const send = await screen.findByRole('button', { name: t.sendScan });
    await waitFor(() => expect(send).toHaveAccessibleDescription(t.modelOff));
    expect(send).toHaveAttribute('aria-disabled', 'true');
    fireEvent.click(send);
    press(t.otherFile);

    await choose('старий.docx', 'docx', docxType);
    const compose = await screen.findByRole('button', { name: t.compose });
    expect(compose).toHaveAttribute('aria-disabled', 'true');
    expect(compose).toHaveAccessibleDescription(t.modelOff);
    fireEvent.click(compose);
    press(t.withoutModel);
    expect(await screen.findByRole('button', { name: t.save })).toBeEnabled();
    expect([...calls('/sample-compositions'), ...calls('/scan-compositions')]).toEqual([]);
  });

  it('keeps the text when the model is off, says why, and saves without it', async () => {
    answers['/sample-compositions'] = () => problem(503, 'governance.reading_unavailable');
    open();
    await chooseDocx();
    type(question(1).getByLabelText(names.motion), 'Моє.');
    press(t.compose);
    expect(await screen.findByText(t.refusal['governance.reading_unavailable']!)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: t.compose })).toHaveAttribute('aria-disabled', 'true');
    expect(screen.getByRole('button', { name: t.compose })).toHaveAccessibleDescription(t.modelOff);
    press(t.compose);
    expect(calls('/sample-compositions')).toHaveLength(1);
    press(t.withoutModel);
    expect(value(question(1).getByLabelText(names.motion))).toBe('Моє.');
  });

  it.each([
    [429, 'governance.reading_limit_reached'],
    [503, 'governance.reading_timeout'],
    [503, 'governance.reading_refused'],
  ])('keeps the text after %s %s', async (status, code) => {
    answers['/sample-compositions'] = () => problem(status, code);
    open();
    await chooseDocx();
    press(t.compose);
    expect(await screen.findByText(t.refusal[code]!)).toBeInTheDocument();
    expect(value(question(1).getByLabelText(names.motion))).toBe('Оплатити.');
    expect(screen.getByRole('button', { name: t.compose })).not.toHaveAttribute('aria-disabled');
  });

  it('asks before leaving', async () => {
    const router = open();
    await chooseDocx();
    void router.navigate({ to: '/other' as '/' });
    expect(await screen.findByText(uk.protocolPage.leave.title)).toBeInTheDocument();
  });
});

describe('a scan', () => {
  it('goes to Google only by its own press, each time anew', async () => {
    answers['/scan-compositions'] = () => problem(503, 'governance.reading_timeout');
    open();
    const chosen = await choose('скан.jpg', 'x', 'image/jpeg');
    expect(await screen.findByText(t.scanTitle)).toBeInTheDocument();
    expect(sent).toEqual([]);
    press(t.sendScan);
    await screen.findByText(t.refusal['governance.reading_timeout']!);
    const body = calls('/scan-compositions')[0]!.body as FormData;
    expect([body.get('whole_file_confirmed'), (body.get('file') as File).name]).toEqual(['true', chosen.name]);
    press(t.otherFile);
    await choose('інший.png', 'x', 'image/png');
    expect(await screen.findByText(t.scanTitle)).toBeInTheDocument();
    expect(calls('/scan-compositions')).toHaveLength(1);
  });

  it('is the way of a PDF without text, and the facts of its answer are named under their texts', async () => {
    open();
    await choose('скан.pdf', JSON.stringify([[['1', 10]]]), 'application/pdf');
    await screen.findByText(t.scanTitle);
    expect(sent).toEqual([]);
    press(t.sendScan);
    await screen.findByRole('button', { name: t.save });
    expect(screen.getByText(t.newFacts)).toBeInTheDocument();
    expect(question(1).getByText(t.check('7 777,00 грн'))).toBeInTheDocument();
    expect(question(2).queryByText(t.check('7 777,00 грн'))).not.toBeInTheDocument();
  });
});

describe('saving', () => {
  it('saves the ticked ones and keeps the original with their ids', async () => {
    open();
    await toAnswer();
    fireEvent.click(question(2).getByLabelText(t.saveQuestion));
    press(t.save);
    expect(await screen.findByText(t.savedWithOriginal)).toBeInTheDocument();
    expect(calls('/decision-templates').map((c) => c.body)).toEqual([
      { name: 'Про дах', context: '', report: null, motion: 'Оплатити.', decision: 'Оплатити 7 777,00 грн.', share_part: null, share_whole: null, basis_document_id: null, facts_confirmed: false },
    ]);
    expect(calls('/protocol-layouts')[0]!.body).toEqual({ name: t.layoutName, body: 'Вигляд {назва_осбб}', is_default: false, remove_example_file: false, facts_confirmed: false });
    const kept = calls('/example-files')[0]!.body as FormData;
    expect([(kept.get('file') as File).name, kept.getAll('template_ids'), kept.get('layout_id')]).toEqual(['старий.docx', ['t1'], 'l1']);
  });

  it('keeps no original when unticked', async () => {
    open();
    await toAnswer();
    fireEvent.click(screen.getByLabelText(t.keep));
    press(t.save);
    expect(await screen.findByText(t.saved)).toBeInTheDocument();
    expect(calls('/example-files')).toEqual([]);
  });

  it('keeps what was saved, retries the rest and never sends a saved one twice', async () => {
    answers['/decision-templates'] = (_, n) => (n === 2 ? problem(409, 'governance.template_limit_reached') : json(201, { id: `t${n}` }));
    open();
    await toAnswer();
    press(t.save);
    expect(await screen.findByText(t.refusal['governance.template_limit_reached']!)).toBeInTheDocument();
    expect(question(1).getByText(t.isSaved)).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: t.toText })).not.toBeInTheDocument();
    await waitFor(() => expect(screen.getByRole('button', { name: t.save })).toBeEnabled());
    press(t.save);
    expect(await screen.findByText(t.savedWithOriginal)).toBeInTheDocument();
    expect(calls('/decision-templates').map((c) => (c.body as { name: string }).name)).toEqual(['Про дах', 'Про замок', 'Про замок']);
    expect(calls('/protocol-layouts')).toHaveLength(1);
    expect((calls('/example-files')[1]!.body as FormData).getAll('template_ids')).toEqual(['t1', 't3']);
  });

  it('shows all typed facts together and one second press saves them', async () => {
    const facts = (body: unknown) => (body as { facts_confirmed: boolean }).facts_confirmed;
    answers['/decision-templates'] = (body, n) => (facts(body) ? json(201, { id: `t${n}` }) : problem(409, 'governance.sample_facts_unconfirmed', [['/decision', `факт ${n}`]]));
    answers['/protocol-layouts'] = (body) => (facts(body) ? json(201, { id: 'l1' }) : problem(409, 'governance.sample_facts_unconfirmed', [['/body', 'факт вигляду']]));
    open();
    await toAnswer();
    press(t.save);
    const confirm = await screen.findByRole('button', { name: uk.protocolLayouts.facts.confirm });
    for (const fact of ['факт 1', 'факт 2', 'факт вигляду']) expect(screen.getByText(fact)).toBeInTheDocument();
    expect(calls('/example-files')).toEqual([]);
    fireEvent.click(confirm);
    expect(await screen.findByText(t.savedWithOriginal)).toBeInTheDocument();
    expect([...calls('/decision-templates'), ...calls('/protocol-layouts')].map((c) => facts(c.body))).toEqual([false, false, true, true, false, true]);
  });

  it('names every broken rule of the layout and keeps the samples', async () => {
    answers['/protocol-layouts'] = () =>
      problem(422, 'governance.layout_invalid', [
        ['/body', 'missing {підписи}'],
        ['/body', 'missing {вирішили}'],
      ]);
    open();
    await toAnswer();
    press(t.save);
    const rules = uk.protocolLayouts.rules;
    expect(await screen.findByText(`${uk.protocolLayouts.reasons} ${rules.missing!('{підписи}')}; ${rules.missing!('{вирішили}')}`)).toBeInTheDocument();
    expect(calls('/decision-templates')).toHaveLength(2);
  });

  it('sends nothing while a name is too long', async () => {
    open();
    await toAnswer();
    type(question(1).getByLabelText(t.questionName), 'а'.repeat(101));
    press(t.save);
    expect(question(1).getByText(uk.decisionTemplates.fieldErrors.name)).toBeInTheDocument();
    expect(calls('/decision-templates')).toEqual([]);
  });

  it.each([
    [409, 'governance.drive_not_connected', uk.storage.notConnected],
    [503, 'governance.storage_unavailable', t.refusal['governance.storage_unavailable']!],
    [409, 'governance.storage_moving', uk.storage.moving],
  ])('says why the original was not kept (%s) and tries again', async (status, code, words) => {
    answers['/example-files'] = (_, n) => (n === 1 ? problem(status, code) : json(201, file('f1')));
    open();
    await toAnswer();
    press(t.save);
    expect(await screen.findByText(words)).toBeInTheDocument();
    expect(screen.getByText(t.notKept)).toBeInTheDocument();
    await waitFor(() => expect(screen.getByRole('button', { name: t.keepAgain })).toBeEnabled());
    press(t.keepAgain);
    expect(await screen.findByText(t.savedWithOriginal)).toBeInTheDocument();
    expect(calls('/decision-templates')).toHaveLength(2);
  });

  it('goes back to the sent text', async () => {
    open();
    await toAnswer();
    press(t.toText);
    expect(value(question(1).getByLabelText(names.decision))).toBe('Оплатити {сума_рахунка} для {особа}.');
  });
});

describe('in the lists', () => {
  const template = { id: 't1', revision: 3, name: 'Дах', context: '', report: null, motion: null, decision: 'Так.', example_file: file('f9'), share_part: null, share_whole: null, basis_document: null, changed_by_member_id: 'm' };
  const layout = { id: 'l1', revision: 2, name: 'Наш', body: 'Текст', is_default: false, used_by_drafts: 0, example_file: file('f9'), changed_by_member_id: 'm' };

  it('opens from the beginnings of a new sample', async () => {
    open(() => <DecisionTemplates associationId={id} />);
    fireEvent.click(await screen.findByRole('button', { name: uk.decisionTemplates.add }));
    press(t.open);
    expect(screen.getByLabelText(t.file)).toBeInTheDocument();
  });

  it('opens from «Вигляд протоколу»', async () => {
    open(() => <ProtocolLayouts associationId={id} />);
    fireEvent.click(await screen.findByRole('button', { name: t.open }));
    expect(screen.getByLabelText(t.file)).toBeInTheDocument();
  });

  it.each([
    ['a sample', () => <DecisionTemplates associationId={id} />, uk.decisionTemplates.editLabel('Дах'), '/decision-templates/t1'],
    ['a layout', () => <ProtocolLayouts associationId={id} />, uk.protocolLayouts.editLabel('Наш'), '/protocol-layouts/l1'],
  ])('shows the original of %s and drops it with the save', async (_, element, edit, path) => {
    templates = [template];
    layouts = [layout];
    answers[path] = () => json(200, {});
    open(element);
    expect(await screen.findByRole('link', { name: 'старий.docx' })).toHaveAttribute('href', getDownloadFileUrl(id, 'f9'));
    press(edit);
    press(t.original.remove);
    expect(screen.getByText(t.original.removing)).toBeInTheDocument();
    expect(sent).toEqual([]);
    press(uk.decisionTemplates.save);
    await waitFor(() => expect(sent).toHaveLength(1));
    expect(sent[0]!.body).toMatchObject({ remove_example_file: true });
  });

  it('says on deleting what happens to the original', async () => {
    templates = [template];
    open(() => <DecisionTemplates associationId={id} />);
    fireEvent.click(await screen.findByRole('button', { name: uk.decisionTemplates.deleteLabel('Дах') }));
    expect(screen.getByRole('dialog')).toHaveTextContent(t.original.trash);
  });

  it.each([
    ['a sample', () => <DecisionTemplates associationId={id} />, uk.decisionTemplates.editLabel('Дах'), uk.decisionTemplates.deleteLabel('Дах'), '/decision-templates/t1'],
    ['a layout', () => <ProtocolLayouts associationId={id} />, uk.protocolLayouts.editLabel('Наш'), uk.protocolLayouts.deleteLabel('Наш'), '/protocol-layouts/l1'],
  ])('says that the files are being moved when %s cannot lose its original', async (_, element, edit, remove, path) => {
    templates = [template];
    layouts = [layout];
    answers[path] = () => problem(409, 'governance.storage_moving');
    open(element);
    fireEvent.click(await screen.findByRole('button', { name: remove }));
    fireEvent.click(within(screen.getByRole('dialog')).getByRole('button', { name: uk.confirmDelete.confirm }));
    expect(await within(screen.getByRole('dialog')).findByRole('alert')).toHaveTextContent(uk.storage.moving);
    fireEvent.click(within(screen.getByRole('dialog')).getByRole('button', { name: uk.confirmDelete.cancel }));
    press(edit);
    press(t.original.remove);
    press(uk.decisionTemplates.save);
    expect(await screen.findByRole('alert')).toHaveTextContent(uk.storage.moving);
    expect(screen.getByText(t.original.removing)).toBeInTheDocument();
  });

  it('gives the ревізор the original and no way in', async () => {
    position = 'auditor';
    templates = [template];
    layouts = [layout];
    open(() => (
      <>
        <DecisionTemplates associationId={id} />
        <ProtocolLayouts associationId={id} />
      </>
    ));
    await waitFor(() => expect(screen.getAllByRole('link', { name: 'старий.docx' })).toHaveLength(2));
    await waitFor(() => expect(screen.queryByRole('button', { name: t.open })).not.toBeInTheDocument());
    expect(screen.queryByRole('button', { name: uk.decisionTemplates.add })).not.toBeInTheDocument();
    press(uk.decisionTemplates.viewLabel('Дах'));
    expect(screen.queryByRole('button', { name: t.original.remove })).not.toBeInTheDocument();
  });
});
