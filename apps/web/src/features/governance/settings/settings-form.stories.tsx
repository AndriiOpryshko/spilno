import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { RouterProvider, createMemoryHistory, createRootRoute, createRouter } from '@tanstack/react-router';
import { expect, userEvent, within } from 'storybook/test';

import { uk } from '@/i18n/uk';
import { membershipsOf } from '@/test/memberships';

import { SettingsForm } from './settings-form';

const meta = {
  title: 'Governance/SettingsForm',
  component: SettingsForm,
  args: { associationId: '00000000-0000-7000-8000-000000000002' },
  decorators: [
    (Story) => {
      const router = createRouter({ routeTree: createRootRoute({ component: () => <Story /> }), history: createMemoryHistory({ initialEntries: ['/'] }) });
      // The preview client retries a 409 for seconds; the app's does not retry a refusal.
      return (
        <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
          <RouterProvider router={router} />
        </QueryClientProvider>
      );
    },
  ],
} satisfies Meta<typeof SettingsForm>;

export default meta;
type Story = StoryObj<typeof meta>;

const json = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': status >= 400 ? 'application/problem+json' : 'application/json' } });

// Replaces the global fetch for one story; the returned cleanup restores it.
const stubFetch = (read: () => Response, write = read) => () => {
  const original = globalThis.fetch;
  globalThis.fetch = (input, init) => {
    if (String(input).endsWith('/identity/memberships')) return Promise.resolve(json(200, membershipsOf('00000000-0000-7000-8000-000000000002')));
    return Promise.resolve(init?.method === 'PUT' ? write() : read());
  };
  return () => {
    globalThis.fetch = original;
  };
};

const missing = () => json(409, { type: 'about:blank', title: 'Conflict', status: 409, code: 'governance.settings_missing' });
const settings = () =>
  json(200, {
    id: '00000000-0000-7000-8000-000000000a01',
    meeting_form: 'Засідання правління в очній формі',
    signers: 'Головуючий і секретар засідання',
    register_start_number: 31,
    next_number: 32,
    created_by_member_id: '00000000-0000-7000-8000-00000000b001',
    created_at: '2026-10-20T09:00:00Z',
  });

export const Empty: Story = {
  beforeEach: stubFetch(missing),
  play: async ({ canvasElement }) => {
    await expect(await within(canvasElement).findByLabelText(uk.settings.meetingForm)).toHaveValue('');
  },
};

export const Filled: Story = {
  beforeEach: stubFetch(settings),
  play: async ({ canvasElement }) => {
    await expect(await within(canvasElement).findByLabelText(uk.settings.registerStart)).toHaveAttribute('readonly');
  },
};

export const OwnText: Story = {
  beforeEach: stubFetch(missing),
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.selectOptions(await canvas.findByLabelText(uk.settings.signers), uk.settings.other);
    await expect(canvas.getByLabelText(uk.settings.ownText(uk.settings.signers))).toBeInTheDocument();
  },
};

export const WithErrors: Story = {
  beforeEach: stubFetch(missing, () =>
    json(422, {
      type: 'about:blank',
      title: 'Validation failed',
      status: 422,
      code: 'governance.settings_invalid',
      errors: ['meeting_form', 'signers', 'register_start_number'].map((name) => ({ pointer: `/${name}`, detail: 'required' })),
    }),
  ),
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.click(await canvas.findByRole('button', { name: uk.settings.save }));
    await expect(await canvas.findByText(uk.settings.fieldErrors.signers as string)).toBeInTheDocument();
  },
};
