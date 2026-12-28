import type { Decorator, Meta, StoryObj } from '@storybook/react-vite';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRouter, RouterProvider } from '@tanstack/react-router';
import { useState } from 'react';
import { expect, userEvent, waitFor, within } from 'storybook/test';

import { uk } from '@/i18n/uk';
import { routeTree } from '@/routeTree.gen';

// «Протоколи» and «Новий протокол» through the real route tree over a fake API.
const t = uk.protocols;
const d = uk.protocols.dialog;
const association = '00000000-0000-7000-8000-000000000001';
const member = '00000000-0000-7000-8000-00000000b001';

const protocol = (n: number, state: string, names: string[]) => ({
  id: `00000000-0000-7000-8000-00000000090${n}`,
  meeting_id: '00000000-0000-7000-8000-000000000f01',
  meeting_date: `2027-01-1${n}`,
  state,
  revision: 1,
  number: state === 'signed' ? 4 : null,
  created_at: `2026-12-2${n}T10:00:00Z`,
  case_titles: [],
  agenda_subjects: names,
});

const json = (status: number, body: unknown) =>
  Promise.resolve(new Response(JSON.stringify(body), { status, headers: { 'Content-Type': status >= 400 ? 'application/problem+json' : 'application/json' } }));

const withApi: Decorator = (_, { parameters }) => <App items={parameters.items as ReturnType<typeof protocol>[]} unread={parameters.unread as boolean | undefined} />;

// `unread`: the accepted list has changed, and the new one cannot be read.
function App({ items, unread }: { items: ReturnType<typeof protocol>[]; unread?: boolean }) {
  const [app] = useState(() => {
    let changed = false;
    window.fetch = (input, init) => {
      const url = new URL(String(input), 'http://localhost').pathname;
      if (url.endsWith('/identity/session')) return json(200, { account_id: member, email: 'user-1@example.test', is_operator: false });
      if (url.endsWith('/identity/memberships')) {
        return json(200, { items: [{ association_id: association, association_name: 'ОСББ «Приклад»', association_state: 'connected', board_member_id: member, position: 'member' }], next_cursor: null });
      }
      if (url.endsWith('/board-members')) return json(200, { items: [{ id: member, full_name: 'Тестова Особа' }], next_cursor: null });
      if (init?.method === 'POST' && unread) {
        changed = true;
        return json(409, { status: 409, code: 'governance.renumbering_changed' });
      }
      if (changed && url.endsWith('/protocols/renumbering')) return json(500, { status: 500, code: 'system.internal' });
      if (init?.method === 'POST') {
        return json(409, { status: 409, code: 'governance.settings_missing', errors: [{ pointer: '/meeting_form', detail: 'not set' }] });
      }
      if (url.endsWith('/protocols/renumbering')) {
        return json(200, {
          out_of_order: true,
          items: [
            { protocol_id: items[1]?.id, protocol_revision: 1, meeting_date: '2027-01-12', old_number: 5, new_number: 6, signed: false, paper_number: null },
            { protocol_id: items[0]?.id, protocol_revision: 1, meeting_date: '2027-01-13', old_number: 6, new_number: 7, signed: false, paper_number: null },
          ],
        });
      }
      if (url.endsWith('/registry/decisions')) return json(200, { items: [], next_cursor: null });
      // A searched list finds nothing.
      const params = new URL(String(input), 'http://localhost').searchParams;
      const searched = params.has('subject') || params.has('state');
      return json(200, { items: searched ? [] : items, next_cursor: null });
    };
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const router = createRouter({ routeTree, context: { queryClient }, history: createMemoryHistory({ initialEntries: [`/o/${association}/protocols`] }) });
    return { queryClient, router };
  });
  return (
    <QueryClientProvider client={app.queryClient}>
      <RouterProvider router={app.router} />
    </QueryClientProvider>
  );
}

// The routes are lazy chunks: the first one of a cold run takes longer than the default second.
const coldStart = { timeout: 5000 };
const realFetch = window.fetch;
const meta = {
  title: 'Governance/Protocols',
  component: App,
  decorators: [withApi],
  beforeEach: () => () => void (window.fetch = realFetch),
} satisfies Meta<typeof App>;

export default meta;
type Story = StoryObj;

const items = [protocol(3, 'draft', ['Заміна насоса', 'Ремонт під’їзду']), protocol(2, 'withdrawn', ['Ліфт']), protocol(1, 'signed', [])];

export const List: Story = {
  parameters: { items },
  play: async ({ canvasElement }) => {
    await expect(await within(canvasElement).findByRole('link', { name: /Заміна насоса/ }, coldStart)).toBeVisible();
  },
};

export const Empty: Story = {
  parameters: { items: [] },
  play: async ({ canvasElement }) => {
    await expect(await within(canvasElement).findByText(t.empty, undefined, coldStart)).toBeVisible();
  },
};

export const RenumberDialog: Story = {
  parameters: { items },
  play: async ({ canvasElement }) => {
    const button = await within(canvasElement).findByRole('button', { name: uk.protocolPage.renumber.action }, coldStart);
    await waitFor(() => expect(button).toBeEnabled());
    await userEvent.click(button);
    const dialog = within(await within(canvasElement.ownerDocument.body).findByRole('dialog', { name: uk.protocolPage.renumber.title }));
    await expect(dialog.getByRole('button', { name: uk.protocolPage.renumber.confirm })).toBeEnabled();
  },
};

export const RenumberListUnread: Story = {
  parameters: { items, unread: true },
  play: async (context) => {
    await RenumberDialog.play!(context);
    const dialog = within(await within(context.canvasElement.ownerDocument.body).findByRole('dialog', { name: uk.protocolPage.renumber.title }));
    await userEvent.click(dialog.getByRole('button', { name: uk.protocolPage.renumber.confirm }));
    await expect(await dialog.findByRole('button', { name: uk.association.retry })).toBeVisible();
    await expect(dialog.queryByRole('button', { name: uk.protocolPage.renumber.confirm })).not.toBeInTheDocument();
  },
};

export const SearchAndTabs: Story = {
  parameters: { items },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await canvas.findByRole('link', { name: /Заміна насоса/ }, coldStart);
    await userEvent.type(canvas.getByLabelText(uk.registry.filters.subject), 'покрівля');
    await userEvent.click(canvas.getByRole('button', { name: uk.registry.filters.submit }));
    await expect(await canvas.findByText(uk.registry.noMatch)).toBeVisible();
    await userEvent.click(canvas.getByRole('tab', { name: t.tabs.signed }));
    await expect(await canvas.findByText(uk.registry.noMatch, undefined, coldStart)).toBeVisible();
    await expect(canvas.getByLabelText(uk.registry.filters.subject)).toHaveValue('покрівля');
  },
};

export const Status: Story = {
  parameters: { items },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await canvas.findByRole('link', { name: /Заміна насоса/ }, coldStart);
    await userEvent.selectOptions(canvas.getByLabelText(uk.registry.filters.state), 'signed');
    await userEvent.click(canvas.getByRole('button', { name: uk.registry.filters.submit }));
    await expect(await canvas.findByText(uk.registry.noMatch)).toBeVisible();
    await userEvent.click(canvas.getByRole('tab', { name: t.tabs.signed }));
    await expect(await canvas.findByText(uk.registry.empty, undefined, coldStart)).toBeVisible();
    await expect(canvas.queryByLabelText(uk.registry.filters.state)).not.toBeInTheDocument();
  },
};

// The dialog is portalled to the body.
export const NewProtocol: Story = {
  parameters: { items },
  play: async ({ canvasElement }) => {
    await userEvent.click(await within(canvasElement).findByRole('button', { name: t.new }, coldStart));
    const body = within(canvasElement.ownerDocument.body);
    await userEvent.type(await body.findByLabelText(d.date), '2027-01-13');
    await expect(body.getByRole('link', { name: d.sameDateOpen })).toBeVisible();
  },
};

export const SettingsMissing: Story = {
  parameters: { items: [] },
  play: async ({ canvasElement }) => {
    await userEvent.click(await within(canvasElement).findByRole('button', { name: t.new }, coldStart));
    const body = within(canvasElement.ownerDocument.body);
    await userEvent.type(await body.findByLabelText(d.date), '2027-01-13');
    await userEvent.click(body.getByRole('button', { name: d.submit }));
    await expect(await body.findByRole('link', { name: d.settingsLink })).toBeVisible();
  },
};
