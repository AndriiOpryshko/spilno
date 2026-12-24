import { createMemoryHistory, createRootRoute, createRouter, RouterProvider } from '@tanstack/react-router';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { useState } from 'react';
import { expect, fn, userEvent, within } from 'storybook/test';

import { uk } from '@/i18n/uk';

import { OpenDraftDialog } from './open-draft-dialog';

const associationId = '00000000-0000-7000-8000-000000000002';

const meta = {
  title: 'Governance/OpenDraftDialog',
  component: OpenDraftDialog,
  args: { associationId, caseId: '00000000-0000-7000-8000-000000000c01', onOpened: fn(), onClose: fn() },
  // The refusal of missing settings links to the settings page, so the story needs a router.
  decorators: [
    function WithRouter(Story) {
      const [router] = useState(() =>
        createRouter({ routeTree: createRootRoute({ component: () => <Story /> }), history: createMemoryHistory({ initialEntries: ['/'] }) }),
      );
      return <RouterProvider router={router as never} />;
    },
  ],
} satisfies Meta<typeof OpenDraftDialog>;

export default meta;
type Story = StoryObj<typeof meta>;

const meetings = [{ id: '00000000-0000-7000-8000-00000000f001', title: 'Червневе засідання', held_at: '2026-06-10T15:00:00Z' }];

// Replaces the global fetch for one story: the reads answer like the contract, opening the draft is refused.
const stubApi = (items: typeof meetings) => () => {
  const original = globalThis.fetch;
  const json = (status: number, body: unknown) =>
    Promise.resolve(
      new Response(JSON.stringify(body), { status, headers: { 'Content-Type': status >= 400 ? 'application/problem+json' : 'application/json' } }),
    );
  globalThis.fetch = (input: RequestInfo | URL) => {
    const path = new URL(String(input), 'http://localhost').pathname;
    if (path.endsWith('/agenda-items')) {
      return json(409, {
        type: 'about:blank',
        title: 'Settings missing',
        status: 409,
        code: 'governance.settings_missing',
        errors: [{ pointer: '/meeting_form', detail: 'not set' }, { pointer: '/signers', detail: 'not set' }],
      });
    }
    if (path.endsWith('/meetings')) return json(200, { items, next_cursor: null });
    return json(200, { items: [], next_cursor: null });
  };
  return () => {
    globalThis.fetch = original;
  };
};

// The dialog is portalled to the body.
const dialog = (canvasElement: HTMLElement) => within(canvasElement.ownerDocument.body);

export const Empty: Story = {
  beforeEach: stubApi([]),
  play: async ({ canvasElement }) => {
    await expect(await dialog(canvasElement).findByLabelText(uk.openDraft.meetingTitle)).toBeVisible();
  },
};

export const Filled: Story = {
  beforeEach: stubApi(meetings),
  play: async ({ canvasElement }) => {
    await expect(await dialog(canvasElement).findByRole('option', { name: /Червневе засідання/ })).toBeInTheDocument();
  },
};

export const SettingsMissing: Story = {
  beforeEach: stubApi(meetings),
  play: async ({ canvasElement }) => {
    const body = dialog(canvasElement);
    await body.findByRole('option', { name: /Червневе засідання/ });
    await userEvent.click(body.getByRole('button', { name: uk.openDraft.submit }));
    await expect(await body.findByRole('link', { name: uk.openDraft.settingsLink })).toBeVisible();
  },
};
