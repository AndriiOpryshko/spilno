import type { Decorator, Meta, StoryObj } from '@storybook/react-vite';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRouter, RouterProvider } from '@tanstack/react-router';
import { useState } from 'react';
import { expect, userEvent, waitFor, within } from 'storybook/test';

import { getConfirmDocumentAmountUrl, getGetDocumentUrl, getListDocumentsUrl, getReadDocumentUrl, getSaveDocumentCardUrl } from '@/api/gen/endpoints/governance/governance';
import type { DocumentAmountsState, DocumentCard, DocumentReading, LibraryDocumentDetail } from '@/api/gen/model';
import { uk } from '@/i18n/uk';
import { routeTree } from '@/routeTree.gen';

// The library and the card through the real route tree over a fake API.
const t = uk.documents;
const association = '00000000-0000-7000-8000-000000000001';
const member = '00000000-0000-7000-8000-00000000b001';
const first = '00000000-0000-7000-8000-000000000d01';
const second = '00000000-0000-7000-8000-000000000d02';

const amount = (kopiyky: number, confirmed = false) => ({
  amount_kopiyky: kopiyky,
  confirmed_by_member_id: confirmed ? member : null,
  confirmed_at: confirmed ? '2027-01-10T12:05:00Z' : null,
});
const card = (state: DocumentAmountsState): DocumentCard => ({
  revision: 2,
  kind: 'estimate',
  number: '14',
  document_date: '2027-01-08',
  counterparty: 'ТОВ «Приклад-Сервіс»', counterparty_code: null,
  subject: 'Заміна циркуляційного насоса',
  due_text: null,
  description: null,
  currency: 'UAH',
  net: amount(4275000, state === 'confirmed'),
  vat: amount(855000, state === 'confirmed'),
  total: amount(5130000, true),
  amounts_state: state,
  reading_id: null,
});
const document = (id: string, state: DocumentAmountsState, superseded = false): LibraryDocumentDetail => ({
  id,
  file: {
    id: '00000000-0000-7000-8000-000000000702',
    original_name: 'koshtorys-14.png',
    media_type: 'image/png',
    size_bytes: 68,
    sha256: 'x',
    uploaded_by_member_id: member,
    created_at: '2027-01-10T09:10:00Z',
  },
  card: card(state),
  used_in: [],
  created_by_member_id: member,
  created_at: '2027-01-10T09:10:00Z',
  reading_available: false,
  reading: null,
  card_reading: null,
  superseded,
  versions: [
    { id: first, previous_version_id: null, created_at: '2027-01-08T09:10:00Z' },
    { id: second, previous_version_id: first, created_at: '2027-01-10T09:10:00Z' },
  ],
});

const png = Uint8Array.from(atob('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=='), (c) => c.charCodeAt(0));
const json = (body: unknown) => Promise.resolve(new Response(JSON.stringify(body), { status: 200, headers: { 'Content-Type': 'application/json' } }));

interface Api {
  path: string;
  items: LibraryDocumentDetail[];
  detail?: LibraryDocumentDetail;
  // The documents of the window after a split; a save of `refuses` answers that the storage is away.
  split?: LibraryDocumentDetail[];
  refuses?: string;
}

const withApi: Decorator = (_, { parameters }) => <App {...(parameters.api as Api)} />;

function App({ path, items, detail, split = [], refuses }: Api) {
  const [app] = useState(() => {
    const documents = new Map(split.map((d) => [getGetDocumentUrl(association, d.id), d]));
    window.fetch = (input, init) => {
      const url = new URL(String(input), 'http://localhost').pathname;
      if (url.endsWith('/identity/session')) return json({ account_id: member, email: 'user-1@example.test', is_operator: false });
      if (url.endsWith('/identity/memberships')) {
        return json({ items: [{ association_id: association, association_name: 'ОСББ «Приклад»', association_state: 'connected', board_member_id: member, position: 'member' }], next_cursor: null });
      }
      if (url.endsWith('/board-members')) return json({ items: [{ id: member, full_name: 'Тестова Особа' }], next_cursor: null });
      if (url.includes('/files/')) return Promise.resolve(new Response(png));
      if (url === getListDocumentsUrl(association)) return json({ items, next_cursor: null });
      for (const d of split) {
        const stored = documents.get(getGetDocumentUrl(association, d.id))!;
        if (url === getSaveDocumentCardUrl(association, d.id) && init?.method === 'PUT') {
          if (d.id === refuses) return Promise.resolve(new Response('{"code":"governance.storage_unavailable"}', { status: 503, headers: { 'Content-Type': 'application/problem+json' } }));
          documents.set(getGetDocumentUrl(association, d.id), { ...stored, card: { ...card('needs_review'), revision: 1 } });
          return json(documents.get(getGetDocumentUrl(association, d.id)));
        }
        if (url === getConfirmDocumentAmountUrl(association, d.id)) {
          documents.set(getGetDocumentUrl(association, d.id), { ...stored, card: { ...card('confirmed'), revision: 2 } });
          return json(documents.get(getGetDocumentUrl(association, d.id)));
        }
      }
      if (documents.has(url)) return json(documents.get(url));
      if (detail && url === getReadDocumentUrl(association, detail.id)) return json(detail);
      if (detail && url === getGetDocumentUrl(association, detail.id)) return json(detail);
      return json({ items: [], next_cursor: null });
    };
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const router = createRouter({ routeTree, context: { queryClient }, history: createMemoryHistory({ initialEntries: [path] }) });
    return { queryClient, router };
  });
  return (
    <QueryClientProvider client={app.queryClient}>
      <RouterProvider router={app.router} />
    </QueryClientProvider>
  );
}

// The routes are lazy chunks: the first one of a cold run takes longer than the default second.
const coldStart = { timeout: 5000 };
const realFetch = window.fetch;
const meta = {
  title: 'Governance/Documents',
  component: App,
  decorators: [withApi],
  beforeEach: () => () => void (window.fetch = realFetch),
} satisfies Meta<typeof App>;

export default meta;
type Story = StoryObj;

const libraryPath = `/o/${association}/documents`;
const libraryStory = (items: LibraryDocumentDetail[], text: string | RegExp): Story => ({
  parameters: { api: { path: libraryPath, items } },
  play: async ({ canvasElement }) => {
    await expect((await within(canvasElement).findAllByText(text, undefined, coldStart))[0]).toBeVisible();
  },
});
const cardStory = (detail: LibraryDocumentDetail, check: (canvas: ReturnType<typeof within>) => Promise<void>): Story => ({
  parameters: { api: { path: `${libraryPath}/${detail.id}`, items: [], detail } },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    const image = await canvas.findByRole('img', { name: detail.file.original_name }, coldStart);
    await waitFor(() => expect(image).toHaveAttribute('src'));
    await check(canvas);
  },
});

const states: DocumentAmountsState[] = ['no_card', 'needs_review', 'no_amounts', 'confirmed'];
export const Library = libraryStory(
  states.map((state, i) => document(`00000000-0000-7000-8000-000000000e0${i}`, state)),
  t.state.confirmed,
);
export const EmptyLibrary = libraryStory([], t.empty);

export const Card = cardStory(document(second, 'needs_review'), async (canvas) => {
  await expect(canvas.getByLabelText(t.withVat)).toBeChecked();
  await expect(canvas.getByText(t.confirmHint)).toBeVisible();
  await expect(canvas.getByRole('button', { name: t.confirm })).toBeEnabled();
});
export const ReplacedCard = cardStory(document(first, 'confirmed', true), async (canvas) => {
  await expect(canvas.getByRole('link', { name: t.latest })).toBeVisible();
  await expect(canvas.getByRole('button', { name: t.save })).toBeDisabled();
});

const reading: DocumentReading = {
  id: '00000000-0000-7000-8000-000000000e01',
  kind: 'invoice',
  number: '208',
  document_date: '2027-01-09',
  counterparty: 'ПП «Приклад-Дах»', counterparty_code: null,
  subject: 'Ремонт даху',
  due_text: null,
  net_kopiyky: null,
  vat_kopiyky: 200000,
  total_kopiyky: 1200000,
  amounts_issue: null,
  page_count: null,
  parts: [],
  unsaved: true,
  finished_at: '2027-01-10T12:00:00Z',
};
const nobody = { amount_kopiyky: null, confirmed_by_member_id: null, confirmed_at: null };
const empty: DocumentCard = {
  ...card('no_card'),
  revision: 0,
  kind: null,
  number: null,
  document_date: null,
  counterparty: null, counterparty_code: null,
  subject: null,
  net: nobody,
  vat: nobody,
  total: nobody,
};
const readable = (over: Partial<LibraryDocumentDetail>): LibraryDocumentDetail => ({ ...document(second, 'needs_review'), reading_available: true, ...over });
const press = async (canvas: ReturnType<typeof within>, name: string) => userEvent.click(await canvas.findByRole('button', { name }));
// The window is outside the story's canvas.
const page = () => within(window.document.body);

export const FilledByModel = cardStory(readable({ card: empty, reading: { ...reading, unsaved: false } }), async (canvas) => {
  await press(canvas, t.read);
  await expect(await canvas.findByDisplayValue('208')).toHaveAccessibleDescription(t.fromModel);
});
export const SumsNotRead = cardStory(
  readable({ reading: { ...reading, unsaved: false, vat_kopiyky: null, total_kopiyky: null, amounts_issue: 'several_totals' } }),
  async (canvas) => {
    await press(canvas, t.read);
    await userEvent.click(await page().findByRole('button', { name: t.replaceAll }));
    await expect(await canvas.findByText(t.amountsIssue.several_totals)).toBeVisible();
  },
);
export const TaxNumberRefused = cardStory(document(second, 'needs_review'), async (canvas) => {
  await userEvent.type(await canvas.findByLabelText(t.fields.counterparty_code), '1234567890');
  await userEvent.click(canvas.getByRole('button', { name: t.save }));
  await expect(canvas.getByText(t.taxNumber)).toBeVisible();
});
export const ReplaceWindow = cardStory(readable({}), async (canvas) => {
  await press(canvas, t.read);
  await expect(await page().findByRole('dialog', { name: t.replaceTitle })).toBeVisible();
});
export const NotSavedReading = cardStory(readable({ reading }), async (canvas) => {
  await expect(await canvas.findByText(t.offer)).toBeVisible();
});
export const ReadingOff = cardStory(document(second, 'needs_review'), async (canvas) => {
  await expect(canvas.getByRole('button', { name: t.read })).toBeDisabled();
});

const found = { kind: 'invoice', number: '208', document_date: '2027-01-09', counterparty: 'ТОВ «Приклад-Дах»', counterparty_code: null, subject: 'Ремонт даху', due_text: null, net_kopiyky: null, vat_kopiyky: null, total_kopiyky: 1200000, amounts_issue: null } as const;
const several = (pageCount: number | null) =>
  readable({
    card: empty,
    versions: [{ id: second, previous_version_id: null, created_at: '2027-01-10T09:10:00Z' }],
    reading: {
      ...reading,
      page_count: pageCount,
      parts: [
        { ...found, first_page: 1, last_page: 1 },
        { ...found, first_page: 2, last_page: 3, kind: 'estimate', number: null, counterparty: null, counterparty_code: null, total_kopiyky: null },
      ],
    },
  });
const parts = uk.documents.parts;
export const SeveralDocuments = cardStory(several(3), async (canvas) => {
  await expect(await canvas.findByRole('button', { name: parts.split })).toBeEnabled();
});
export const SplitBorderProblem = cardStory(several(3), async (canvas) => {
  await userEvent.clear(await canvas.findByLabelText(`${parts.document(2)}, ${parts.from}`));
  await userEvent.type(canvas.getByLabelText(`${parts.document(2)}, ${parts.from}`), '3');
  await expect(canvas.getByText(parts.missingPages('2'))).toBeVisible();
  await expect(canvas.getByRole('button', { name: parts.split })).toBeDisabled();
});
export const NotSplittable = cardStory(several(null), async (canvas) => {
  await expect(await canvas.findByText(parts.cannotCut)).toBeVisible();
});

const win = uk.documents.window;
const toPart = (id: string, number: string): LibraryDocumentDetail => ({
  ...document(id, 'needs_review'),
  card: empty,
  reading_available: true,
  reading: { ...reading, id, number, vat_kopiyky: null },
  versions: [{ id, previous_version_id: null, created_at: '2027-01-10T09:10:00Z' }],
});
const splitParts = [toPart(first, '208'), toPart(second, '209')];
// A phone: the narrowest width the window has to hold.
const phone: Story = {
  parameters: { viewport: { options: { phone: { name: 'Phone 360', styles: { width: '360px', height: '740px' } } } } },
  globals: { viewport: { value: 'phone' } },
};
const windowStory = (check: (canvas: ReturnType<typeof within>) => Promise<void>, over: Partial<Api> = {}): Story => ({
  parameters: { api: { path: `${libraryPath}/split?ids=${first},${second}`, items: [], split: splitParts, ...over } },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await canvas.findByRole('heading', { level: 1, name: win.title(2) }, coldStart);
    await check(canvas);
    await expect(window.document.documentElement.scrollWidth).toBeLessThanOrEqual(window.innerWidth);
  },
});
const onPhone = (story: Story): Story => ({ ...story, ...phone, parameters: { ...story.parameters, ...phone.parameters } });
const pressMain = async (canvas: ReturnType<typeof within>) => {
  const button = await canvas.findByRole('button', { name: win.press }, coldStart);
  await waitFor(() => expect(button).toBeEnabled());
  await userEvent.click(button);
};

export const SplitWindowReady = windowStory(async (canvas) => {
  await waitFor(() => expect(canvas.getByRole('button', { name: win.press })).toBeEnabled());
  await expect(canvas.getByDisplayValue('209')).toBeVisible();
});
export const SplitWindowPartlyRefused = windowStory(async (canvas) => {
  await pressMain(canvas);
  await expect(await canvas.findByRole('alert')).toHaveTextContent(t.refusal['governance.storage_unavailable']!);
  await expect(canvas.getByRole('link', { name: win.open })).toBeVisible();
}, { refuses: second });
export const SplitWindowDone = windowStory(async (canvas) => {
  await pressMain(canvas);
  await expect(await canvas.findByText(win.allDone)).toBeVisible();
  await expect(canvas.queryByText(win.intro)).toBeNull();
  await expect(canvas.queryByRole('region', { name: new RegExp(t.preview) })).toBeNull();
});
export const SplitWindowReadyPhone = onPhone(SplitWindowReady);
export const SplitWindowPartlyRefusedPhone = onPhone(SplitWindowPartlyRefused);
export const SplitWindowDonePhone = onPhone(SplitWindowDone);
