import type { Meta, StoryObj } from '@storybook/react-vite';
import { expect, userEvent, within } from 'storybook/test';

import { uk } from '@/i18n/uk';
import { recordDecorator, stubRecord } from '@/test/record-story';

import { FundForm } from './fund-form';

const id = '00000000-0000-7000-8000-000000000002';
const documentId = '00000000-0000-7000-8000-00000000d001';
const t = uk.fund;
const empty = {
  name: null,
  iban: null,
  bank_name: null,
  contribution_kopiyky: null,
  service_fee_kopiyky: null,
  agreement_signed_on: null,
  managing_company_name: null,
  managing_company_edrpou: null,
  contract_document_id: null,
  agreement_document_id: null,
  contract_id: null,
};
const filled = {
  ...empty,
  name: 'Фонд «Тест»',
  iban: 'UA983000000000000000000000001',
  bank_name: 'Тестовий банк',
  contribution_kopiyky: 750,
  service_fee_kopiyky: 1234500,
  agreement_signed_on: '2027-01-12',
  managing_company_name: 'ТОВ «Тестова компанія»',
  managing_company_edrpou: '12345678',
  contract_document_id: documentId,
};

const meta = {
  title: 'Finance/FundForm',
  component: FundForm,
  args: { associationId: id },
  decorators: [recordDecorator],
} satisfies Meta<typeof FundForm>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Empty: Story = {
  beforeEach: stubRecord(id, 'member', empty),
  play: async ({ canvasElement }) => {
    await expect(await within(canvasElement).findByLabelText(t.name)).toHaveValue('');
    await expect(within(canvasElement).getAllByRole('button', { name: t.pick })).toHaveLength(2);
  },
};

export const Filled: Story = {
  beforeEach: stubRecord(id, 'member', filled),
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(await canvas.findByRole('link', { name: 'contract.pdf' })).toBeInTheDocument();
    await expect(canvas.getByLabelText(t.contribution)).toHaveValue('7,50');
  },
};

export const ReadOnly: Story = {
  beforeEach: stubRecord(id, 'auditor', filled),
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(await canvas.findByLabelText(t.name)).toBeDisabled();
    for (const name of [uk.associationData.save, t.pick, t.change, t.remove]) await expect(canvas.queryByRole('button', { name })).not.toBeInTheDocument();
  },
};

export const FieldErrors: Story = {
  beforeEach: stubRecord(id, 'member', filled, ['/iban', '/service_fee_kopiyky', '/contract_document_id']),
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.click(await canvas.findByRole('button', { name: uk.associationData.save }));
    await expect(await canvas.findByText(t.fieldErrors.iban)).toBeInTheDocument();
    await expect(canvas.getByText(t.fieldErrors.service_fee_kopiyky)).toBeInTheDocument();
    await expect(canvas.getByText(t.fieldErrors.contract_document_id)).toBeInTheDocument();
  },
};
