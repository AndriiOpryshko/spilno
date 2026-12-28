import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { RouterProvider, createMemoryHistory, createRootRoute, createRouter } from '@tanstack/react-router';
import { expect, userEvent, within } from 'storybook/test';

import { uk } from '@/i18n/uk';
import { membershipsOf } from '@/test/memberships';

import { DecisionTemplates } from './decision-templates';

const associationId = '00000000-0000-7000-8000-000000000003';
const t = uk.decisionTemplates;

const meta = {
  title: 'Governance/DecisionTemplates',
  component: DecisionTemplates,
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
    const json = (body: unknown) => new Response(JSON.stringify(body), { status: 200, headers: { 'Content-Type': 'application/json' } });
    const template = { revision: 1, report: null, motion: null, decision: null, example_file: null, share_part: null, share_whole: null, basis_document: null, changed_by_member_id: '00000000-0000-7000-8000-00000000b001' };
    const items = [
      { ...template, id: 't1', name: t.beginnings[0]!.label, context: 'Платимо з ремонтного фонду.' },
      { ...template, id: 't2', name: 'Спільний двір', context: 'Наш будинок платить частку за площею.', share_part: 400000, share_whole: 5000000 },
    ];
    const original = globalThis.fetch;
    globalThis.fetch = (input) => {
      const url = String(input);
      if (url.endsWith('/identity/memberships')) return Promise.resolve(json(membershipsOf(associationId)));
      if (url.endsWith('/identity/session')) return Promise.resolve(json({ account_id: 'a', email: 'user-1@example.test', is_operator: false, hosted: false }));
      return Promise.resolve(json({ items }));
    };
    return () => {
      globalThis.fetch = original;
    };
  },
} satisfies Meta<typeof DecisionTemplates>;

export default meta;
type Story = StoryObj<typeof meta>;

export const List: Story = {
  play: async ({ canvasElement }) => {
    await expect(await within(canvasElement).findByRole('button', { name: t.add })).toBeInTheDocument();
  },
};

export const ShareFormWithErrors: Story = {
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.click(await canvas.findByRole('button', { name: t.editLabel('Спільний двір') }));
    await userEvent.clear(await canvas.findByLabelText(t.name));
    await userEvent.clear(canvas.getByLabelText(t.whole));
    await userEvent.click(canvas.getByRole('button', { name: t.save }));
    await expect(await canvas.findByText(t.fieldErrors.share_whole)).toBeInTheDocument();
  },
};
