import type { Meta, StoryObj } from '@storybook/react-vite';
import { expect, within } from 'storybook/test';

import { membershipsOf } from '@/test/memberships';
import { StorageLine } from './storage-line';

const id = '00000000-0000-7000-8000-000000000002';

const meta = { title: 'Identity/StorageLine', component: StorageLine, args: { associationId: id } } satisfies Meta<typeof StorageLine>;

export default meta;
type Story = StoryObj<typeof meta>;

// Replaces the global fetch for one story; the returned cleanup restores it.
// With `position` the installation serves one association.
const stubStorage = (body: { connected: boolean; has_files: boolean; google_account_email: string | null }, position?: 'member' | 'auditor') => () => {
  const none = { move: null, left_files: [], moved_from_account_email: null };
  const original = globalThis.fetch;
  globalThis.fetch = (input) => {
    const url = String(input);
    const own = membershipsOf(id);
    const answer = url.endsWith('/identity/memberships')
      ? { ...own, items: own.items.map((m) => ({ ...m, position: position ?? m.position })) }
      : url.endsWith('/identity/session')
        ? { account_id: 'a1', email: 'user-1@example.test', is_operator: false, hosted: !position }
        : { ...none, ...body };
    return Promise.resolve(new Response(JSON.stringify(answer), { status: 200, headers: { 'Content-Type': 'application/json' } }));
  };
  return () => {
    globalThis.fetch = original;
  };
};

export const Connected: Story = {
  beforeEach: stubStorage({ connected: true, has_files: false, google_account_email: 'osbb@example.test' }),
  play: async ({ canvasElement }) => {
    await expect(await within(canvasElement).findByText(/osbb@example\.test/)).toBeInTheDocument();
  },
};

export const NotConnected: Story = {
  beforeEach: stubStorage({ connected: false, has_files: false, google_account_email: null }),
  play: async ({ canvasElement }) => {
    const link = await within(canvasElement).findByRole('link', { name: 'Підключити сховище' });
    await expect(link.getAttribute('href')).toContain(`/identity/associations/${id}/storage-connection/authorization`);
  },
};

const oneAssociation = (has_files: boolean, position: 'member' | 'auditor') => stubStorage({ connected: true, has_files, google_account_email: 'osbb@example.test' }, position);

export const ConnectedWithoutFiles: Story = {
  beforeEach: oneAssociation(false, 'member'),
  play: async ({ canvasElement }) => {
    await expect(await within(canvasElement).findByRole('link', { name: 'Підключити знову або змінити акаунт' })).toBeInTheDocument();
  },
};

export const ConnectedWithFiles: Story = {
  beforeEach: oneAssociation(true, 'member'),
  play: async ({ canvasElement }) => {
    await expect(await within(canvasElement).findByRole('link', { name: 'Підключити знову або змінити акаунт' })).toBeInTheDocument();
  },
};

export const ConnectedReader: Story = {
  beforeEach: oneAssociation(true, 'auditor'),
  play: async ({ canvasElement }) => {
    await expect(await within(canvasElement).findByText(/osbb@example\.test/)).toBeInTheDocument();
    await expect(within(canvasElement).queryByRole('link')).not.toBeInTheDocument();
  },
};

