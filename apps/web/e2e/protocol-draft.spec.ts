import { expect, test, type Page } from '@playwright/test';

import { connected } from './association-support';
import { newFiling } from './support';

// T37a on the real API: settings, справа, a new meeting, the draft page, an amount slot, and a second справа
// that joins the same draft (AC-03, AC-03c, AC-21, AC-42). Every step goes through the screens.

async function newCase(page: Page, title: string) {
  // The sidebar link carries the count of справи in its name.
  await page.locator('aside').getByRole('link', { name: /^Справи/ }).click();
  await page.getByRole('button', { name: 'Нова справа' }).click();
  const form = page.getByRole('dialog');
  await form.getByLabel('Назва справи').fill(title);
  await form.getByRole('button', { name: 'Створити' }).click();
  await expect(page.getByRole('heading', { level: 1, name: title })).toBeVisible();
}

test('a board member creates a protocol draft from the browser and adds a second справа to it', async ({ browser }) => {
  const { f, head } = await connected(browser, newFiling());

  await head.getByRole('link', { name: 'Налаштування', exact: true }).click();
  await head.getByLabel('Форма засідання').selectOption('Засідання правління в очній формі');
  await head.getByLabel('Хто підписує протокол').selectOption('Головуючий і секретар засідання');
  await head.getByLabel('Перший номер у реєстрі протоколів').fill('31');
  await head.getByRole('button', { name: 'Зберегти' }).click();
  await expect(head.getByText('Налаштування збережено')).toBeVisible();

  await newCase(head, 'Гідроізоляція покрівлі');
  await head.getByRole('button', { name: 'Створити протокол' }).click();
  const dialog = head.getByRole('dialog');
  await dialog.getByLabel('Назва засідання').fill('Січневе засідання');
  await dialog.getByLabel('Дата й час (за Києвом)').fill('2027-01-15T18:00');
  await dialog.getByLabel('Головуючий (необов’язково)').selectOption({ label: f.fullName });
  await dialog.getByRole('button', { name: 'Відкрити чернетку' }).click();

  await expect(head).toHaveURL(/\/protocols\/[^/]+$/);
  const draftUrl = head.url();
  await expect(head.getByRole('heading', { level: 1, name: 'Протокол' })).toBeVisible();
  await expect(head.getByText('номер ще не присвоєно')).toBeVisible();
  await expect(head.getByText('15.01.2027')).toBeVisible();
  await expect(head.getByRole('group', { name: 'Головуючий' })).toHaveText(f.fullName);

  await head.getByRole('button', { name: 'Додати значення до пункту 1' }).click();
  const slotForm = head.getByRole('dialog');
  await slotForm.getByLabel('Сума', { exact: true }).fill('184500');
  await slotForm.getByRole('button', { name: 'Зберегти' }).click();
  await expect(slotForm).toBeHidden();
  const amount = head.getByRole('region', { name: 'Сума' });
  await expect(amount).toContainText(/184\s500,00/);
  await expect(amount).toContainText('Підтверджено');

  await newCase(head, 'Ремонт ліфта');
  await head.getByRole('button', { name: 'Створити протокол' }).click();
  // The meeting just made is offered first.
  await head.getByRole('dialog').getByRole('button', { name: 'Відкрити чернетку' }).click();
  await expect(head).toHaveURL(draftUrl);
  await expect(head.getByRole('heading', { name: /^Пункт 2/ })).toBeVisible();
  await expect(head.getByRole('heading', { name: /^Пункт 1/ })).toBeVisible();

  // The draft is found again on the registry page, goes for good, and its справа can be deleted then (AC-43, AC-44).
  await head.locator('aside').getByRole('link', { name: 'Реєстр протоколів' }).click();
  await head.getByRole('link', { name: /Гідроізоляція покрівлі · Ремонт ліфта/ }).click();
  await expect(head).toHaveURL(draftUrl);
  await head.getByRole('button', { name: 'Видалити чернетку' }).click();
  await head.getByRole('dialog').getByRole('button', { name: 'Видалити', exact: true }).click();
  await expect(head.getByText(/Немає протоколів у роботі/)).toBeVisible();

  await head.locator('aside').getByRole('link', { name: /^Справи/ }).click();
  await head.getByRole('link', { name: /Ремонт ліфта/ }).click();
  await head.getByRole('button', { name: 'Видалити справу' }).click();
  await head.getByRole('dialog').getByRole('button', { name: 'Видалити', exact: true }).click();
  await expect(head.getByRole('heading', { level: 1, name: 'Справи' })).toBeVisible();
  await expect(head.getByRole('link', { name: /Гідроізоляція покрівлі/ })).toBeVisible();
  await expect(head.getByRole('link', { name: /Ремонт ліфта/ })).toHaveCount(0);

  await head.context().close();
});
