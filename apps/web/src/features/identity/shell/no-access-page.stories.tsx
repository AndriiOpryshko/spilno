import type { Decorator, Meta, StoryObj } from '@storybook/react-vite';
import { createMemoryHistory, createRootRoute, createRouter, RouterProvider } from '@tanstack/react-router';
import { expect, within } from 'storybook/test';

import { NoAccessPage } from './no-access-page';

// The link needs a router; the story itself is the root route's component.
const withRouter: Decorator = (Story) => {
  const router = createRouter({ routeTree: createRootRoute({ component: () => <Story /> }), history: createMemoryHistory({ initialEntries: ['/'] }) });
  return <RouterProvider router={router} />;
};

const meta = { title: 'Identity/NoAccessPage', component: NoAccessPage, decorators: [withRouter] } satisfies Meta<typeof NoAccessPage>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  play: async ({ canvasElement }) => {
    await expect((await within(canvasElement).findByRole('heading', { name: 'Немає доступу' }))).toBeInTheDocument();
  },
};
