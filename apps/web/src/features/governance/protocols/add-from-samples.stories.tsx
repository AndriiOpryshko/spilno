import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { expect, userEvent, within } from 'storybook/test';

import type { Protocol } from '@/api/gen/model';
import { uk } from '@/i18n/uk';
import { membershipsOf } from '@/test/memberships';

import { AddFromSamples } from './add-from-samples';

const t = uk.protocolPage.fromSamples;
const associationId = '00000000-0000-7000-8000-000000000004';

const meta = {
  title: 'Governance/AddFromSamples',
  component: AddFromSamples,
  args: { associationId, protocol: { id: 'p', revision: 1 } as Protocol, writes: { mutation: { onSuccess: async () => {}, onError: () => {} }, reread: async () => {}, latestRevision: (n: number) => n } },
  decorators: [
    (Story) => (
      <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
        <Story />
      </QueryClientProvider>
    ),
  ],
  beforeEach: () => {
    const json = (body: unknown) => new Response(JSON.stringify(body), { status: 200, headers: { 'Content-Type': 'application/json' } });
    const original = globalThis.fetch;
    globalThis.fetch = (input) => {
      const url = String(input);
      if (url.endsWith('/identity/memberships')) return Promise.resolve(json(membershipsOf(associationId)));
      if (url.endsWith('/identity/session')) return Promise.resolve(json({ account_id: 'a', email: 'user-1@example.test', is_operator: false, hosted: false }));
      return Promise.resolve(json({ items: ['Оплата з фонду', 'Благоустрій спільного двору за кошторисом'].map((name, i) => ({ id: `t${i}`, name })) }));
    };
    return () => {
      globalThis.fetch = original;
    };
  },
} satisfies Meta<typeof AddFromSamples>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Picking: Story = {
  play: async ({ canvasElement }) => {
    await userEvent.click(within(canvasElement).getByRole('button', { name: t.open }));
    const dialog = within(await within(canvasElement.ownerDocument.body).findByRole('dialog'));
    await userEvent.click(await dialog.findByRole('checkbox', { name: /^Оплата/ }));
    await expect(dialog.getByRole('button', { name: uk.protocolPage.addChosen(1) })).toBeEnabled();
  },
};
