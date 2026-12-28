import type { Decorator, Meta, StoryObj } from '@storybook/react-vite';
import { RouterProvider, createMemoryHistory, createRootRoute, createRouter } from '@tanstack/react-router';
import { expect, within } from 'storybook/test';

import type { StorageConnection, StorageMoveProblem } from '@/api/gen/model';
import { uk } from '@/i18n/uk';
import { membershipsOf } from '@/test/memberships';

import { StorageLine } from './storage-line';
import { StorageMoveBanner } from './storage-move';
import { connectionOf, moveOf, newAccount, oldAccount, unreadable } from './storage-move.fixtures';

const id = '00000000-0000-7000-8000-000000000002';
const t = uk.storage.move;

// Replaces the global fetch for one story; the returned cleanup restores it. One association is served.
const stubStorage = (connection: StorageConnection) => () => {
  const original = globalThis.fetch;
  globalThis.fetch = (input) => {
    const url = String(input);
    const answer = url.includes('/identity/memberships')
      ? membershipsOf(id)
      : url.endsWith('/identity/session')
        ? { account_id: 'a1', email: 'user-1@example.test', is_operator: false, hosted: false }
        : connection;
    return Promise.resolve(new Response(JSON.stringify(answer), { status: 200, headers: { 'Content-Type': 'application/json' } }));
  };
  return () => {
    globalThis.fetch = original;
  };
};

const inRouter: Decorator = (Story) => {
  const router = createRouter({ routeTree: createRootRoute({ component: () => <Story /> }), history: createMemoryHistory({ initialEntries: ['/'] }) });
  return <RouterProvider router={router} />;
};

const meta = {
  title: 'Identity/StorageMove',
  component: StorageLine,
  args: { associationId: id, fromSettings: true },
  decorators: [inRouter],
} satisfies Meta<typeof StorageLine>;

export default meta;
type Story = StoryObj<typeof meta>;

const story = (connection: StorageConnection, text: string): Story => ({
  beforeEach: stubStorage(connection),
  play: async ({ canvasElement }) => {
    await expect(await within(canvasElement).findByText(text)).toBeInTheDocument();
  },
});

const running = (problem: StorageMoveProblem | null) => connectionOf({ move: moveOf({ problem }) });

export const Proposed = story(connectionOf({ move: moveOf({ state: 'proposed' }) }), t.proposedTitle);
export const Running = story(running(null), t.canClose);
export const SourceAccessLost = story(running('source_access_lost'), t.problem.source_access_lost(oldAccount));
export const TargetAccessLost = story(running('target_access_lost'), t.problem.target_access_lost(oldAccount, newAccount));
export const TargetFull = story(running('target_full'), t.problem.target_full(oldAccount, newAccount));
export const StorageUnavailable = story(running('storage_unavailable'), t.problem.storage_unavailable());
export const Attention = story(connectionOf({ move: moveOf({ state: 'attention', unreadable_files: unreadable }) }), t.attentionTitle);
export const Finished = story(connectionOf({ google_account_email: newAccount, moved_from_account_email: oldAccount }), t.moved(oldAccount));
export const FinishedWithLeftFiles = story(
  connectionOf({ google_account_email: newAccount, moved_from_account_email: oldAccount, left_files: unreadable.map((f) => ({ ...f, google_account_email: oldAccount })) }),
  t.movedKeep(oldAccount),
);

export const Banner: Story = {
  ...story(running(null), t.viewOnly),
  render: (args) => <StorageMoveBanner associationId={args.associationId} />,
};
