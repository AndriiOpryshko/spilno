import type { Decorator, Meta, StoryObj } from '@storybook/react-vite';
import { createMemoryHistory, createRootRoute, createRouter, RouterProvider } from '@tanstack/react-router';
import { expect, within } from 'storybook/test';

import { Sidebar } from './app-shell';

const associationId = '00000000-0000-7000-8000-000000000001';

// Links need a router; the story itself is the root route's component.
const withRouter: Decorator = (Story) => {
  const router = createRouter({
    routeTree: createRootRoute({ component: () => <Story /> }),
    history: createMemoryHistory({ initialEntries: ['/'] }),
  });
  return <RouterProvider router={router} />;
};

const meta = {
  title: 'Shell/Sidebar',
  component: Sidebar,
  decorators: [withRouter],
  args: { associationId, associationName: 'ОСББ «Липки»' },
} satisfies Meta<typeof Sidebar>;

export default meta;
type Story = StoryObj<typeof meta>;

// The card of the association is one click from every page (AC-27, AC-29).
export const WithAssociationCard: Story = {
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(await canvas.findByRole('link', { name: 'ОСББ' })).toHaveAttribute('href', `/o/${associationId}/association`);
    await expect(canvas.getByRole('link', { name: 'Протоколи' })).toBeInTheDocument();
    await expect(canvas.queryByRole('link', { name: /реєстр/i })).toBeNull();
  },
};

// Settings, заявки and the оператор's section sit behind the one «Налаштування» link.
export const WithSettingsLink: Story = {
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(await canvas.findByRole('link', { name: 'Налаштування' })).toHaveAttribute('href', `/o/${associationId}/settings`);
    await expect(canvas.queryByRole('link', { name: 'Мої заявки' })).toBeNull();
    await expect(canvas.queryByRole('link', { name: 'Оператор' })).toBeNull();
    await expect(canvas.queryByText('Збори')).toBeNull();
  },
};
