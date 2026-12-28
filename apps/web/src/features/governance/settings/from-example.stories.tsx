import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { RouterProvider, createMemoryHistory, createRootRoute, createRouter } from '@tanstack/react-router';
import { expect, userEvent, within } from 'storybook/test';

import { uk } from '@/i18n/uk';

import { FromExample } from './from-example';

const associationId = '00000000-0000-7000-8000-000000000003';
const t = uk.fromExample;

const meta = {
  title: 'Governance/FromExample',
  component: FromExample,
  args: { associationId, onClose: () => {} },
  decorators: [
    (Story) => {
      const router = createRouter({ routeTree: createRootRoute({ component: () => <Story /> }), history: createMemoryHistory({ initialEntries: ['/'] }) });
      return (
        <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
          <RouterProvider router={router} />
        </QueryClientProvider>
      );
    },
  ],
  beforeEach: () => {
    const json = (status: number, value: unknown) => new Response(JSON.stringify(value), { status, headers: { 'Content-Type': 'application/json' } });
    const question = { name: 'Про ремонт даху', report: 'Рахунок {номер_рахунка}.', motion: 'Оплатити.', decision: 'Оплатити {сума_рахунка}.' };
    const original = globalThis.fetch;
    globalThis.fetch = (input) => {
      const url = String(input);
      if (url.endsWith('/decision-templates')) return Promise.resolve(json(200, { items: [], composing_available: true }));
      if (url.endsWith('/example-readings'))
        return Promise.resolve(
          json(200, {
            recognised: true,
            whole_text: '',
            layout: '{назва_осбб}\n\n{підписи}',
            questions: [question],
            facts: [{ variable: '{сума_рахунка}', text: '7 320,00 грн' }],
          }),
        );
      if (url.endsWith('/sample-compositions'))
        return Promise.resolve(json(200, { layout: null, questions: [{ ...question, decision: 'Оплатити 7 777,00 грн.' }], new_facts: ['7 777,00 грн'] }));
      // Drawing pages is the business of the PdfPages stories.
      return Promise.resolve(json(503, { status: 503 }));
    };
    return () => {
      globalThis.fetch = original;
    };
  },
} satisfies Meta<typeof FromExample>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Choice: Story = {
  play: async ({ canvasElement }) => {
    await expect(await within(canvasElement).findByRole('button', { name: t.read })).toBeInTheDocument();
  },
};

export const ScanWarning: Story = {
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.upload(await canvas.findByLabelText(t.file), new File(['x'], 'скан.jpg', { type: 'image/jpeg' }));
    await userEvent.click(canvas.getByRole('button', { name: t.read }));
    await expect(await canvas.findByRole('button', { name: t.sendScan })).toBeInTheDocument();
  },
};

export const TextsWithFacts: Story = {
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.type(await canvas.findByLabelText(t.paste), 'Протокол');
    await userEvent.click(canvas.getByRole('button', { name: t.readPasted }));
    await expect(await canvas.findByRole('button', { name: t.compose })).toBeInTheDocument();
  },
};

export const Answer: Story = {
  play: async (context) => {
    await TextsWithFacts.play!(context);
    const canvas = within(context.canvasElement);
    await userEvent.click(canvas.getByRole('button', { name: t.compose }));
    await expect(await canvas.findByText(t.newFacts)).toBeInTheDocument();
  },
};
