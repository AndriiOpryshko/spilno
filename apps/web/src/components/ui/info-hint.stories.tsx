import type { Meta, StoryObj } from '@storybook/react-vite';
import { expect, screen, userEvent, waitFor, within } from 'storybook/test';

import { InfoHint } from './info-hint';

const text = 'Чиї підписи стоятимуть під протоколом. Звірте зі статутом ОСББ.';
const meta = { title: 'UI/InfoHint', component: InfoHint, args: { children: text } } satisfies Meta<typeof InfoHint>;

export default meta;
type Story = StoryObj<typeof meta>;

export const OpensOnHover: Story = {
  play: async ({ canvasElement }) => {
    const button = within(canvasElement).getByRole('button', { name: 'Підказка' });
    await expect(screen.queryByRole('tooltip')).toBeNull();
    await userEvent.hover(button);
    await expect(await screen.findByRole('tooltip')).toHaveTextContent(text);
  },
};

export const OpensOnClickAndClosesOnEscape: Story = {
  play: async ({ canvasElement }) => {
    await userEvent.click(within(canvasElement).getByRole('button', { name: 'Підказка' }));
    await expect(await screen.findByRole('tooltip')).toHaveTextContent(text);
    await userEvent.keyboard('{Escape}');
    await waitFor(() => expect(screen.queryByRole('tooltip')).toBeNull());
  },
};
