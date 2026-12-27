import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { Decorator, Meta, StoryObj } from '@storybook/react-vite';
import { createMemoryHistory, createRootRoute, createRouter, RouterProvider } from '@tanstack/react-router';
import { expect, within } from 'storybook/test';

import { getGetSessionQueryKey, getListMembershipsQueryKey } from '@/api/gen/endpoints/identity/identity';

import { SettingsShell } from './settings-shell';

const associationId = '00000000-0000-7000-8000-000000000001';
const membership = { association_id: associationId, association_name: 'ОСББ «Липки»', association_state: 'connected', board_member_id: '00000000-0000-7000-8000-00000000b001', position: 'member' };

// The frame reads the session and the memberships: both are seeded, nothing is fetched.
const withData =
  (isOperator: boolean, items: unknown[]): Decorator =>
  (Story) => {
    const client = new QueryClient({ defaultOptions: { queries: { staleTime: Infinity, refetchOnMount: false } } });
    client.setQueryData(getGetSessionQueryKey(), { data: { account_id: '00000000-0000-7000-8000-00000000a001', email: 'user-1@example.test', is_operator: isOperator } });
    client.setQueryData(getListMembershipsQueryKey(), { data: { items, next_cursor: null } });
    const router = createRouter({
      routeTree: createRootRoute({ component: () => <Story /> }),
      history: createMemoryHistory({ initialEntries: ['/applications'] }),
    });
    return (
      <QueryClientProvider client={client}>
        <RouterProvider router={router} />
      </QueryClientProvider>
    );
  };

const meta = {
  title: 'Shell/SettingsShell',
  component: SettingsShell,
  args: { children: <h1>Мої заявки</h1> },
} satisfies Meta<typeof SettingsShell>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Member: Story = {
  decorators: [withData(false, [membership])],
  args: { associationId },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(await canvas.findByRole('link', { name: 'До протоколів' })).toHaveAttribute('href', `/o/${associationId}/protocols`);
    await expect(canvas.getByText('ОСББ «Липки»')).toBeInTheDocument();
    await expect(canvas.getByRole('link', { name: 'Налаштування протоколу' })).toBeInTheDocument();
    await expect(canvas.getByRole('link', { name: 'Мої заявки' })).toHaveAttribute('aria-current', 'page');
    await expect(canvas.queryByRole('link', { name: 'Оператор' })).toBeNull();
  },
};

export const Operator: Story = {
  decorators: [withData(true, [membership])],
  args: { associationId },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(await canvas.findByRole('link', { name: 'Оператор' })).toBeInTheDocument();
  },
};

export const WithoutAssociation: Story = {
  globals: { viewport: { value: 'mobile1' } },
  decorators: [withData(false, [])],
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(await canvas.findByRole('link', { name: 'Головна' })).toHaveAttribute('href', '/');
    await expect(canvas.queryByRole('link', { name: 'Налаштування протоколу' })).toBeNull();
    await expect(canvas.getByRole('link', { name: 'Заявка на підключення' })).toBeInTheDocument();
  },
};
