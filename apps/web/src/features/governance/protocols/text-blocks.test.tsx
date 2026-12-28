import { createMemoryHistory, createRootRoute, createRouter, RouterProvider } from '@tanstack/react-router';
import { fireEvent, render, screen } from '@testing-library/react';
import { useState, type ReactNode } from 'react';
import { describe, expect, it } from 'vitest';

import type { AgendaItem, Protocol, SignedProtocol, TextFragment } from '@/api/gen/model';
import { uk } from '@/i18n/uk';

import { SignedProtocolView } from '../registry/signed-protocol-view';
import { DecisionText, ItemTexts, Shown } from './decision-text';

const t = uk.protocolPage;
const card = {
  kind: 'estimate',
  number: '14',
  amounts_state: 'needs_review',
  net: { amount_kopiyky: null },
  vat: { amount_kopiyky: null },
  total: { amount_kopiyky: 5130000 },
};
const item = { id: 'i', position: 1, slots: [], documents: [{ id: 'a', document: { card, file: { original_name: 'f.pdf' } } }] } as unknown as AgendaItem;
const protocol = { id: 'p', roster_in_force: [], meeting: { meeting_date: '2027-01-12' } } as unknown as Protocol;
const shared = { associationId: 'as', item, protocol };
const value: TextFragment[] = [{ text: 'Оплатити:\n| Рахунок | Сума |\n| Лот 7, аванс 100 грн | ' }, { document: 'a', field: 'total' }, { text: ' |' }];

const rows = () => screen.getAllByRole('row').map((r) => [...r.querySelectorAll('th, td')].map((c) => c.textContent));
const sum = /^51[\s\u00A0]300,00[\s\u00A0]грн/;

describe('a table in a text', () => {
  it('is drawn as a table in a read-only text, an unconfirmed computed sum marked', () => {
    const computed: TextFragment = { computed: { terms: [{ document: 'a', field: 'total', sign: 'plus' }] } } as TextFragment;
    render(<ItemTexts {...shared} texts={{ report_fragments: [], motion_fragments: [], fragments: [{ text: '| Сума |  |\n| ' }, computed, { text: ' | x |' }] }} />);

    expect(screen.getByRole('columnheader')).toHaveAttribute('scope', 'col');
    expect(rows()[1]![0]).toMatch(sum);
    expect(rows()[1]![0]).toContain(t.unconfirmed);
  });

  it('keeps in its cells the marks: an unconfirmed sum, a typed sum, a highlighted fact', () => {
    render(<Shown {...shared} value={value} highlight={['Лот 7']} onSum={() => {}} />);

    expect(rows()[1]![1]).toMatch(sum);
    expect(rows()[1]![1]).toContain(t.unconfirmed);
    expect([...document.querySelectorAll('td mark')].map((m) => m.textContent)).toEqual(['Лот 7', '100 грн']);
    expect(screen.getByText('Оплатити:').tagName).toBe('P');
  });

  it('leaves a text without a table one paragraph', () => {
    const { container } = render(<Shown {...shared} value={[{ text: 'Так | ні\nдалі' }]} />);

    expect(container.innerHTML).toBe('<p class="text-sm leading-7 break-words whitespace-pre-wrap">Так | ні\nдалі</p>');
  });

  it('is drawn in a signed protocol', async () => {
    const signed = {
      number: 3,
      meeting_date: '2027-01-12',
      agenda_items: [{ ...item, report_fragments: [], motion_fragments: [], fragments: [{ text: '| Рахунок | Сума |\n| № 1 | 5 |' }] }],
      meeting_facts: { item_votes: [], present_member_ids: [], signed_scan: { id: 's', original_name: 's.pdf' } },
      print_copy: { file: { id: 'c', original_name: 'c.pdf' } },
      documents: [],
      poll_history: [],
    } as unknown as SignedProtocol;
    renderRouted(<SignedProtocolView associationId="as" protocol={signed} />);

    await screen.findByRole('table');
    expect(rows()).toEqual([
      ['Рахунок', 'Сума'],
      ['№ 1', '5'],
    ]);
  });

  it('is inserted by the button at the cursor, and a value goes into its cell', () => {
    function Editor() {
      const [fragments, setFragments] = useState<TextFragment[]>([{ text: 'доПісля' }]);
      return <DecisionText {...shared} label={t.text} hint="" placeholder="" main value={fragments} saved={[]} onChange={setFragments} />;
    }
    render(<Editor />);
    const field = screen.getByLabelText<HTMLTextAreaElement>(t.text);
    fireEvent.focus(field);
    field.setSelectionRange(2, 2);

    fireEvent.click(screen.getByRole('button', { name: t.insertTable }));

    expect(field.value).toBe('до\n|  |  |\n|  |  |\nПісля');
    expect(field).toHaveFocus();
    expect(field.selectionStart).toBe(5);
    fireEvent.change(screen.getByLabelText(t.insert), { target: { value: '[Кошторис № 14: Сума до сплати]' } });
    fireEvent.click(screen.getByRole('button', { name: t.insertDo }));

    expect(field.value).toBe('до\n| [Кошторис № 14: Сума до сплати] |  |\n|  |  |\nПісля');
    expect(rows()[0]![0]).toMatch(sum);
  });
});

function renderRouted(children: ReactNode) {
  const router = createRouter({ routeTree: createRootRoute({ component: () => children }), history: createMemoryHistory({ initialEntries: ['/'] }) });
  return render(<RouterProvider router={router} />);
}
