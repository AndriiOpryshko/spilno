import type { Meta, StoryObj } from '@storybook/react-vite';
import { expect, userEvent, within } from 'storybook/test';

import { uk } from '@/i18n/uk';

import { Tabs, TabsContent, TabsList, TabsTrigger } from './tabs';

const meta = {
  title: 'UI/Tabs',
  component: Tabs,
  render: () => (
    <Tabs defaultValue="one">
      <TabsList aria-label="Розділи">
        <TabsTrigger value="one">Перший</TabsTrigger>
        <TabsTrigger value="two">Другий</TabsTrigger>
      </TabsList>
      <TabsContent value="one">Зміст першого</TabsContent>
      <TabsContent value="two">Зміст другого</TabsContent>
    </Tabs>
  ),
} satisfies Meta<typeof Tabs>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.click(canvas.getByRole('tab', { name: 'Перший' }));
    await userEvent.keyboard('{ArrowRight}');
    await expect(canvas.getByRole('tab', { name: 'Другий' })).toHaveAttribute('aria-selected', 'true');
    await expect(canvas.getByRole('tabpanel')).toHaveTextContent('Зміст другого');
  },
};

// The settings' four names on a 360 px screen, less the page's padding: the list wraps, nothing sticks out.
export const Narrow: Story = {
  render: () => (
    <div style={{ width: 328 }}>
      <Tabs defaultValue="association">
        <TabsList aria-label={uk.shell.settingsTabs}>
          {Object.entries(uk.settingsTabs).map(([value, name]) => (
            <TabsTrigger key={value} value={value}>
              {name}
            </TabsTrigger>
          ))}
        </TabsList>
        {Object.keys(uk.settingsTabs).map((value) => (
          <TabsContent key={value} value={value} />
        ))}
      </Tabs>
    </div>
  ),
  play: async ({ canvasElement }) => {
    const list = within(canvasElement).getByRole('tablist');
    await expect(list.scrollWidth).toBeLessThanOrEqual(list.clientWidth);
  },
};
