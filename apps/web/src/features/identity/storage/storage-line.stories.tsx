import type { Meta, StoryObj } from '@storybook/react-vite';
import { RouterProvider, createMemoryHistory, createRootRoute, createRouter } from '@tanstack/react-router';
import { expect, within } from 'storybook/test';

import { membershipsOf } from '@/test/memberships';
import { StorageCallback, StorageLine } from './storage-line';

const id = '00000000-0000-7000-8000-000000000002';

const meta = { title: 'Identity/StorageLine', component: StorageLine, args: { associationId: id } } satisfies Meta<typeof StorageLine>;

export default meta;
type Story = StoryObj<typeof meta>;

// Replaces the global fetch for one story; the returned cleanup restores it.
// With `position` the installation serves one association.
const stubStorage = (body: { connected: boolean; has_files: boolean; google_account_email: string | null }, position?: 'member' | 'auditor') => () => {
  const original = globalThis.fetch;
  globalThis.fetch = (input) => {
    const url = String(input);
    const own = membershipsOf(id);
    const answer = url.endsWith('/identity/memberships')
      ? { ...own, items: own.items.map((m) => ({ ...m, position: position ?? m.position })) }
      : url.endsWith('/identity/session')
        ? { account_id: 'a1', email: 'user-1@example.test', is_operator: false, hosted: !position }
        : body;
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
    await expect(await within(canvasElement).findByRole('link', { name: 'Підключити той самий акаунт знову' })).toBeInTheDocument();
  },
};

export const ConnectedReader: Story = {
  beforeEach: oneAssociation(true, 'auditor'),
  play: async ({ canvasElement }) => {
    await expect(await within(canvasElement).findByText(/osbb@example\.test/)).toBeInTheDocument();
    await expect(within(canvasElement).queryByRole('link')).not.toBeInTheDocument();
  },
};

// The callback page after the refusal of another account while the association has files (AC-27b).
export const CallbackRefusedHasFiles: Story = {
  beforeEach: () => {
    const original = globalThis.fetch;
    globalThis.fetch = (_input, init) =>
      Promise.resolve(
        init?.method === 'POST'
          ? new Response(JSON.stringify({ type: 'about:blank', title: 'Conflict', status: 409, code: 'identity.storage_has_files', detail: 'the storage already holds files' }), {
              status: 409,
              headers: { 'Content-Type': 'application/problem+json' },
            })
          : new Response(JSON.stringify({ connected: true, has_files: true, google_account_email: 'osbb@example.test' }), { status: 200, headers: { 'Content-Type': 'application/json' } }),
      );
    return () => {
      globalThis.fetch = original;
    };
  },
  render: (args) => {
    const router = createRouter({
      routeTree: createRootRoute({ component: () => <StorageCallback associationId={args.associationId} code="auth-code" state="auth-state" /> }),
      history: createMemoryHistory({ initialEntries: ['/'] }),
    });
    return <RouterProvider router={router} />;
  },
  play: async ({ canvasElement }) => {
    const alert = await within(canvasElement).findByRole('alert');
    await expect(alert).toHaveTextContent('osbb@example.test');
    await expect(alert).toHaveTextContent('файли залишаються');
    await expect(within(canvasElement).getByRole('link', { name: 'До картки ОСББ' })).toBeInTheDocument();
  },
};
