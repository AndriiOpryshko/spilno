import { expect, test, type Browser, type Page } from '@playwright/test';

import { connected } from './association-support';
import { openLibrary, smallPdf, upload } from './document-support';
import { newFiling } from './support';

// US-16 through the screens, with the fake reader (SPILNO_DEV_READER): its marker in the file picks the answer
// (AC-69–AC-74, AC-76).

const counterparty = 'ТОВ «Приклад-Сервіс»';
const marked = 'Заповнила модель';
const total51300 = /^51\s300,00$/;

const readButton = (page: Page) => page.getByRole('button', { name: 'Заповнити з документа' });
const field = (page: Page, label: string) => page.getByLabel(label, { exact: true });

// A new association's library with one uploaded PDF, on its empty card.
async function uploaded(browser: Browser, scenario = '') {
  const { head } = await connected(browser, newFiling());
  await openLibrary(head);
  await upload(head, { name: 'estimate.pdf', mimeType: 'application/pdf', buffer: smallPdf(scenario && `spilno-fake:${scenario}`) });
  await expect(head.getByRole('heading', { level: 1, name: 'estimate.pdf' })).toBeVisible();
  await expect(field(head, 'Контрагент')).toHaveValue('');
  return head;
}

async function expectRead(page: Page) {
  await expect(field(page, 'Тип')).toHaveValue('estimate');
  await expect(field(page, 'Номер')).toHaveValue('14');
  await expect(field(page, 'Дата')).toHaveValue('2026-12-01');
  await expect(field(page, 'Контрагент')).toHaveValue(counterparty);
  await expect(field(page, 'Предмет')).toHaveValue('Заміна циркуляційного насоса');
  await expect(field(page, 'Строк виконання')).toHaveValue('10 днів');
}

test('US-16: a document is read on the press only, saved by a person and confirmed (AC-69, AC-70, AC-72)', async ({ browser }) => {
  const head = await uploaded(browser);
  await expect(head.getByText(marked)).toHaveCount(0);

  await readButton(head).click();
  await expectRead(head);
  // One sum: the printed ПДВ is the 20% of the total.
  await expect(field(head, 'Сума до сплати')).toHaveValue(total51300);
  await expect(head.getByLabel('У сумі є ПДВ 20%')).toBeChecked();
  await expect(head.getByText(/^Без ПДВ: 42\s750,00 · ПДВ: 8\s550,00$/)).toBeVisible();
  // Type, number, date, counterparty and its ЄДРПОУ, subject, term and the total.
  await expect(head.getByText(marked)).toHaveCount(8);

  await head.getByRole('button', { name: 'Зберегти' }).click();
  await expect(head.getByText('Перевірте суми', { exact: true })).toBeVisible();
  const confirm = head.getByRole('button', { name: 'Підтвердити', exact: true });
  await confirm.click();
  await expect(confirm).toHaveCount(0);

  await head.reload();
  await expectRead(head);
  await expect(head.getByText(marked)).toHaveCount(8);

  await head.locator('aside').getByRole('link', { name: 'Документи', exact: true }).click();
  const rows = head.getByRole('list', { name: 'Документи' }).getByRole('listitem');
  await expect(rows).toContainText('Кошторис № 14');
  await expect(rows).toContainText('Підтверджено');

  await head.context().close();
});

test('US-16: a reading that was never saved is offered again without a new request (AC-76)', async ({ browser }) => {
  const head = await uploaded(browser);
  const context = head.context();
  const url = head.url();
  const requests: string[] = [];
  context.on('request', (r) => void (r.url().endsWith('/readings') && requests.push(r.url())));
  await readButton(head).click();
  await expectRead(head);
  expect(requests).toHaveLength(1);
  await head.close();

  const page = await context.newPage();
  await page.goto(url);
  const show = page.getByRole('button', { name: 'Показати у формі' });
  await expect(show).toBeVisible();
  await expect(field(page, 'Контрагент')).toHaveValue('');
  await show.click();
  await expectRead(page);
  await expect(field(page, 'Сума до сплати')).toHaveValue(total51300);
  // Still only the one of the press.
  expect(requests).toHaveLength(1);

  await context.close();
});

test('US-16: typed values are kept by «Лише порожні» and replaced by «Замінити всі» (AC-71)', async ({ browser }) => {
  const head = await uploaded(browser);
  await field(head, 'Номер').fill('99');
  await field(head, 'Сума до сплати').fill('100,00');

  const choose = async (name: string) => {
    await readButton(head).click();
    await head.getByRole('dialog', { name: 'Деякі поля вже заповнені' }).getByRole('button', { name }).click();
  };
  await choose('Лише порожні');
  await expect(field(head, 'Контрагент')).toHaveValue(counterparty);
  await expect(field(head, 'Номер')).toHaveValue('99');
  await expect(field(head, 'Сума до сплати')).toHaveValue('100,00');

  await choose('Замінити всі');
  await expect(field(head, 'Номер')).toHaveValue('14');
  await expect(field(head, 'Сума до сплати')).toHaveValue(total51300);

  await head.context().close();
});

test('US-16: several totals leave the sums empty with the reason (AC-73)', async ({ browser }) => {
  const head = await uploaded(browser, 'several_totals');
  await readButton(head).click();
  await expectRead(head);
  await expect(head.getByText('Суми модель не заповнила: у документі кілька підсумків.')).toBeVisible();
  await expect(field(head, 'Сума до сплати')).toHaveValue('');

  await head.context().close();
});

async function fillByHand(page: Page) {
  await field(page, 'Номер').fill('7');
  await field(page, 'Сума до сплати').fill('200,00');
  await page.getByRole('button', { name: 'Зберегти' }).click();
  await expect(page.getByText('Перевірте суми', { exact: true })).toBeVisible();
  await page.reload();
  await expect(field(page, 'Номер')).toHaveValue('7');
  await expect(field(page, 'Сума до сплати')).toHaveValue('200,00');
}

test('US-16: after Google refuses, the card is filled by hand (AC-74)', async ({ browser }) => {
  const head = await uploaded(browser, 'refused');
  await readButton(head).click();
  await expect(head.getByText(/^Google не прийняв запит\./)).toBeVisible();
  await expect(field(head, 'Номер')).toHaveValue('');
  await fillByHand(head);

  await head.context().close();
});

test('US-16: with reading off the button is inactive with its reason and the card is filled by hand (AC-74)', async ({ browser }) => {
  const head = await uploaded(browser);
  // The stack has a reader: the document's answer is changed to the one of a server without a key.
  await head.route(/\/api\/governance\/associations\/[^/]+\/documents\/[^/?]+$/, async (route) => {
    const response = await route.fetch();
    await route.fulfill({ response, json: { ...(await response.json()), reading_available: false } });
  });
  await head.reload();
  await expect(readButton(head)).toBeDisabled();
  await expect(readButton(head)).toHaveAccessibleDescription('Читання документів моделлю вимкнене. Заповніть картку вручну.');
  await fillByHand(head);

  await head.context().close();
});
