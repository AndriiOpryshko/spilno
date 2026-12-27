import { cleanup, render, screen, within } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';

import type { BoardMember, CaseDocument, DecisionSlot, SlotValue } from '@/api/gen/model';

import { SlotCard, type SlotCardProps } from './slot-card';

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

const proposed = value({
  id: 'v-new',
  amount_kopiyky: 18450000,
  currency: 'UAH',
  source_document_id: documentId,
  source_fragment: 'Всього до сплати 184 500 грн',
});
const older = value({ id: 'v-old', origin: 'human', amount_kopiyky: 100000, currency: 'EUR' });
const slot: DecisionSlot = { id: 's1', kind: 'amount', status: 'unconfirmed', values: [proposed, older] };

const documents = [{ id: documentId, file: { original_name: 'Пропозиція.pdf' } }] as CaseDocument[];
const members = [{ id: memberId, full_name: 'Тестовий Голова Правління' }] as BoardMember[];

afterEach(cleanup);

const card = (props: Partial<SlotCardProps> = {}) => <SlotCard slot={slot} documents={documents} members={members} {...props} />;
const show = (props: Partial<SlotCardProps> = {}) => render(card(props));

const current = () => screen.getByRole('group', { name: 'Поточне значення' });
const others = () => screen.getByRole('list', { name: 'Інші значення' });

describe('SlotCard', () => {
  it('shows the kind, status, current value, document and fragment, and lists the other values', () => {
    show();
    expect(screen.getByRole('heading', { name: 'Сума' })).toBeInTheDocument();
    expect(screen.getByText('Не підтверджено')).toBeInTheDocument();
    expect(current()).toHaveTextContent('184 500,00 грн');
    expect(current()).toHaveTextContent('Пропозиція.pdf');
    expect(current()).toHaveTextContent('Всього до сплати 184 500 грн');
    expect(within(others()).getByRole('listitem')).toHaveTextContent('000,00 EUR');
  });

  it('shows the confirmed value as current, not the newer one (AC-28b)', () => {
    show({
      slot: { ...slot, status: 'needs_review', confirmation: { slot_value_id: 'v-old', protocol_revision: 3, confirmed_by_member_id: memberId, created_at: '2026-12-02T10:00:00Z' } },
    });
    expect(current()).toHaveTextContent('EUR');
    expect(within(others()).getByRole('listitem')).toHaveTextContent('184 500,00 грн');
  });

  it.each([
    ['counterparty', { text_value: 'ТОВ «Дах»' }, 'ТОВ «Дах»'],
    ['date', { date_value: '2026-12-05' }, '05.12.2026'],
    ['term', { date_value: '2026-12-05', date_end_value: '2027-01-31' }, '05.12.2026 – 31.01.2027'],
    ['person', { person_member_id: memberId }, 'Тестовий Голова Правління'],
  ] as const)('writes a %s value', (kind, over, text) => {
    show({ slot: { id: 's1', kind, status: 'unconfirmed', values: [value(over)] } });
    expect(current()).toHaveTextContent(text);
  });

  it('is read-only', () => {
    show();
    expect(screen.queryByRole('button')).not.toBeInTheDocument();
  });
});
