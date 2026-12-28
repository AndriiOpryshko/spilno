import type { Meta, StoryObj } from '@storybook/react-vite';
import { expect, within } from 'storybook/test';

import type { ChangeHistoryEntry } from '@/api/gen/model';
import { uk } from '@/i18n/uk';
import { recordDecorator, stubRecord } from '@/test/record-story';

import { ChangeHistory } from './change-history';

const associationId = '00000000-0000-7000-8000-000000000003';
const t = uk.history;

const by = { changed_at: '2026-11-05T09:05:00Z', changed_by_name: 'Test User', changed_by_email: 'user-1@example.test', subject: null };
const items: ChangeHistoryEntry[] = [
  {
    ...by,
    id: 'h1',
    section: 'template',
    action: 'changed',
    subject: 'Тестовий шаблон',
    changes: [{ field: 'template_context', old: 'Тестовий опис.', new: `Перший рядок.\nДругий рядок: ${'довгийтекст'.repeat(12)}` }],
  },
  {
    ...by,
    id: 'h2',
    section: 'fund',
    action: 'created',
    changed_by_name: null,
    changed_by_email: null,
    changes: [
      { field: 'has_managing_company', old: null, new: 'true' },
      { field: 'contribution_kopiyky', old: null, new: '750' },
    ],
  },
  { ...by, id: 'h3', section: 'document', action: 'deleted', subject: 'test-scan.pdf', changes: [{ field: 'split_into', old: null, new: 'test-1.pdf; test-2.pdf' }] },
];

const meta = {
  title: 'Governance/ChangeHistory',
  component: ChangeHistory,
  args: { associationId },
  decorators: [recordDecorator],
} satisfies Meta<typeof ChangeHistory>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Mixed: Story = {
  beforeEach: stubRecord(associationId, 'auditor', { items, next_cursor: 'next' }),
  play: async ({ canvasElement }) => {
    await expect(await within(canvasElement).findByRole('heading', { level: 3, name: t.split })).toBeInTheDocument();
    // A long unbroken word wraps on the narrowest phone.
    canvasElement.style.width = '320px';
    await expect(canvasElement.scrollWidth).toBeLessThanOrEqual(320);
  },
};

export const Empty: Story = {
  beforeEach: stubRecord(associationId, 'member', { items: [], next_cursor: null }),
  play: async ({ canvasElement }) => {
    await expect(await within(canvasElement).findByText(t.empty)).toBeInTheDocument();
  },
};

export const Failed: Story = {
  beforeEach: () => {
    const original = globalThis.fetch;
    globalThis.fetch = () => Promise.resolve(new Response('', { status: 500 }));
    return () => {
      globalThis.fetch = original;
    };
  },
  play: async ({ canvasElement }) => {
    await expect(await within(canvasElement).findByRole('alert')).toBeInTheDocument();
  },
};
