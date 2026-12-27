import type { Meta, StoryObj } from '@storybook/react-vite';
import { expect, userEvent, within } from 'storybook/test';

import { uk } from '@/i18n/uk';
import { recordDecorator, stubRecord } from '@/test/record-story';

import { AssociationDataForm } from './association-data-form';

const id = '00000000-0000-7000-8000-000000000002';
const t = uk.associationData;

const meta = {
  title: 'Identity/AssociationDataForm',
  component: AssociationDataForm,
  args: { associationId: id },
  decorators: [recordDecorator],
} satisfies Meta<typeof AssociationDataForm>;

export default meta;
type Story = StoryObj<typeof meta>;

const card = { id, name: 'ОСББ «Тест»', edrpou: '12345678', address: 'вул. Тестова, 1', state: 'connected', head_full_name: null, connected_by_hand: false, history: [] };
const stubFetch = (position: 'member' | 'auditor') => stubRecord(id, position, card, ['/edrpou']);

export const Editable: Story = {
  beforeEach: stubFetch('member'),
  play: async ({ canvasElement }) => {
    await expect(await within(canvasElement).findByRole('button', { name: t.save })).toBeEnabled();
  },
};

export const ReadOnly: Story = {
  beforeEach: stubFetch('auditor'),
  play: async ({ canvasElement }) => {
    await expect(await within(canvasElement).findByLabelText(t.name)).toBeDisabled();
    await expect(within(canvasElement).queryByRole('button', { name: t.save })).not.toBeInTheDocument();
  },
};

export const FieldErrors: Story = {
  beforeEach: stubFetch('member'),
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.click(await canvas.findByRole('button', { name: t.save }));
    await expect(await canvas.findByText(uk.applications.filing.fieldErrors.edrpou as string)).toBeInTheDocument();
  },
};
