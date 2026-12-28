import type { Decorator, Meta, StoryObj } from '@storybook/react-vite';
import { createMemoryHistory, createRootRoute, createRouter, RouterProvider } from '@tanstack/react-router';
import { expect, userEvent, within } from 'storybook/test';

import type { AgendaItem, BoardMember, DocumentCard, LibraryDocument, Membership, PrintCopy, ProposedQuestion, Protocol, ProtocolRenumbering } from '@/api/gen/model';
import { uk } from '@/i18n/uk';
import { membershipsOf } from '@/test/memberships';

import { ProtocolPage } from './protocol-page';

const t = uk.protocolPage;
const associationId = '00000000-0000-7000-8000-000000000002';
const protocolId = '00000000-0000-7000-8000-00000000a001';
const memberId = '00000000-0000-7000-8000-00000000b001';
const documentId = '00000000-0000-7000-8000-00000000d001';
const linkId = '00000000-0000-7000-8000-00000000e001';
const templateId = '00000000-0000-7000-8000-000000001901';

// Links need a router; the story itself is the root route's component.
const withRouter: Decorator = (Story) => {
  const router = createRouter({ routeTree: createRootRoute({ component: () => <Story /> }), history: createMemoryHistory({ initialEntries: ['/'] }) });
  return <RouterProvider router={router} />;
};

const amount = (kopiyky: number | null) => ({ amount_kopiyky: kopiyky, confirmed_by_member_id: null, confirmed_at: null });
const card: DocumentCard = {
  revision: 2,
  kind: 'estimate',
  number: '14',
  document_date: '2027-01-08',
  counterparty: 'ТОВ «Приклад-Сервіс»', counterparty_code: null,
  subject: null,
  due_text: null,
  description: null,
  currency: 'UAH',
  net: amount(4275000),
  vat: amount(855000),
  total: amount(5130000),
  amounts_state: 'needs_review',
  reading_id: null,
};
const document: LibraryDocument = {
  id: documentId,
  file: { id: '00000000-0000-7000-8000-000000000702', original_name: 'koshtorys-14.pdf', media_type: 'application/pdf', size_bytes: 10, sha256: 'x', uploaded_by_member_id: memberId, created_at: '2027-01-08T10:00:00Z' },
  card,
  used_in: [],
  created_by_member_id: memberId,
  created_at: '2027-01-08T10:00:00Z',
};
const item: AgendaItem = {
  id: '00000000-0000-7000-8000-00000000a101',
  position: 1,
  case_id: null,
  subject: 'Заміна циркуляційного насоса',
  description: 'Старий насос у котельні вийшов з ладу.',
  documents: [
    {
      id: linkId,
      document,
      changed_amounts: [{ amount: 'total', previous_kopiyky: 4500000 }],
    },
  ],
report_fragments: [],
  motion_fragments: [],
  proposal: null,
  outdated_proposal: false,
  fragments: [{ text: 'Затвердити кошторис на суму ' }, { document: linkId, field: 'total' }, { text: '.' }],
  wording_author_member_id: memberId,
  wording_revised_at: '2027-01-09T10:00:00Z',
  slots: [],
};

const empty: Protocol = {
  id: protocolId,
  meeting: { id: '00000000-0000-7000-8000-000000000f01', held_at: '2027-01-12T10:00:00Z', meeting_date: '2027-01-12', chair_board_member_id: null },
  state: 'draft',
  proposing_available: false,
  revision: 1,
  number: null,
  copied_from_protocol_id: null,
  created_by_member_id: memberId,
  created_at: '2027-01-09T10:00:00Z',
  roster_in_force: [],
  agenda_items: [{ ...item, subject: null, description: null, documents: [], fragments: [] }],
  documents: [],
  before_pdf: [{ kind: 'chair_missing', blocking: true, agenda_item_id: null, item_document_id: null }],
  poll_rounds: [],
  print_copies: [],
  transitions: [],
};

const filled: Protocol = {
  ...empty,
  meeting: { ...empty.meeting, chair_board_member_id: memberId },
  roster_in_force: [{ id: memberId, full_name: 'Тестова Особа 1' } as BoardMember],
  agenda_items: [item, { ...item, id: '00000000-0000-7000-8000-00000000a102', position: 2, subject: null, description: null, documents: [], fragments: [{ text: 'Виплатити аванс 15 000 грн.' }] }],
  before_pdf: [
    { kind: 'amounts_unconfirmed', blocking: true, agenda_item_id: item.id, item_document_id: linkId },
    { kind: 'typed_amount', blocking: false, agenda_item_id: '00000000-0000-7000-8000-00000000a102', item_document_id: null },
  ],
};

// Replaces the global fetch for one story: the reads answer like the contract, or the protocol read fails.
const stubApi = (protocol: Protocol | 'fail', position: Membership['position'] = 'head', renumbering: ProtocolRenumbering = { items: [], out_of_order: false }) => () => {
  const original = globalThis.fetch;
  globalThis.fetch = (input: RequestInfo | URL) => {
    const path = new URL(String(input), 'http://localhost').pathname;
    const ok = (body: unknown) => Promise.resolve(new Response(JSON.stringify(body), { status: 200, headers: { 'Content-Type': 'application/json' } }));
    if (path.endsWith('/identity/memberships')) return ok(membershipsOf(associationId, position));
    if (path.endsWith(`/documents/${documentId}`)) return ok({ ...document, used_in: [{ protocol_id: 'other', meeting_date: '2027-03-03', state: 'draft' }], superseded: false, versions: [] });
    if (path.endsWith('/decision-templates')) return ok({ items: [{ id: templateId, name: 'Оплата з фонду' }] });
    if (path.endsWith('/documents')) return ok({ items: [document, { ...document, id: 'd2', card: { ...card, number: '15', amounts_state: 'confirmed' } }], next_cursor: null });
    if (path.includes('/files/')) return Promise.resolve(new Response('%PDF-1.4', { status: 200, headers: { 'Content-Type': 'application/pdf' } }));
    if (path.endsWith('/protocols/renumbering')) return ok(renumbering);
    if (path.endsWith('/signed-copy/check')) return ok({ differences: [{ kind: 'number', on_scan: '13', expected: '34' }, { kind: 'signatures', on_scan: null, expected: null }], unreadable: ['association'] });
    if (path.endsWith('/date-change')) return ok({ board_differs: true, date_in_texts: true, typed_date_in_texts: true });
    if (path.endsWith('/number')) {
      return Promise.resolve(new Response('{"code":"governance.protocol_number_taken"}', { status: 409, headers: { 'Content-Type': 'application/problem+json' } }));
    }
    return protocol === 'fail' ? Promise.resolve(new Response('boom', { status: 500 })) : ok(protocol);
  };
  return () => {
    globalThis.fetch = original;
  };
};

const meta = {
  title: 'Governance/ProtocolPage',
  component: ProtocolPage,
  decorators: [withRouter],
  args: { associationId, protocolId },
} satisfies Meta<typeof ProtocolPage>;

export default meta;
type Story = StoryObj<typeof meta>;

export const EmptyDraft: Story = {
  beforeEach: stubApi(empty),
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(await canvas.findByText(t.noDocuments)).toBeVisible();
    await userEvent.click(canvas.getByRole('button', { name: uk.documents.upload }));
    await expect(canvas.getByLabelText(uk.documents.fileLabel)).toHaveFocus();
    await expect(canvas.getByText(t.beforePdf.kind.chair_missing)).toBeVisible();
  },
};

export const FilledDraft: Story = {
  beforeEach: stubApi(filled),
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(await canvas.findByRole('complementary', { name: t.beforePdf.title })).toBeVisible();
    const button = canvas.getByRole('button', { name: t.beforePdf.prepare });
    await expect(button).toBeDisabled();
    await expect(button).toHaveAccessibleDescription(t.beforePdf.blocked);
  },
};

export const Withdrawn: Story = {
  beforeEach: stubApi({ ...filled, state: 'withdrawn', before_pdf: [] }),
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(await canvas.findByRole('list', { name: t.board })).toBeVisible();
    await expect(canvas.queryByRole('textbox')).not.toBeInTheDocument();
  },
};

export const Picker: Story = {
  beforeEach: stubApi(filled),
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.click((await canvas.findAllByRole('button', { name: t.pick }))[0]!);
    const dialog = within(await within(canvasElement.ownerDocument.body).findByRole('dialog'));
    await expect(await dialog.findByRole('checkbox', { name: /№ 15/ })).toBeVisible();
  },
};

export const LoadError: Story = {
  beforeEach: stubApi('fail'),
  play: async ({ canvasElement }) => {
    await expect(await within(canvasElement).findByRole('alert')).toHaveTextContent(uk.association.requestFailed);
  },
};

export const TextWithValues: Story = {
  beforeEach: stubApi({
    ...filled,
    agenda_items: [
      { ...item, fragments: [{ text: 'Аванс 15 000 грн з суми ' }, { document: linkId, field: 'total' }, { text: ', контрагент ' }, { document: linkId, field: 'counterparty' }] },
    ],
  }),
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(await canvas.findByText(t.unconfirmed)).toBeVisible();
    await expect(canvas.getByText(t.typedSum('«15 000 грн»'))).toBeVisible();
    await userEvent.selectOptions(canvas.getByLabelText(t.insert), '[Засідання: Дата]');
    await userEvent.click(canvas.getByRole('button', { name: t.insertDo }));
    await expect(canvas.getByLabelText<HTMLTextAreaElement>(t.text).value).toContain('[Засідання: Дата]');
  },
};

export const SumWindow: Story = {
  beforeEach: stubApi(filled),
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.click(await canvas.findByRole('button', { name: /Кошторис № 14: Сума до сплати/ }));
    const dialog = within(await within(canvasElement.ownerDocument.body).findByRole('dialog'));
    await expect(await dialog.findByLabelText(uk.documents.amount.total)).toBeVisible();
    await expect(dialog.getByText(t.sumWindow.warning)).toBeVisible();
  },
};

export const UnconfirmedCard: Story = {
  beforeEach: stubApi({ ...filled, agenda_items: [{ ...item, documents: [{ ...item.documents[0]!, document: { ...document, card: { ...card, number: null, net: amount(null), vat: amount(null), total: amount(null), counterparty: null, counterparty_code: null, document_date: null } }, changed_amounts: [] }], fragments: [] }] }),
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(await canvas.findByRole('link', { name: t.checkCardOf('Кошторис') })).toBeVisible();
    await expect(canvas.getByLabelText(t.text)).toHaveAttribute('placeholder', t.textExample);
  },
};

// The three texts (AC-95), a sum computed from two cards, one of them unconfirmed, and a share (AC-85, AC-86).
const secondLink = '00000000-0000-7000-8000-00000000e002';
const share = { part: 400000, whole: 5000000 };
export const ThreeTexts: Story = {
  beforeEach: stubApi({
    ...filled,
    before_pdf: [],
    agenda_items: [
      {
        ...item,
        documents: [item.documents[0]!, { id: secondLink, document: { ...document, id: 'd2', card: { ...card, number: '15', amounts_state: 'confirmed' } }, changed_amounts: [] }],
        report_fragments: [{ text: 'Насос у котельні вийшов з ладу.' }],
        motion_fragments: [{ text: 'Замінити насос за кошторисом.' }],
        fragments: [
          { text: 'Сплатити ' },
          {
            computed: {
              terms: [
                { document: linkId, field: 'total', sign: 'plus' },
                { document: secondLink, field: 'total', sign: 'plus' },
              ],
              share,
            },
          },
          { text: ', це ' },
          { share },
          { text: ' спільних витрат.' },
        ],
      },
    ],
  }),
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(await canvas.findByRole('textbox', { name: t.report })).toBeVisible();
    await expect(canvas.getByRole('textbox', { name: t.motion })).toBeVisible();
    await expect(canvas.getByText(t.unconfirmed)).toBeVisible();
    await userEvent.click(canvas.getByRole('button', { name: /як пораховано/ }));
    const dialog = within(await within(canvasElement.ownerDocument.body).findByRole('dialog', { name: t.calculation.title }));
    await expect(dialog.getByText(/частка 4.000,00 м²/)).toBeVisible();
  },
};

// «Запропонувати текст» (US-17). The stories run for a member of the board.
const question: ProposedQuestion = {
  subject: 'Заміна насоса',
  item_document_ids: [linkId],
  report_fragments: [{ text: 'Насос у котельні вийшов з ладу.' }],
  motion_fragments: [{ text: 'Замовити роботи у «Приклад-Монтаж».' }],
  fragments: [{ text: 'Сплатити ' }, { document: linkId, field: 'total' }, { text: ' з ___.' }],
  remarks: [
    { part: 'motion', kind: 'nowhere', text: '«Приклад-Монтаж»' },
    { part: 'report', kind: 'in_description', text: 'котельні' },
    { part: 'decision', kind: 'bad_reference', text: null },
  ],
};
const proposed = (questions: ProposedQuestion[]): Protocol => ({
  ...filled,
  proposing_available: true,
  before_pdf: [],
  agenda_items: [
    {
      ...item,
      fragments: [],
      proposal: { id: '00000000-0000-7000-8000-000000001801', template_id: templateId, finished_at: '2027-01-09T10:00:20Z', clarifications: ['З яких грошей платити?'], questions },
    },
  ],
});

export const ProposalWithRemarks: Story = {
  beforeEach: stubApi(proposed([question])),
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    const block = within(await canvas.findByRole('region', { name: t.proposal.titleOf(1) }));
    await expect(block.getByRole('list', { name: t.proposal.remarks })).toBeVisible();
    await userEvent.type(block.getByLabelText('З яких грошей платити?'), 'З фонду');
    await expect(block.getByRole('button', { name: t.proposal.refine })).toBeEnabled();
    await userEvent.click(block.getByRole('button', { name: t.proposal.take }));
    await expect(block.getByText(t.proposal.taken)).toBeVisible();
  },
};

export const ProposalOfTwoItems: Story = {
  beforeEach: stubApi(proposed([question, { ...question, subject: 'Друге питання', remarks: [] }])),
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(await canvas.findByRole('button', { name: t.proposal.apply(2) })).toBeEnabled();
  },
};

export const ModelUnavailable: Story = {
  beforeEach: stubApi(filled),
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect((await canvas.findAllByRole('button', { name: t.proposal.ask }))[0]).toBeDisabled();
  },
};

// The PDF and the vote on it (AC-102, AC-103, AC-41).
const pdf: PrintCopy = {
  id: '00000000-0000-7000-8000-000000001301',
  protocol_revision: 3,
  number: null,
  file: { id: '00000000-0000-7000-8000-000000000703', original_name: 'Проєкт протоколу від 12.01.2027.pdf', media_type: 'application/pdf', size_bytes: 8, sha256: 'x', uploaded_by_member_id: memberId, created_at: '2027-01-10T10:00:00Z' },
  requested_by_member_id: memberId,
  created_at: '2027-01-10T10:00:00Z',
  voided_at: null,
};
const openRound = {
  id: '00000000-0000-7000-8000-000000001401',
  round_number: 1,
  protocol_revision: 3,
  label: 'Попереднє внутрішнє опитування правління — не є голосуванням засідання і не замінює його' as const,
  opened_by_member_id: memberId,
  created_at: '2027-01-10T10:00:00Z',
  closed_at: null,
  closed_by_member_id: null,
  members_not_voted: 0,
  items: [{ agenda_item_id: item.id, tally: { for: 1, against: 1, abstain: 0 }, votes: [{ board_member_id: memberId, choice: 'for' as const, created_at: '2027-01-10T11:00:00Z' }, { board_member_id: 'gone', choice: 'against' as const, created_at: '2027-01-10T11:00:00Z' }] }],
};
const voting: Protocol = { ...filled, state: 'ready_for_vote', before_pdf: [], print_copies: [pdf], poll_rounds: [openRound] };

export const VotingAsMember: Story = {
  beforeEach: stubApi(voting),
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(await canvas.findByRole('button', { name: t.poll.choice.for, pressed: true })).toBeVisible();
    await expect(canvas.getByRole('button', { name: t.toDraft.action })).toBeVisible();
  },
};

export const VotingAsAuditor: Story = {
  beforeEach: stubApi(voting, 'auditor'),
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(await canvas.findByText(t.poll.readOnly)).toBeVisible();
    await expect(canvas.queryByRole('button', { name: t.poll.choice.for })).not.toBeInTheDocument();
  },
};

export const ReturnedWithVoidPdf: Story = {
  beforeEach: stubApi({ ...filled, before_pdf: [], print_copies: [{ ...pdf, voided_at: '2027-01-10T12:00:00Z' }], poll_rounds: [{ ...openRound, closed_at: '2027-01-10T12:00:00Z', closed_by_member_id: memberId, members_not_voted: null }] }),
  play: async ({ canvasElement }) => {
    await expect(await within(canvasElement).findByText(t.earlier.voided)).toBeVisible();
  },
};

// Готовий до підпису (AC-115, AC-116, AC-117): the number, the final PDF and the closed vote.
const signing: Protocol = {
  ...voting,
  state: 'ready_for_signing',
  number: 34,
  print_copies: [{ ...pdf, voided_at: '2027-01-10T12:00:00Z' }, { ...pdf, id: '00000000-0000-7000-8000-000000001302', number: 34, file: { ...pdf.file, original_name: 'Протокол № 34.pdf' } }],
  poll_rounds: [{ ...openRound, closed_at: '2027-01-10T12:00:00Z', closed_by_member_id: memberId, members_not_voted: null }],
};
const outOfOrder: ProtocolRenumbering = { items: [{ protocol_id: protocolId, protocol_revision: 3, meeting_date: '2027-01-12', old_number: 34, new_number: 33, signed: false, paper_number: null }], out_of_order: true };

export const ReadyForSigning: Story = {
  beforeEach: stubApi(signing, 'head', outOfOrder),
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(await canvas.findByText(t.renumber.advice)).toBeVisible();
    await expect(canvas.getByRole('button', { name: t.date.change })).toBeVisible();
  },
};

export const ReadyForSigningPhone: Story = {
  beforeEach: stubApi(signing, 'head', outOfOrder),
  parameters: { viewport: { options: { phone: { name: 'Phone 375', styles: { width: '375px', height: '740px' } } } } },
  globals: { viewport: { value: 'phone' } },
  play: async ({ canvasElement }) => {
    await expect(await within(canvasElement).findByText(t.renumber.advice)).toBeVisible();
    await expect(window.document.documentElement.scrollWidth).toBeLessThanOrEqual(window.innerWidth);
    await userEvent.click(within(canvasElement).getByRole('button', { name: t.date.change }));
    const dialog = await within(canvasElement.ownerDocument.body).findByRole('dialog', { name: t.date.title });
    await expect(dialog.scrollWidth).toBeLessThanOrEqual(dialog.clientWidth);
  },
};

export const ReadyForSigningAsAuditor: Story = {
  beforeEach: stubApi(signing, 'auditor'),
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(await canvas.findByRole('region', { name: t.signing.pdf })).toBeVisible();
    await expect(canvas.queryByRole('button', { name: t.number.change })).not.toBeInTheDocument();
  },
};

export const FinishDialog: Story = {
  beforeEach: stubApi({ ...voting, poll_rounds: [{ ...openRound, members_not_voted: 2 }] }),
  play: async ({ canvasElement }) => {
    await userEvent.click(await within(canvasElement).findByRole('button', { name: t.finish.action }));
    const dialog = within(await within(canvasElement.ownerDocument.body).findByRole('dialog', { name: t.finish.title }));
    await expect(dialog.getByText(t.finish.notVoted(2))).toBeVisible();
  },
};

export const DateDialogWithWarnings: Story = {
  beforeEach: stubApi(signing),
  play: async ({ canvasElement }) => {
    await userEvent.click(await within(canvasElement).findByRole('button', { name: t.date.change }));
    const dialog = within(await within(canvasElement.ownerDocument.body).findByRole('dialog', { name: t.date.title }));
    const field = dialog.getByLabelText(uk.protocols.dialog.date);
    await userEvent.clear(field);
    await userEvent.type(field, '2027-01-14');
    await expect(await dialog.findByText(t.date.board)).toBeVisible();
    await expect(dialog.getByRole('button', { name: t.save })).toBeEnabled();
  },
};

export const NumberTaken: Story = {
  beforeEach: stubApi(signing),
  play: async ({ canvasElement }) => {
    await userEvent.click(await within(canvasElement).findByRole('button', { name: t.number.change }));
    const dialog = within(await within(canvasElement.ownerDocument.body).findByRole('dialog', { name: t.number.title }));
    await userEvent.click(dialog.getByRole('button', { name: t.save }));
    await expect(await dialog.findByText(t.number.taken(34))).toBeVisible();
  },
};

// «Завантажити підписаний скан»: everything empty, every missing fact named at once; a chosen scan that differs (AC-142).
export const SignForm: Story = {
  beforeEach: stubApi(signing),
  parameters: { viewport: { options: { phone: { name: 'Phone 360', styles: { width: '360px', height: '740px' } } } } },
  globals: { viewport: { value: 'phone' } },
  play: async ({ canvasElement }) => {
    await userEvent.click(await within(canvasElement).findByRole('button', { name: uk.signedCopy.upload }));
    const dialog = await within(canvasElement.ownerDocument.body).findByRole('dialog', { name: uk.signedCopy.upload });
    await userEvent.click(within(dialog).getByRole('button', { name: uk.signedCopy.submit }));
    await expect(within(dialog).getByText(uk.signedCopy.presentMissing)).toBeVisible();
    await userEvent.upload(within(dialog).getByLabelText(uk.signedCopy.file), new File(['%PDF-1.4'], 'scan.pdf', { type: 'application/pdf' }));
    await expect(await within(dialog).findByText(uk.signedCopy.differs)).toBeVisible();
    await expect(dialog.scrollWidth).toBeLessThanOrEqual(dialog.clientWidth);
  },
};
