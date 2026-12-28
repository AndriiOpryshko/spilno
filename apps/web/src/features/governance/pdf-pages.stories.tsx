import type { Meta, StoryObj } from '@storybook/react-vite';
import { expect, waitFor, within } from 'storybook/test';

import { uk } from '@/i18n/uk';
import { tinyPdf } from '@/test/tiny-pdf';

import { PdfPages } from './pdf-pages';

const query = (blob?: Blob, error: unknown = null) => ({ data: blob && { data: blob }, error, isFetching: false, refetch: () => {} });

const meta = {
  title: 'Governance/PdfPages',
  component: PdfPages,
  args: { label: 'Сторінки', className: 'max-h-96', query: query(tinyPdf('Sample page for Testenko')) },
} satisfies Meta<typeof PdfPages>;

export default meta;
type Story = StoryObj<typeof meta>;

// Drawn by the real pdfjs and its worker.
export const OnePage: Story = {
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    const page = await canvas.findByRole('group', { name: uk.pdfPages.page(1, 1) }, { timeout: 10_000 });
    await expect(page).toHaveTextContent('Sample page for Testenko');
    const drawn = page.querySelector('canvas')!;
    // As sharp as the screen.
    await waitFor(() => expect(drawn.width).toBeGreaterThanOrEqual(Math.floor(drawn.clientWidth * window.devicePixelRatio) - 1));
    const pixels = drawn.getContext('2d')!.getImageData(0, 0, drawn.width, drawn.height).data;
    await expect(pixels.some((v, i) => i % 4 === 0 && v < 100)).toBe(true);
  },
};

export const Loading: Story = {
  args: { query: query() },
  play: async ({ canvasElement }) => {
    await expect(within(canvasElement).getByText(uk.pdfPages.loading)).toBeInTheDocument();
  },
};

export const NotAPdf: Story = {
  args: { query: query(new Blob(['no'])) },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(await canvas.findByRole('alert', undefined, { timeout: 10_000 })).toHaveTextContent(uk.pdfPages.failed);
    await expect(canvas.getByRole('button', { name: uk.association.retry })).toBeVisible();
  },
};
