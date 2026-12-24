import type { Meta, StoryObj } from '@storybook/react-vite';
import { useState } from 'react';
import { expect, fn, userEvent, within } from 'storybook/test';

import type { BoardMember, CaseDocument, DecisionSlot } from '@/api/gen/model';
import { Button } from '@/components/ui/button';

import { SlotCard } from './slot-card';
import { SlotForm } from './slot-form';

const associationId = '00000000-0000-7000-8000-000000000002';
const protocolId = '00000000-0000-7000-8000-00000000a001';
const documents = [{ id: '00000000-0000-7000-8000-00000000d001', file: { original_name: 'Пропозиція.pdf' } }] as CaseDocument[];
const members = [{ id: '00000000-0000-7000-8000-00000000b001', full_name: 'Тестовий Голова Правління' }] as BoardMember[];
const slot: DecisionSlot = {
  id: 's1',
  kind: 'amount',
  status: 'unconfirmed',
  values: [
    {
      id: 'v1',
      origin: 'ai',
      amount_kopiyky: 18450000,
      currency: 'UAH',
      text_value: null,
      date_value: null,
      date_end_value: null,
      person_member_id: null,
      source_document_id: null,
      source_fragment: null,
      assistant_turn_id: null,
      author_member_id: null,
      created_at: '2026-12-01T10:00:00Z',
    },
  ],
};

const meta = {
  title: 'Governance/SlotForm',
  component: SlotForm,
  args: { associationId, protocolId, revision: 7, documents, members, onClose: fn(), agendaItemId: '00000000-0000-7000-8000-00000000a101' },
} satisfies Meta<typeof SlotForm>;

export default meta;
type Story = StoryObj<typeof meta>;

// The dialog is portalled to the body.
const dialog = (canvasElement: HTMLElement) => within(canvasElement.ownerDocument.body);

const refuse = (status: number, code: string, pointers: string[] = []) => () => {
  const original = globalThis.fetch;
  globalThis.fetch = () =>
    Promise.resolve(
      new Response(JSON.stringify({ type: 'about:blank', title: 'Refused', status, code, errors: pointers.map((pointer) => ({ pointer, detail: '' })) }), {
        status,
        headers: { 'Content-Type': 'application/problem+json' },
      }),
    );
  return () => {
    globalThis.fetch = original;
  };
};

export const Add: Story = {
  play: async ({ canvasElement }) => {
    const body = dialog(canvasElement);
    await userEvent.selectOptions(await body.findByLabelText('Тип'), 'term');
    await expect(body.getByLabelText('Кінець строку')).toBeInTheDocument();
  },
};

export const InvalidFields: Story = {
  beforeEach: refuse(422, 'governance.slot_value_invalid', ['/value/amount_kopiyky', '/value/currency']),
  play: async ({ canvasElement }) => {
    const body = dialog(canvasElement);
    await userEvent.click(await body.findByRole('button', { name: 'Зберегти' }));
    await expect(await body.findByText('Вкажіть суму, більшу за нуль')).toBeVisible();
    await expect(body.getByText('Оберіть валюту')).toBeVisible();
  },
};

export const RevisionConflict: Story = {
  beforeEach: refuse(409, 'governance.draft_revision_conflict'),
  play: async ({ canvasElement }) => {
    const body = dialog(canvasElement);
    await userEvent.click(await body.findByRole('button', { name: 'Зберегти' }));
    await expect(await body.findByRole('button', { name: 'Оновити чернетку' })).toBeVisible();
  },
};

// How a page attaches the form: a button in the card's actions opens it.
export const CorrectFromCard: Story = {
  render: function Render(args) {
    const [open, setOpen] = useState(false);
    return (
      <div className="max-w-3xl overflow-hidden rounded-lg border bg-card">
        <SlotCard
          associationId={associationId}
          protocolId={protocolId}
          revision={args.revision}
          state="draft"
          slot={slot}
          documents={documents}
          members={members}
          actions={
            <Button size="sm" variant="outline" onClick={() => setOpen(true)}>
              Виправити
            </Button>
          }
        />
        {open && (
          <SlotForm
            associationId={associationId}
            protocolId={protocolId}
            revision={args.revision}
            documents={documents}
            members={members}
            slot={slot}
            onClose={() => setOpen(false)}
          />
        )}
      </div>
    );
  },
  play: async ({ canvasElement }) => {
    await userEvent.click(within(canvasElement).getByRole('button', { name: 'Виправити' }));
    // The card behind is labelled "Сума" too (hidden from assistive technology while the dialog is open).
    const form = within(await dialog(canvasElement).findByRole('dialog'));
    await expect(form.getByLabelText('Сума')).toHaveValue('184500,00');
  },
};
