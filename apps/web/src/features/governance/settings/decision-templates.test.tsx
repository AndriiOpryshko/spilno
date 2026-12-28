import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRootRoute, createRoute, createRouter, RouterProvider } from '@tanstack/react-router';
import { act, cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { getListDocumentsQueryKey } from '@/api/gen/endpoints/governance/governance';
import { uk } from '@/i18n/uk';
import { membershipsOf } from '@/test/memberships';
import { markedIn, starsIn } from '@/test/required-marks';

import { hundredths } from '../protocols/computed';
import { DecisionTemplates } from './decision-templates';

const id = '00000000-0000-7000-8000-000000000001';
const t = uk.decisionTemplates;
const url = `/api/governance/associations/${id}/decision-templates`;
const [fund, account, share] = [t.beginnings[0]!, t.beginnings[1]!, t.beginnings[2]!];

const amount = { amount_kopiyky: null, confirmed_by_member_id: null, confirmed_at: null };
const basis = {
  id: 'd1',
  file: { id: 'f1', original_name: 'plan.pdf' },
  card: { kind: 'estimate', number: '14', counterparty: null, net: amount, vat: amount, total: amount },
  used_in: [],
};
const plain = { id: 't1', revision: 3, name: 'Фонд', context: 'З фонду.', report: null, motion: null, decision: null, example_file: null, share_part: null, share_whole: null, basis_document: null, changed_by_member_id: 'm' };
const shared = { ...plain, id: 't2', name: 'Двір', context: 'Спільний двір.', share_part: 400000, share_whole: 5000000, basis_document: basis };

const json = (status: number, body: unknown) =>
  new Response(status === 204 ? null : JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
const problem = (status: number, code?: string, pointers: string[] = []) =>
  json(status, { status, code, detail: 'server text', errors: pointers.map((pointer) => ({ pointer, detail: 'server text' })) });

let items: unknown[];
let position: 'head' | 'member' | 'auditor' | null;
let admin: boolean;
let write: (method: string) => Response;
let sent: { method: string; url: string; body?: unknown }[];
let client: QueryClient;
let previews: Record<string, unknown>[];

function fakeApi(input: RequestInfo | URL, init?: RequestInit) {
  const full = new URL(String(input), 'http://localhost');
  const path = full.pathname;
  const method = init?.method ?? 'GET';
  if (path.endsWith('/identity/memberships')) return Promise.resolve(json(200, membershipsOf(id, position)));
  if (path.endsWith('/identity/session')) return Promise.resolve(json(200, { account_id: 'a', email: 'user-1@example.test', is_operator: admin, hosted: false }));
  if (path.endsWith('/documents')) return Promise.resolve(json(200, { items: [basis], next_cursor: null }));
  if (path.endsWith('/sample-previews')) {
    previews.push(JSON.parse(String(init!.body)) as Record<string, unknown>);
    return Promise.resolve(new Response('pages', { status: 200, headers: { 'Content-Type': 'application/pdf' } }));
  }
  if (method !== 'GET') {
    sent.push({ method, url: path + full.search, body: init?.body ? JSON.parse(String(init.body)) : undefined });
    return Promise.resolve(write(method));
  }
  return Promise.resolve(path === url ? json(200, { items, composing_available: true }) : json(404, {}));
}

function open() {
  const root = createRootRoute();
  const page = (path: string, component: () => React.ReactNode) => createRoute({ getParentRoute: () => root, path, component });
  const router = createRouter({
    routeTree: root.addChildren([
      page('/', () => <DecisionTemplates associationId={id} />),
      page('/other', () => null),
      page('/o/$associationId/documents/$documentId', () => null),
      page('/o/$associationId/roster', () => null),
    ]),
    history: createMemoryHistory({ initialEntries: ['/'] }),
  });
  render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
  return router;
}

const button = (name: string) => screen.getByRole('button', { name });
const press = async (name: string) => fireEvent.click(await screen.findByRole('button', { name }));
const input = (label: string) => screen.getByLabelText(label);
const type = (label: string, value: string) => fireEvent.change(input(label), { target: { value } });
const begin = async (name: string) => {
  await press(t.add);
  await press(name);
  await screen.findByRole('form', { name: t.newTitle });
};
const spaced = (text: string) => text.replace(/\s/g, ' ');

beforeEach(() => {
  items = [plain, shared];
  position = 'head';
  admin = false;
  sent = [];
  previews = [];
  write = (method) => (method === 'DELETE' ? json(204, null) : json(method === 'POST' ? 201 : 200, plain));
  client = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  vi.stubGlobal('fetch', vi.fn(fakeApi));
  vi.stubGlobal('matchMedia', () => ({ matches: true, addEventListener: () => {}, removeEventListener: () => {} }));
  vi.stubGlobal(
    'ResizeObserver',
    class {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  );
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe('the list', () => {
  it('shows name, context, areas with the percent and the basis document', async () => {
    open();
    const list = await screen.findByRole('list', { name: t.title });
    expect(within(list).getByText('Фонд')).toBeInTheDocument();
    expect(within(list).getByText('Спільний двір.')).toBeInTheDocument();
    expect(spaced(list.textContent!)).toContain(spaced(t.area(hundredths(400000), hundredths(5000000), '8,00 %')));
    expect(spaced(list.textContent!)).toContain('4 000,00 м² із 50 000,00 м² (8,00 %)');
    expect(within(list).getByRole('link', { name: `${uk.documents.kind.estimate} № 14` })).toHaveAttribute('href', `/o/${id}/documents/d1`);
  });

  it('says what a template is for when there is none', async () => {
    items = [];
    open();
    expect(await screen.findByText(t.emptyHint)).toBeInTheDocument();
  });

  it('says which samples have no texts', async () => {
    items = [plain, { ...shared, decision: 'Оплатити {сума_рахунка}.' }];
    open();
    const rows = within(await screen.findByRole('list', { name: t.title })).getAllByRole('listitem');
    expect(rows[0]).toHaveTextContent(t.noTexts);
    expect(rows[1]).not.toHaveTextContent(t.noTexts);
  });

  it('shows the ревізор a sample and its preview, and changes nothing', async () => {
    position = 'auditor';
    items = [{ ...plain, decision: 'Оплатити {сума_рахунка}.' }];
    open();
    await press(t.viewLabel('Фонд'));
    const form = screen.getByRole('form', { name: 'Фонд' });
    expect(input(uk.protocolPage.proposal.part.decision)).toHaveAttribute('readonly');
    expect(within(form).getByRole('region', { name: t.pages })).toBeInTheDocument();
    expect(within(form).queryByRole('button', { name: t.save })).toBeNull();
    expect(within(form).queryByRole('button', { name: uk.protocolPage.insertTable })).toBeNull();
    expect(within(form).queryByRole('button', { name: '{доповідач}' })).toBeNull();
    await waitFor(() => expect(previews).toHaveLength(1));
    expect(previews[0]).toEqual({ layout_body: null, layout_id: null, report: null, motion: null, decision: 'Оплатити {сума_рахунка}.' });
    await press(uk.protocolLayouts.close);
    expect(sent).toEqual([]);
  });

  it.each([['auditor'], [null]] as const)('shows %s the templates and no buttons to change them', async (who) => {
    position = who;
    admin = who === null;
    open();
    await screen.findByText('Фонд');
    await waitFor(() => expect(client.isFetching()).toBe(0));
    expect(screen.queryByRole('button', { name: t.add })).toBeNull();
    expect(screen.queryByRole('button', { name: t.editLabel('Фонд') })).toBeNull();
    expect(screen.queryByRole('button', { name: t.deleteLabel('Фонд') })).toBeNull();
    expect(!!screen.queryByText(uk.association.adminOffBoard.title)).toBe(who === null);
    expect(starsIn(window.document.body) + markedIn(window.document.body).length).toBe(0);
    expect(screen.queryByText(uk.requiredNote)).toBeNull();
  });

  it('turns the add button off at 20 and says why', async () => {
    items = Array.from({ length: 20 }, (_, i) => ({ ...plain, id: `t${i}`, name: `Зразок ${i}` }));
    open();
    const add = await screen.findByRole('button', { name: t.add });
    expect(add).toHaveAttribute('aria-disabled', 'true');
    expect(add).toHaveAccessibleDescription(t.limit(20));
    fireEvent.click(add);
    expect(screen.queryByRole('dialog')).toBeNull();
  });
});

const text = (part: 'report' | 'motion' | 'decision') => input(uk.protocolPage.proposal.part[part]) as HTMLTextAreaElement;
const typeText = (part: 'report' | 'motion' | 'decision', value: string) => fireEvent.change(text(part), { target: { value } });

describe('the texts of a sample (AC-122)', () => {
  it('puts a variable and a table at the caret of the text last focused', async () => {
    open();
    await begin(t.fromEmpty);
    // Nothing focused yet: at the end of «Вирішили».
    await press('{сума_рахунка}');
    expect(text('decision')).toHaveValue('{сума_рахунка}');
    // The focus comes a frame later: wait, so that it does not take over the next one.
    await waitFor(() => expect(text('decision')).toHaveFocus());
    typeText('motion', 'Оплатити .');
    act(() => text('motion').focus());
    text('motion').setSelectionRange(9, 9);
    fireEvent.change(input(t.kind), { target: { value: 'акта' } });
    await press('{номер_акта}');
    expect(text('motion')).toHaveValue('Оплатити {номер_акта}.');
    // The caret moves a frame later: the focus is already there.
    await waitFor(() => expect(text('motion').selectionStart).toBe('Оплатити {номер_акта}'.length));
    await press('{доповідач}');
    expect(text('motion').value).toContain('{доповідач}');
    await waitFor(() => expect(text('motion').selectionStart).toBe('Оплатити {номер_акта}{доповідач}'.length));
    typeText('report', 'Суми:');
    act(() => text('report').focus());
    text('report').setSelectionRange(5, 5);
    await press(uk.protocolPage.insertTable);
    expect(text('report')).toHaveValue('Суми:\n|  |  |\n|  |  |');
  });

  it('shows the typed texts inside a whole protocol', async () => {
    open();
    await begin(t.fromEmpty);
    typeText('decision', 'Оплатити {сума_рахунка}.');
    expect(screen.getByRole('region', { name: t.pages })).toBeInTheDocument();
    await waitFor(() => expect(previews.at(-1)).toEqual({ layout_body: null, layout_id: null, report: null, motion: null, decision: 'Оплатити {сума_рахунка}.' }), { timeout: 3000 });
    expect(screen.getByRole('list', { name: uk.protocolPage.preview.legend })).toHaveTextContent(uk.protocolPage.preview.marks.fact);
  });

  it('needs a note or «Вирішили»', async () => {
    open();
    await begin(t.fromEmpty);
    type(t.name, 'Двір');
    await press(t.save);
    expect(screen.getByText(t.fieldErrors.context)).toBeInTheDocument();
    expect(sent).toEqual([]);
    typeText('decision', 'Прибрати двір.');
    await press(t.save);
    await screen.findByText(t.saved);
    expect(sent[0]!.body).toMatchObject({ context: '', report: null, motion: null, decision: 'Прибрати двір.' });
  });

  it('lists typed facts by field, saves on a second press and asks again after a change (AC-123)', async () => {
    write = () =>
      json(409, {
        code: 'governance.sample_facts_unconfirmed',
        detail: 'server text',
        errors: [
          { pointer: '/name', detail: '2025' },
          { pointer: '/decision', detail: '1 234,00' },
          { pointer: '/decision', detail: 'ТОВ Тест' },
        ],
      });
    open();
    await begin(fund.label);
    await press(t.save);
    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent(`${t.name}: 2025`);
    expect(alert).toHaveTextContent(`${uk.protocolPage.proposal.part.decision}: 1 234,00 · ТОВ Тест`);
    expect(screen.queryByText('server text')).toBeNull();

    typeText('decision', 'Оплатити 1 234,00.');
    expect(screen.queryByRole('alert')).toBeNull();
    await press(t.save);
    await screen.findByRole('alert');
    expect(sent.at(-1)!.body).toMatchObject({ facts_confirmed: false });

    write = () => json(201, plain);
    await press(uk.protocolLayouts.facts.confirm);
    await screen.findByText(t.saved);
    expect(sent.at(-1)!.body).toMatchObject({ decision: 'Оплатити 1 234,00.', facts_confirmed: true });
  });
});

describe('a new template', () => {
  it.each([fund, account, share])('starts from «$label», saving nothing by itself', async (b) => {
    open();
    await begin(b.label);
    expect(input(t.name)).toHaveValue(b.label);
    expect(input(t.context)).toHaveValue(b.context);
    for (const part of ['report', 'motion', 'decision'] as const) {
      expect(text(part)).toHaveValue(b[part]);
      expect(b[part]).toContain('{');
      // Nothing the fact search would ask about: no digit, no quoted name.
      expect(b[part] + b.context).not.toMatch(/\d|«/);
    }
    expect(screen.queryByLabelText(t.part) !== null).toBe(b.share);
    expect(sent).toEqual([]);
  });

  it('starts from nothing', async () => {
    open();
    await begin(t.fromEmpty);
    expect(input(t.name)).toHaveValue('');
    expect(input(t.context)).toHaveValue('');
    expect(input(t.context)).toHaveAccessibleDescription(t.contextHint);
  });

  it('marks the name and the context, and both areas while the share is on', async () => {
    open();
    await begin(t.fromEmpty);
    const form = screen.getByRole('form', { name: t.newTitle });
    const marks = (labels: string[]) => {
      expect(markedIn(form)).toEqual(labels);
      // Within the fields: the legend of the preview has hidden squares of its own.
      expect(starsIn(form.querySelector('fieldset')!)).toBe(labels.length);
    };
    expect(within(form).getByText(uk.requiredNote)).toBeInTheDocument();
    marks([t.name, t.context]);
    fireEvent.click(input(t.share));
    marks([t.name, t.context, t.part, t.whole]);
    fireEvent.click(input(t.share));
    // With «Вирішили» written the note is free.
    typeText('decision', 'Прибрати.');
    marks([t.name]);
  });

  it('names every broken field at once and sends nothing', async () => {
    open();
    await begin(t.fromEmpty);
    type(t.name, 'x'.repeat(101));
    fireEvent.click(input(t.share));
    type(t.part, '10,005');
    await press(t.save);
    for (const message of [t.fieldErrors.name, t.fieldErrors.context, t.fieldErrors.share_part, t.fieldErrors.share_whole]) {
      expect(screen.getByText(message)).toBeInTheDocument();
    }
    type(t.part, '2');
    type(t.whole, '1');
    expect(input(t.part)).toHaveAttribute('aria-invalid', 'true');
    expect(input(t.whole)).not.toHaveAttribute('aria-invalid');
    expect(sent).toEqual([]);
  });

  it('asks for both areas when the share is ticked', async () => {
    open();
    await begin(t.fromEmpty);
    type(t.name, 'Двір');
    type(t.context, 'Спільний двір.');
    fireEvent.click(input(t.share));
    await press(t.save);
    expect(screen.getByText(t.fieldErrors.share_part)).toBeInTheDocument();
    expect(screen.getByText(t.fieldErrors.share_whole)).toBeInTheDocument();
    expect(sent).toEqual([]);
  });

  it('turns the areas into hundredths, shows the percent live and sends the document', async () => {
    open();
    await begin(share.label);
    type(t.part, '4 000,5');
    type(t.whole, '50 000');
    expect(spaced(screen.getByText(/Частка:/).textContent!)).toBe('Частка: 8,00 %');
    await press(t.basisChoose);
    await press(`${uk.documents.kind.estimate} № 14`);
    await press(t.save);
    expect(await screen.findByText(t.saved)).toBeInTheDocument();
    expect(sent).toEqual([
      { method: 'POST', url, body: { name: share.label, context: share.context, report: share.report, motion: share.motion, decision: share.decision, facts_confirmed: false, share_part: 400050, share_whole: 5000000, basis_document_id: 'd1' } },
    ]);
  });

  it('sends no areas once the share is switched off', async () => {
    open();
    await press(t.editLabel('Двір'));
    fireEvent.click(input(t.share));
    await press(t.save);
    await screen.findByText(t.saved);
    expect(sent).toEqual([
      { method: 'PUT', url: `${url}/t2?revision=3`, body: { name: 'Двір', context: 'Спільний двір.', report: null, motion: null, decision: null, facts_confirmed: false, share_part: null, share_whole: null, basis_document_id: null } },
    ]);
  });

  it('puts the 422 pointers under their fields', async () => {
    write = () => problem(422, undefined, ['/name', '/share_part', '/basis_document_id']);
    open();
    await press(t.editLabel('Двір'));
    await press(t.save);
    expect(await screen.findByText(t.fieldErrors.name)).toBeInTheDocument();
    expect(screen.getByText(t.fieldErrors.share_part)).toBeInTheDocument();
    expect(screen.getByText(t.fieldErrors.basis_document_id)).toBeInTheDocument();
    expect(screen.queryByText('server text')).toBeNull();
  });

  it('words the limit the server refuses with', async () => {
    write = () => problem(409, 'governance.template_limit_reached');
    open();
    await begin(fund.label);
    await press(t.save);
    expect(await screen.findByRole('alert')).toHaveTextContent(t.limit(20));
  });
});

describe('a template changed by somebody else', () => {
  it.each([
    [409, 'governance.template_conflict'],
    [404, 'governance.not_found'],
  ])('%s keeps what was typed and loads the current one on request', async (status, code) => {
    write = () => problem(status, code);
    open();
    await press(t.editLabel('Фонд'));
    type(t.name, 'Моя назва');
    items = [{ ...plain, revision: 4, name: 'Чужа назва' }];
    await press(t.save);
    expect(await screen.findByRole('alert')).toHaveTextContent(t.conflict);
    expect(input(t.name)).toHaveValue('Моя назва');

    await press(t.load);
    await waitFor(() => expect(input(t.name)).toHaveValue('Чужа назва'));
    write = () => json(200, plain);
    await press(t.save);
    await screen.findByText(t.saved);
    expect(sent.at(-1)!.url).toBe(`${url}/t1?revision=4`);
  });

  it('keeps the text of a deleted one and adds it anew', async () => {
    write = (method) => (method === 'PUT' ? problem(404) : json(201, plain));
    open();
    await press(t.editLabel('Фонд'));
    type(t.name, 'Моя назва');
    items = [];
    await press(t.save);
    await press(t.load);
    expect(await screen.findByText(t.gone)).toBeInTheDocument();
    expect(input(t.name)).toHaveValue('Моя назва');
    await press(t.save);
    await screen.findByText(t.saved);
    expect(sent.at(-1)).toMatchObject({ method: 'POST', url });
  });
});

describe('deleting and leaving', () => {
  it('asks first, then refreshes the list only', async () => {
    open();
    client.setQueryData(getListDocumentsQueryKey(id), 1);
    await press(t.deleteLabel('Фонд'));
    expect(screen.getByRole('dialog')).toHaveTextContent(t.deleteText);
    expect(sent).toEqual([]);
    items = [shared];
    fireEvent.click(button(uk.confirmDelete.confirm));
    await waitFor(() => expect(screen.queryByText('Фонд')).toBeNull());
    expect(sent).toEqual([{ method: 'DELETE', url: `${url}/t1?revision=3`, body: undefined }]);
    expect(client.getQueryState(getListDocumentsQueryKey(id))!.isInvalidated).toBe(false);
  });

  it('words a delete over somebody else’s change', async () => {
    write = () => problem(409, 'governance.template_conflict');
    open();
    await press(t.deleteLabel('Фонд'));
    fireEvent.click(button(uk.confirmDelete.confirm));
    expect(await screen.findByRole('alert')).toHaveTextContent(t.deleteRefusal['governance.template_conflict']);
  });

  it('asks before leaving unsaved input, and not before leaving an untouched form', async () => {
    const router = open();
    await press(t.editLabel('Фонд'));
    type(t.name, 'Інша');
    void router.navigate({ to: '/other' as '/' });
    expect(await screen.findByRole('dialog')).toHaveTextContent(uk.protocolPage.leave.title);
    fireEvent.click(button(uk.protocolPage.leave.stay));
    expect(input(t.name)).toHaveValue('Інша');

    type(t.name, 'Фонд');
    await router.navigate({ to: '/other' as '/' });
    expect(router.state.location.pathname).toBe('/other');
  });
});
