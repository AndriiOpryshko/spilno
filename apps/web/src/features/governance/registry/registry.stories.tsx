import type { Decorator, Meta, StoryObj } from '@storybook/react-vite';
import { createMemoryHistory, createRootRoute, createRouter, RouterProvider } from '@tanstack/react-router';
import { expect, userEvent, within } from 'storybook/test';

import { getDownloadFileUrl } from '@/api/gen/endpoints/governance/governance';
import type { FileRef, SignedProtocol } from '@/api/gen/model';
import { uk } from '@/i18n/uk';

import { emptyFilters } from './filters';
import { RegistryFilters } from './registry-filters';
import { RegistryResults } from './registry-results';
import { EmptyRegistry } from './registry-screen';
import { SignedProtocolView } from './signed-protocol-view';

const association = '00000000-0000-7000-8000-000000000001';
const member = '00000000-0000-7000-8000-00000000b001';

// Links need a router; the story itself is the root route's component.
const withRouter: Decorator = (Story) => {
  const router = createRouter({
    routeTree: createRootRoute({ component: () => <Story /> }),
    history: createMemoryHistory({ initialEntries: ['/'] }),
  });
  return <RouterProvider router={router} />;
};

const decision = (n: number, subject: string, counterparty: string | null, amount: number | null) => ({
  protocol_id: `00000000-0000-7000-8000-000000000e${n}`,
  agenda_item_id: `00000000-0000-7000-8000-0000000010${n}`,
  number: n,
  paper_number: n,
  meeting_date: '2026-11-05',
  subject,
  counterparty,
  amount_kopiyky: amount,
  currency: amount === null ? null : ('UAH' as const),
});

const items = [decision(14, 'Про затвердження договору на гідроізоляцію покрівлі', 'ТОВ Тест Покрівля', 18450000), decision(12, 'Про заміну лічильників води', 'ФОП Тест Лічильник', 4200000)];

const resultsMeta = {
  title: 'Governance/Registry',
  component: RegistryResults,
  decorators: [withRouter],
  args: { associationId: association, items, hasMore: true, onMore: () => {} },
} satisfies Meta<typeof RegistryResults>;

export default resultsMeta;
type Story = StoryObj<typeof resultsMeta>;

export const Results: Story = {
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(canvas.getByRole('link', { name: /гідроізоляцію/ })).toBeVisible();
    await expect(canvas.getByRole('button', { name: 'Показати ще' })).toBeVisible();
  },
};

export const LastPage: Story = {
  args: { hasMore: false },
  play: async ({ canvasElement }) => {
    await expect(within(canvasElement).queryByRole('button')).not.toBeInTheDocument();
  },
};

export const Empty: Story = {
  render: () => <EmptyRegistry filtered={false} />,
  play: async ({ canvasElement }) => {
    await expect(within(canvasElement).getByText(/немає підписаних протоколів/)).toBeVisible();
  },
};

export const NothingFound: Story = {
  render: () => <EmptyRegistry filtered />,
  play: async ({ canvasElement }) => {
    await expect(within(canvasElement).getByText('Нічого не знайдено')).toBeVisible();
  },
};

export const RefusedFilters: Story = {
  render: () => <RegistryFilters values={{ ...emptyFilters, amountFrom: '3000', amountTo: '10' }} onChange={() => {}} onSubmit={() => {}} invalid={new Set(['amountFrom', 'amountTo'])} />,
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    const from = canvas.getByLabelText(/Сума від/);
    await expect(from).toHaveAttribute('aria-invalid', 'true');
    await expect(from).toHaveAccessibleDescription(/\S/);
    await expect(canvas.getByLabelText(/Контрагент/)).not.toHaveAttribute('aria-invalid');
  },
};

const file = (id: string, name: string): FileRef => ({
  id,
  original_name: name,
  media_type: 'application/pdf',
  size_bytes: 91234,
  sha256: '2c26b46b68ffc68ff99b453c1d30413413422d706483bfa0f98a5e886266e7ae',
  uploaded_by_member_id: member,
  created_at: '2026-11-01T12:00:04Z',
});

const itemId = '00000000-0000-7000-8000-000000001001';
const facts = {
  signed_scan: file('00000000-0000-7000-8000-000000000704', 'protocol-14-signed.pdf'),
  present_member_ids: [member],
  item_votes: [{ agenda_item_id: itemId, votes_for: 3, votes_against: 0, votes_abstained: 0 }],
  has_handwritten_corrections: true,
  corrections_note: 'У пункті 1 виправлено номер рахунку від руки, підписано всіма присутніми',
  entered_by_member_id: member,
  entered_at: '2026-11-06T08:00:00Z',
};
const signed: SignedProtocol = {
  protocol_id: '00000000-0000-7000-8000-000000000e14',
  number: 14,
  paper_number: 14,
  meeting_date: '2026-11-05',
  association: { name: 'ОСББ «Тестове»', code: '00000000', address: 'вул. Тестова, 1', phone: null, email: 'board@example.test', iban: null, bank: null },
  board: [{ id: member, full_name: 'Тестова Особа' }],
  chair_member_id: member,
  items: [{ id: itemId, position: 1, subject: 'Про затвердження договору на гідроізоляцію покрівлі', report: '', motion: '', decision: 'Затвердити договір на гідроізоляцію покрівлі з ТОВ Тест Покрівля.' }],
  documents: [{ id: '00000000-0000-7000-8000-000000000d02', file: file('00000000-0000-7000-8000-000000000702', 'rakhunok-123.pdf') }],
  print_copy: {
    id: '00000000-0000-7000-8000-000000001301',
    protocol_revision: 9,
    number: 14,
    file: file('00000000-0000-7000-8000-000000000703', 'protocol-14.pdf'),
    requested_by_member_id: member,
    created_at: '2026-11-01T12:00:04Z',
    voided_at: null,
  },
  versions: [{ id: '00000000-0000-7000-8000-000000001501', reason: null, meeting_facts: facts }],
  poll_history: [
    {
      id: '00000000-0000-7000-8000-000000001401',
      round_number: 1,
      protocol_revision: 8,
      label: 'Попереднє внутрішнє опитування правління — не є голосуванням засідання і не замінює його',
      opened_by_member_id: member,
      created_at: '2026-10-27T11:00:00Z',
      closed_at: '2026-10-27T12:00:00Z',
      closed_by_member_id: member,
      members_not_voted: null,
      items: [{ agenda_item_id: itemId, tally: { for: 3, against: 1, abstain: 1 }, votes: [] }],
    },
  ],
};

export const SignedView: Story = {
  render: () => <SignedProtocolView associationId={association} protocol={signed} canEdit={false} />,
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(canvas.getByRole('heading', { level: 1, name: /14/ })).toBeVisible();
    await expect(canvas.getByRole('link', { name: /protocol-14-signed\.pdf/ })).toHaveAttribute('href', getDownloadFileUrl(association, '00000000-0000-7000-8000-000000000704'));
    await expect(canvas.getByText(/не є голосуванням засідання/)).toBeVisible();
    await expect(canvas.queryByRole('textbox')).not.toBeInTheDocument();
    await expect(canvas.queryByRole('button')).not.toBeInTheDocument();
  },
};

// Renumbered and corrected: both numbers and the earlier version with the reason that replaced it (AC-136, AC-139).
const corrected: SignedProtocol = {
  ...signed,
  number: 15,
  versions: [
    { id: '00000000-0000-7000-8000-000000001502', reason: 'Помилка в голосах', meeting_facts: { ...facts, item_votes: [{ agenda_item_id: itemId, votes_for: 2, votes_against: 1, votes_abstained: 0 }] } },
    ...signed.versions,
  ],
};
const history: Story = {
  render: () => <SignedProtocolView associationId={association} protocol={corrected} />,
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(canvas.getByRole('heading', { name: uk.registry.signed.history })).toBeVisible();
    await expect(canvas.getByText(uk.registry.paper(14))).toBeVisible();
    await expect(canvas.getByText(uk.registry.signed.replaced('Помилка в голосах'))).toBeVisible();
  },
};
export const SignedWithHistory = history;

const phone = { parameters: { viewport: { options: { phone: { name: 'Phone 360', styles: { width: '360px', height: '740px' } } } } }, globals: { viewport: { value: 'phone' } } };

// The correction form at 360 px: it starts from the current facts and scrolls.
export const CorrectionForm: Story = {
  ...history,
  ...phone,
  play: async ({ canvasElement }) => {
    await userEvent.click(within(canvasElement).getByRole('button', { name: uk.signedCopy.correct }));
    const dialog = await within(canvasElement.ownerDocument.body).findByRole('dialog', { name: uk.signedCopy.correct });
    await expect(within(dialog).getByRole('checkbox', { name: 'Тестова Особа' })).toBeChecked();
    await userEvent.click(within(dialog).getByRole('button', { name: uk.signedCopy.save }));
    await expect(within(dialog).getByText(uk.signedCopy.reasonMissing)).toBeVisible();
    await expect(dialog.scrollWidth).toBeLessThanOrEqual(dialog.clientWidth);
  },
};
