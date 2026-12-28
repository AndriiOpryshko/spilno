import type { Meta, StoryObj } from '@storybook/react-vite';
import { expect, within } from 'storybook/test';

import { TextBlocks } from './text-blocks';

const text = 'Результати:\n| Рахунок | Постачальник | Предмет | Строк | Сума |\n| № 1 | ТОВ «Приклад» | насос | 10 днів | 5 |\nДалі.';

const meta = {
  title: 'Governance/TextBlocks',
  component: TextBlocks,
  args: {
    pieces: [{ text, typed: true, at: 0 }],
    className: 'text-sm leading-6 break-words whitespace-pre-wrap',
    draw: (piece) => piece.text,
  },
  // The width of a phone's card.
  render: (args) => (
    <div className="w-[340px]">
      <TextBlocks {...args} />
    </div>
  ),
} satisfies Meta<typeof TextBlocks>;

export default meta;
type Story = StoryObj<typeof meta>;

export const WideTable: Story = {
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(canvas.getByRole('table')).toBeVisible();
    await expect(canvas.getAllByRole('columnheader')).toHaveLength(5);
    // The table scrolls in its own box, which is no wider than its parent.
    const box = canvas.getByRole('group');
    await expect(box.clientWidth).toBe(340);
    await expect(box.scrollWidth).toBeGreaterThan(340);
  },
};
