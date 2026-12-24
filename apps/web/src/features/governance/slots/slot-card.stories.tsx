import type { Meta, StoryObj } from '@storybook/react-vite';
import { expect, userEvent, within } from 'storybook/test';

import type { BoardMember, CaseDocument, DecisionSlot, SlotValue } from '@/api/gen/model';

import { SlotCard } from './slot-card';

const documentId = '00000000-0000-7000-8000-00000000d001';
const memberId = '00000000-0000-7000-8000-00000000b001';

const value = (over: Partial<SlotValue>): SlotValue => ({
  id: 'v1',
  origin: 'ai',
  amount_kopiyky: null,
  currency: null,
  text_value: null,
  date_value: null,
  date_end_value: null,
  person_member_id: null,
  source_document_id: null,
  source_fragment: null,
  assistant_turn_id: null,
  author_member_id: null,
  created_at: '2026-12-01T10:00:00Z',
  ...over,
});

const slot: DecisionSlot = {
  id: 's1',
  kind: 'amount',
  status: 'unconfirmed',
  values: [
    value({ id: 'v2', amount_kopiyky: 18450000, currency: 'UAH', source_document_id: documentId, source_fragment: 'Всього до сплати 184 500 грн' }),
    value({ id: 'v1', origin: 'human', amount_kopiyky: 17900000, currency: 'UAH' }),
  ],
};

const meta = {
  title: 'Governance/SlotCard',
  component: SlotCard,
  args: {
    associationId: '00000000-0000-7000-8000-000000000002',
    protocolId: '00000000-0000-7000-8000-00000000a001',
    revision: 7,
    state: 'draft',
    slot,
    documents: [{ id: documentId, file: { original_name: 'Пропозиція.pdf' } }] as CaseDocument[],
    members: [{ id: memberId, full_name: 'Тестовий Голова Правління' }] as BoardMember[],
  },
  decorators: [(Story) => <div className="max-w-3xl overflow-hidden rounded-lg border bg-card">{Story()}</div>],
} satisfies Meta<typeof SlotCard>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Unconfirmed: Story = {};

export const Confirmed: Story = {
  args: {
    slot: { ...slot, status: 'confirmed', confirmation: { slot_value_id: 'v2', protocol_revision: 6, confirmed_by_member_id: memberId, created_at: '2026-12-02T10:00:00Z' } },
  },
};

// A newer value beside the confirmed one: the confirmed one stays current (AC-28b).
export const NeedsReview: Story = {
  args: {
    slot: { ...slot, status: 'needs_review', confirmation: { slot_value_id: 'v1', protocol_revision: 6, confirmed_by_member_id: memberId, created_at: '2026-12-02T10:00:00Z' } },
  },
};

export const ReadOnly: Story = {
  args: { state: 'ready_for_signing' },
  play: async ({ canvasElement }) => {
    await expect(within(canvasElement).queryByRole('button')).not.toBeInTheDocument();
  },
};

export const RevisionConflict: Story = {
  beforeEach: () => {
    const original = globalThis.fetch;
    globalThis.fetch = () =>
      Promise.resolve(
        new Response(JSON.stringify({ type: 'about:blank', title: 'Conflict', status: 409, code: 'governance.draft_revision_conflict' }), {
          status: 409,
          headers: { 'Content-Type': 'application/problem+json' },
        }),
      );
    return () => {
      globalThis.fetch = original;
    };
  },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.click(canvas.getAllByRole('button', { name: /Підтвердити/ })[0]!);
    await expect(await canvas.findByRole('alert')).toHaveTextContent('Чернетку змінено');
    await expect(canvas.getByRole('button', { name: 'Оновити чернетку' })).toBeInTheDocument();
  },
};
