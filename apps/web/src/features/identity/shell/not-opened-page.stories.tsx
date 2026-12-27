import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { RouterProvider, createMemoryHistory, createRootRoute, createRouter } from '@tanstack/react-router';
import { expect, userEvent, within } from 'storybook/test';

import { uk } from '@/i18n/uk';

import { NotOpenedPage } from './not-opened-page';

const t = uk.associationData;

const meta = {
  title: 'Identity/FirstRun',
  component: NotOpenedPage,
  decorators: [
    (Story) => {
      const router = createRouter({ routeTree: createRootRoute({ component: () => <Story /> }), history: createMemoryHistory({ initialEntries: ['/'] }) });
      return (
        <QueryClientProvider client={new QueryClient()}>
          <RouterProvider router={router} />
        </QueryClientProvider>
      );
    },
  ],
} satisfies Meta<typeof NotOpenedPage>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Empty: Story = {
  play: async ({ canvasElement }) => {
    await expect(await within(canvasElement).findByRole('button', { name: t.open })).toBeEnabled();
  },
};

export const FieldErrors: Story = {
  beforeEach: () => {
    const original = globalThis.fetch;
    const errors = ['association_name', 'edrpou', 'association_address'].map((name) => ({ pointer: `/${name}`, detail: 'required' }));
    globalThis.fetch = () => Promise.resolve(new Response(JSON.stringify({ status: 422, errors }), { status: 422, headers: { 'Content-Type': 'application/problem+json' } }));
    return () => {
      globalThis.fetch = original;
    };
  },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.click(await canvas.findByRole('button', { name: t.open }));
    await expect(await canvas.findByText(uk.applications.filing.fieldErrors.edrpou as string)).toBeInTheDocument();
  },
};
