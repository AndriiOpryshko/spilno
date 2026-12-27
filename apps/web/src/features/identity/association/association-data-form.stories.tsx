import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { RouterProvider, createMemoryHistory, createRootRoute, createRouter } from '@tanstack/react-router';
import { expect, userEvent, within } from 'storybook/test';

import { uk } from '@/i18n/uk';
import { membershipsOf } from '@/test/memberships';

import { AssociationDataForm } from './association-data-form';

const id = '00000000-0000-7000-8000-000000000002';
const t = uk.associationData;

const meta = {
  title: 'Identity/AssociationDataForm',
  component: AssociationDataForm,
  args: { associationId: id },
  decorators: [
    (Story) => {
      const router = createRouter({ routeTree: createRootRoute({ component: () => <Story /> }), history: createMemoryHistory({ initialEntries: ['/'] }) });
      return (
        <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
          <RouterProvider router={router} />
        </QueryClientProvider>
      );
    },
  ],
} satisfies Meta<typeof AssociationDataForm>;

export default meta;
type Story = StoryObj<typeof meta>;

const json = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': status >= 400 ? 'application/problem+json' : 'application/json' } });

// Replaces the global fetch for one story; the returned cleanup restores it.
const stubFetch = (position: 'member' | 'auditor') => () => {
  const original = globalThis.fetch;
  globalThis.fetch = (input, init) => {
    const url = String(input);
    const own = membershipsOf(id);
    if (url.endsWith('/identity/session')) return Promise.resolve(json(200, { account_id: 'a1', email: 'user-1@example.test', is_operator: false, hosted: false }));
    if (url.endsWith('/identity/memberships')) return Promise.resolve(json(200, { ...own, items: own.items.map((m) => ({ ...m, position })) }));
    if (init?.method === 'PUT') return Promise.resolve(json(422, { status: 422, errors: [{ pointer: '/edrpou', detail: 'x' }] }));
    return Promise.resolve(json(200, { id, name: 'ОСББ «Тест»', edrpou: '12345678', address: 'вул. Тестова, 1', state: 'connected', head_full_name: null, connected_by_hand: false, history: [] }));
  };
  return () => {
    globalThis.fetch = original;
  };
};

export const Editable: Story = {
  beforeEach: stubFetch('member'),
  play: async ({ canvasElement }) => {
    await expect(await within(canvasElement).findByRole('button', { name: t.save })).toBeEnabled();
  },
};

export const ReadOnly: Story = {
  beforeEach: stubFetch('auditor'),
  play: async ({ canvasElement }) => {
    await expect(await within(canvasElement).findByLabelText(t.name)).toBeDisabled();
    await expect(within(canvasElement).queryByRole('button', { name: t.save })).not.toBeInTheDocument();
  },
};

export const FieldErrors: Story = {
  beforeEach: stubFetch('member'),
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.click(await canvas.findByRole('button', { name: t.save }));
    await expect(await canvas.findByText(uk.applications.filing.fieldErrors.edrpou as string)).toBeInTheDocument();
  },
};
