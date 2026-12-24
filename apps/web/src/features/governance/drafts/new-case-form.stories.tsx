import type { Meta, StoryObj } from '@storybook/react-vite';
import { RouterProvider, createMemoryHistory, createRootRoute, createRouter } from '@tanstack/react-router';
import { expect, fn, userEvent, within } from 'storybook/test';

import { uk } from '@/i18n/uk';

import { NewCaseForm } from './new-case-form';

const meta = {
  title: 'Governance/NewCaseForm',
  component: NewCaseForm,
  args: { associationId: '00000000-0000-7000-8000-000000000002', onCreated: fn(), onClose: fn() },
  decorators: [
    (Story) => {
      const router = createRouter({ routeTree: createRootRoute({ component: () => <Story /> }), history: createMemoryHistory({ initialEntries: ['/'] }) });
      return <RouterProvider router={router} />;
    },
  ],
} satisfies Meta<typeof NewCaseForm>;

export default meta;
type Story = StoryObj<typeof meta>;

// The dialog is portalled out of the canvas.
const dialog = async () => within(await within(document.body).findByRole('dialog'));

export const Empty: Story = {
  play: async () => {
    await expect((await dialog()).getByLabelText(uk.newCase.field)).toHaveValue('');
  },
};

export const Filled: Story = {
  play: async () => {
    const field = (await dialog()).getByLabelText(uk.newCase.field);
    await userEvent.type(field, 'Гідроізоляція покрівлі');
    await expect(field).toHaveValue('Гідроізоляція покрівлі');
  },
};

export const WithErrors: Story = {
  // Replaces the global fetch for one story; the returned cleanup restores it.
  beforeEach: () => {
    const original = globalThis.fetch;
    globalThis.fetch = () =>
      Promise.resolve(
        new Response(JSON.stringify({ type: 'about:blank', title: 'Validation failed', status: 422, errors: [{ pointer: '/title', detail: 'too short' }] }), {
          status: 422,
          headers: { 'Content-Type': 'application/problem+json' },
        }),
      );
    return () => {
      globalThis.fetch = original;
    };
  },
  play: async () => {
    const form = await dialog();
    await userEvent.click(form.getByRole('button', { name: uk.newCase.submit }));
    await expect(await form.findByText(uk.newCase.fieldErrors.title as string)).toBeInTheDocument();
  },
};
