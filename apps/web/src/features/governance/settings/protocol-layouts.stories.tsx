import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { RouterProvider, createMemoryHistory, createRootRoute, createRouter } from '@tanstack/react-router';
import { expect, userEvent, within } from 'storybook/test';

import { uk } from '@/i18n/uk';
import { membershipsOf } from '@/test/memberships';

import { ProtocolLayouts } from './protocol-layouts';

const associationId = '00000000-0000-7000-8000-000000000003';
const t = uk.protocolLayouts;
const body = `>>**{назва_осбб}**<<\n\n{список_присутніх}\n\n{підписи}`;

const meta = {
  title: 'Governance/ProtocolLayouts',
  component: ProtocolLayouts,
  args: { associationId },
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
  beforeEach: () => {
    const json = (status: number, value: unknown) => new Response(JSON.stringify(value), { status, headers: { 'Content-Type': 'application/json' } });
    const items = [{ id: 'l1', revision: 1, name: 'Для зборів у дворі', body, is_default: true, used_by_drafts: 1, example_file: null, changed_by_member_id: 'm' }];
    const original = globalThis.fetch;
    globalThis.fetch = (input, init) => {
      const url = String(input);
      if (url.endsWith('/identity/memberships')) return Promise.resolve(json(200, membershipsOf(associationId)));
      if (url.endsWith('/identity/session')) return Promise.resolve(json(200, { account_id: 'a', email: 'user-1@example.test', is_operator: false, hosted: false }));
      // The editor shows its reasons; drawing pages is the business of the PdfPages stories.
      if (init?.method && init.method !== 'GET')
        return Promise.resolve(json(422, { status: 422, code: 'governance.layout_invalid', errors: [{ pointer: '/layout_body', detail: 'missing {порядок_денний}' }] }));
      return Promise.resolve(json(200, { items, standard_body: body }));
    };
    return () => {
      globalThis.fetch = original;
    };
  },
} satisfies Meta<typeof ProtocolLayouts>;

export default meta;
type Story = StoryObj<typeof meta>;

export const List: Story = {
  play: async ({ canvasElement }) => {
    await expect(await within(canvasElement).findByRole('button', { name: t.add })).toBeInTheDocument();
  },
};

export const EditorWithReasons: Story = {
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.click(await canvas.findByRole('button', { name: t.editLabel('Для зборів у дворі') }));
    await userEvent.click(await canvas.findByRole('button', { name: t.save }));
    await expect((await canvas.findAllByText(t.rules.missing!('{порядок_денний}'))).length).toBeGreaterThan(0);
  },
};
