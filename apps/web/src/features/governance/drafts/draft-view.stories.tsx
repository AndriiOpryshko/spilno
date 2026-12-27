import type { Decorator, Meta, StoryObj } from '@storybook/react-vite';
import { createMemoryHistory, createRootRoute, createRouter, RouterProvider } from '@tanstack/react-router';
import { expect, within } from 'storybook/test';

import type { BoardMember, Protocol } from '@/api/gen/model';
import { uk } from '@/i18n/uk';

import { DraftView } from './draft-view';

const associationId = '00000000-0000-7000-8000-000000000002';
const protocolId = '00000000-0000-7000-8000-00000000a001';
const memberId = '00000000-0000-7000-8000-00000000b001';

// Links need a router; the story itself is the root route's component.
const withRouter: Decorator = (Story) => {
  const router = createRouter({
    routeTree: createRootRoute({ component: () => <Story /> }),
    history: createMemoryHistory({ initialEntries: ['/'] }),
  });
  return <RouterProvider router={router} />;
};

const empty: Protocol = {
  id: protocolId,
  meeting: { id: '00000000-0000-7000-8000-000000000f01', held_at: '2026-11-05T16:00:00Z', meeting_date: '2026-11-05', chair_board_member_id: null },
  state: 'draft',
  revision: 1,
  number: null,
  copied_from_protocol_id: null,
  created_by_member_id: memberId,
  created_at: '2026-10-27T10:00:00Z',
  roster_in_force: [],
  agenda_items: [],
  documents: [],
  before_pdf: [],
  poll_rounds: [],
  print_copies: [],
  transitions: [],
};

const filled: Protocol = {
  ...empty,
  meeting: { ...empty.meeting, chair_board_member_id: memberId },
  roster_in_force: [{ id: memberId, full_name: 'Тестовий Голова Правління' } as BoardMember],
  agenda_items: [
    {
      id: '00000000-0000-7000-8000-00000000a101',
      position: 1,
      case_id: null,
      subject: 'Про гідроізоляцію покрівлі',
      description: null,
      documents: [],
      fragments: [],
      wording_author_member_id: null,
      wording_revised_at: '2026-10-27T10:00:00Z',
      slots: [
        {
          id: '00000000-0000-7000-8000-000000001101',
          kind: 'amount',
          status: 'unconfirmed',
          values: [
            {
              id: '00000000-0000-7000-8000-000000001201',
              origin: 'human',
              amount_kopiyky: 18450000,
              currency: 'UAH',
              text_value: null,
              date_value: null,
              date_end_value: null,
              person_member_id: null,
              source_document_id: null,
              source_fragment: null,
              assistant_turn_id: null,
              author_member_id: memberId,
              created_at: '2026-10-27T10:00:00Z',
            },
          ],
        },
      ],
    },
  ],
  documents: [{ id: '00000000-0000-7000-8000-000000000d02', file: { id: '00000000-0000-7000-8000-000000000702', original_name: 'rakhunok-123.pdf' } }] as Protocol['documents'],
};

// Replaces the global fetch for one story: the protocol read answers like the contract, or fails.
const stubApi = (protocol: Protocol | 'fail') => () => {
  const original = globalThis.fetch;
  globalThis.fetch = (input: RequestInfo | URL) => {
    const path = new URL(String(input), 'http://localhost').pathname;
    const ok = (body: unknown) => Promise.resolve(new Response(JSON.stringify(body), { status: 200, headers: { 'Content-Type': 'application/json' } }));
    if (path.endsWith('/identity/memberships')) return ok({ items: [], next_cursor: null });
    return protocol === 'fail' ? Promise.resolve(new Response('boom', { status: 500 })) : ok(protocol);
  };
  return () => {
    globalThis.fetch = original;
  };
};

const meta = {
  title: 'Governance/DraftView',
  component: DraftView,
  decorators: [withRouter],
  args: { associationId, protocolId },
} satisfies Meta<typeof DraftView>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Empty: Story = {
  beforeEach: stubApi(empty),
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(await canvas.findByText(uk.draft.agendaEmpty)).toBeVisible();
    await expect(canvas.getByText(uk.draft.noDocuments)).toBeVisible();
  },
};

export const Filled: Story = {
  beforeEach: stubApi(filled),
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(await canvas.findByText(uk.draft.noWording)).toBeVisible();
    await expect(canvas.getByRole('button', { name: uk.draft.addSlotTo(1) })).toBeVisible();
    await expect(canvas.getByRole('link', { name: /rakhunok-123\.pdf/ })).toBeVisible();
  },
};

export const LoadError: Story = {
  beforeEach: stubApi('fail'),
  play: async ({ canvasElement }) => {
    await expect(await within(canvasElement).findByRole('alert')).toHaveTextContent(uk.association.requestFailed);
  },
};
