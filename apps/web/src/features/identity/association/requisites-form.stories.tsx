import type { Meta, StoryObj } from '@storybook/react-vite';
import { expect, userEvent, within } from 'storybook/test';

import { uk } from '@/i18n/uk';
import { recordDecorator, stubRecord } from '@/test/record-story';

import { RequisitesForm } from './requisites-form';

const id = '00000000-0000-7000-8000-000000000002';
const t = uk.requisites;
const empty = { phone: null, email: null, iban: null, bank_name: null };
const filled = { phone: '+380000000000', email: 'board@example.test', iban: 'UA983000000000000000000000001', bank_name: 'Тестовий банк' };

const meta = {
  title: 'Identity/RequisitesForm',
  component: RequisitesForm,
  args: { associationId: id },
  decorators: [recordDecorator],
} satisfies Meta<typeof RequisitesForm>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Empty: Story = {
  beforeEach: stubRecord(id, 'member', empty),
  play: async ({ canvasElement }) => {
    await expect(await within(canvasElement).findByLabelText(t.iban)).toHaveValue('');
  },
};

export const Filled: Story = {
  beforeEach: stubRecord(id, 'member', filled),
  play: async ({ canvasElement }) => {
    await expect(await within(canvasElement).findByLabelText(t.iban)).toHaveValue(filled.iban);
  },
};

export const ReadOnly: Story = {
  beforeEach: stubRecord(id, 'auditor', filled),
  play: async ({ canvasElement }) => {
    await expect(await within(canvasElement).findByLabelText(t.phone)).toBeDisabled();
    await expect(within(canvasElement).queryByRole('button', { name: uk.associationData.save })).not.toBeInTheDocument();
  },
};

export const FieldErrors: Story = {
  beforeEach: stubRecord(id, 'member', filled, ['/iban', '/phone']),
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.click(await canvas.findByRole('button', { name: uk.associationData.save }));
    await expect(await canvas.findByText(t.fieldErrors.iban)).toBeInTheDocument();
    await expect(canvas.getByText(t.fieldErrors.phone)).toBeInTheDocument();
  },
};
