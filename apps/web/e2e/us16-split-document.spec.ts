import { inflateSync } from 'node:zlib';

import { expect, test, type Browser, type Page } from '@playwright/test';

import { api, base, connected, connectStorage, fillSettings, newProtocol, openSection, uploadIntoItem } from './association-support';
import { smallPdf } from './document-support';
import { newEmail, newFiling } from './support';

// US-16, a file that holds several documents, through the screens and with the fake reader: its answer
// `two_documents` is an invoice on page 1 and an estimate on page 2 (AC-78–AC-80).

const twoDocuments = () => ({
  name: 'two.pdf',
  mimeType: 'application/pdf',
  buffer: smallPdf('spilno-fake:two_documents first-page', 'second-page'),
});

const field = (page: Page, label: string) => page.getByLabel(label, { exact: true });
const offer = (page: Page) => page.getByRole('region', { name: 'У файлі кілька документів: 2' });
const splitButton = (page: Page) => page.getByRole('button', { name: 'Розділити', exact: true });
const siblings = (page: Page) => page.getByRole('navigation', { name: 'Документи з цього файлу' });
const itemDocuments = (page: Page) => page.getByRole('article').first().getByRole('list', { name: 'Документи пункту' });
const backToProtocol = (page: Page) => page.getByRole('link', { name: 'Назад до протоколу' }).first().click();
const documentId = (page: Page) => new URL(page.url()).pathname.split('/').at(-1)!;

// The page of a `first`/`last` input of the n-th document of the offer.
const border = (page: Page, n: number, side: 'Зі сторінки' | 'До сторінки') => offer(page).getByLabel(`Документ ${n}, ${side}`);

// A чернетка with one item, and the two-page file uploaded in it.
async function inProtocol(browser: Browser) {
  const { head, associationId } = await connected(browser, newFiling());
  await connectStorage(head, newEmail('osbb-storage'));
  await expect(head.getByText(/^Сховище документів:/)).toBeVisible();
  await fillSettings(head);
  await newProtocol(head, '2027-01-15');
  const protocolUrl = head.url();
  await uploadIntoItem(head, twoDocuments());
  await expect(itemDocuments(head).getByRole('listitem')).toHaveCount(1);
  return { head, associationId, protocolUrl };
}

const openOriginal = (page: Page) => page.getByRole('article').first().getByRole('link', { name: 'Відкрити two.pdf' }).click();

async function cardOf(page: Page, associationId: string, id: string) {
  const res = await api(page).get(`${base(associationId)}/documents/${id}`);
  expect(res.status()).toBe(200);
  return ((await res.json()) as { card: { revision: number } }).card;
}

// The bytes behind «Завантажити файл», with the deflated streams of the cut file opened.
async function downloaded(page: Page) {
  const href = await page.getByRole('link', { name: 'Завантажити файл' }).getAttribute('href');
  const res = await api(page).get(href!);
  expect(res.status()).toBe(200);
  const raw = (await res.body()).toString('latin1');
  const streams = [...raw.matchAll(/stream\r?\n([\s\S]*?)\r?\nendstream/g)].map(([, data]) => {
    try {
      return inflateSync(Buffer.from(data!, 'latin1')).toString('latin1');
    } catch {
      return data!;
    }
  });
  return [raw, ...streams].join('\n');
}
const pageCount = (pdf: string) => pdf.match(/\/Type\s*\/Page(?![A-Za-z])/g)?.length;

async function saveAndConfirm(page: Page) {
  await page.getByRole('button', { name: 'Зберегти', exact: true }).click();
  const confirm = page.getByRole('button', { name: 'Підтвердити', exact: true });
  await confirm.click();
  await expect(confirm).toHaveCount(0);
  await expect(page.getByText('Підтверджено', { exact: true })).toBeVisible();
}

async function expectInvoice(page: Page) {
  await expect(field(page, 'Тип')).toHaveValue('invoice');
  await expect(field(page, 'Номер')).toHaveValue('7/26');
  await expect(field(page, 'Контрагент')).toHaveValue('ФОП Тестовий Тест');
  await expect(field(page, 'Сума до сплати')).toHaveValue(/^12\s000,00$/);
  await expect(page.getByText('Заповнила модель')).toHaveCount(6);
}

async function expectEstimate(page: Page) {
  await expect(field(page, 'Тип')).toHaveValue('estimate');
  await expect(field(page, 'Номер')).toHaveValue('15');
  await expect(field(page, 'Контрагент')).toHaveValue('ТОВ «Приклад-Сервіс»');
  await expect(field(page, 'Сума до сплати')).toHaveValue(/^6\s000,00$/);
  await expect(page.getByText('Заповнила модель')).toHaveCount(7);
}

test('US-16: one file with two documents is read, split and both are saved (AC-78, AC-79, AC-80)', async ({ browser }) => {
  test.setTimeout(90_000);
  const { head, associationId, protocolUrl } = await inProtocol(browser);
  await openOriginal(head);
  await expect(head.getByRole('heading', { level: 1, name: 'two.pdf' })).toBeVisible();
  const originalUrl = head.url();
  const originalId = documentId(head);

  await test.step('reading leaves the form as it was and names both documents (AC-78)', async () => {
    await head.getByRole('button', { name: 'Заповнити з документа' }).click();
    const parts = offer(head).getByRole('listitem');
    await expect(parts).toHaveCount(2);
    await expect(parts.nth(0)).toContainText('Рахунок № 7/26');
    await expect(parts.nth(0)).toContainText(/12\s000,00/);
    await expect(parts.nth(1)).toContainText('Кошторис № 15');
    await expect(parts.nth(1)).toContainText(/6\s000,00/);
    for (const n of [1, 2]) {
      await expect(border(head, n, 'Зі сторінки')).toHaveValue(String(n));
      await expect(border(head, n, 'До сторінки')).toHaveValue(String(n));
    }
    await expect(field(head, 'Номер')).toHaveValue('');
    await expect(field(head, 'Контрагент')).toHaveValue('');
    await expect(field(head, 'Сума до сплати')).toHaveValue('');
    await expect(head.getByText('Заповнила модель')).toHaveCount(0);
  });

  await test.step('«Розділити» opens the first document, filled and not saved (AC-79)', async () => {
    await splitButton(head).click();
    await expect(head).toHaveURL(/[?&]split=/);
    await expectInvoice(head);
    expect(documentId(head)).not.toBe(originalId);
    expect((await cardOf(head, associationId, documentId(head))).revision).toBe(0);
    const pdf = await downloaded(head);
    expect(pageCount(pdf)).toBe(1);
    expect(pdf).toContain('first-page');
    expect(pdf).not.toContain('second-page');
  });
  const invoiceId = documentId(head);

  await test.step('the link to the other one asks nothing about unsaved values; both are saved', async () => {
    await siblings(head).getByRole('link', { name: 'Кошторис № 15' }).click();
    await expectEstimate(head);
    expect(documentId(head)).not.toBe(invoiceId);
    expect((await cardOf(head, associationId, documentId(head))).revision).toBe(0);
    const pdf = await downloaded(head);
    expect(pageCount(pdf)).toBe(1);
    expect(pdf).toContain('second-page');
    expect(pdf).not.toContain('first-page');
    await saveAndConfirm(head);

    await siblings(head).getByRole('link', { name: 'Рахунок № 7/26' }).click();
    await expectInvoice(head);
    await saveAndConfirm(head);
  });

  await test.step('the item rests on both new documents and the original is gone (AC-80)', async () => {
    await backToProtocol(head);
    await expect(head).toHaveURL(protocolUrl);
    const inItem = itemDocuments(head).getByRole('listitem');
    await expect(inItem).toHaveCount(2);
    await expect(inItem.filter({ hasText: 'Рахунок № 7/26' })).toHaveCount(1);
    await expect(inItem.filter({ hasText: 'Кошторис № 15' })).toHaveCount(1);

    await openSection(head, 'Документи');
    const rows = head.getByRole('list', { name: 'Документи', exact: true }).getByRole('listitem');
    await expect(rows).toHaveCount(2);
    await expect(rows.filter({ hasText: 'Рахунок № 7/26' })).toHaveCount(1);
    await expect(rows.filter({ hasText: 'Кошторис № 15' })).toHaveCount(1);
    await head.goto(originalUrl);
    await expect(head.getByText('Такого документа немає')).toBeVisible();
  });

  await head.context().close();
});

test('US-16: a page left out blocks the split; a shared page passes and the moved document opens empty (AC-79)', async ({ browser }) => {
  const { head } = await inProtocol(browser);
  await openOriginal(head);
  await head.getByRole('button', { name: 'Заповнити з документа' }).click();
  const requests: string[] = [];
  head.on('request', (r) => void (r.method() === 'POST' && /split/.test(new URL(r.url()).pathname) && requests.push(r.url())));

  await border(head, 2, 'Зі сторінки').fill('1');
  await border(head, 2, 'До сторінки').fill('1');
  await expect(offer(head).getByText('Ці сторінки не належать жодному документу: 2.')).toBeVisible();
  await expect(splitButton(head)).toBeDisabled();
  await expect(splitButton(head)).toHaveAccessibleDescription('Ці сторінки не належать жодному документу: 2.');

  await offer(head).getByRole('button', { name: 'Закрити' }).click();
  await expect(splitButton(head)).toHaveCount(0);
  await expect(field(head, 'Номер')).toHaveValue('');
  expect(requests).toHaveLength(0);
  await offer(head).getByRole('button', { name: 'Показати' }).click();

  // Pages 1 and 1–2: page 1 goes to both.
  await border(head, 2, 'До сторінки').fill('2');
  await expect(offer(head).getByText('Сторінки змінені: цей документ відкриється порожнім, його можна прочитати ще раз.')).toHaveCount(1);
  await splitButton(head).click();
  await expect(head).toHaveURL(/[?&]split=/);
  await expectInvoice(head);
  expect(requests).toHaveLength(1);

  // The moved one has no sibling name from the model: it is called by its file.
  await siblings(head).getByRole('link', { name: /с\. 1–2\.pdf$/ }).click();
  await expect(head.getByRole('heading', { level: 1, name: /с\. 1–2\.pdf$/ })).toBeVisible();
  await expect(field(head, 'Номер')).toHaveValue('');
  await expect(field(head, 'Контрагент')).toHaveValue('');
  await expect(field(head, 'Сума до сплати')).toHaveValue('');
  await expect(head.getByText('Заповнила модель')).toHaveCount(0);
  const pdf = await downloaded(head);
  expect(pageCount(pdf)).toBe(2);
  // It holds both pages, so reading it again finds both documents again.
  await head.getByRole('button', { name: 'Заповнити з документа' }).click();
  await expect(offer(head).getByRole('listitem')).toHaveCount(2);

  await head.context().close();
});

test('US-16: a document whose value stands in the text is not split (AC-80)', async ({ browser }) => {
  const { head, protocolUrl } = await inProtocol(browser);
  await openOriginal(head);
  await field(head, 'Номер').fill('99');
  await head.getByRole('button', { name: 'Зберегти', exact: true }).click();
  await expect(head.getByRole('heading', { level: 1, name: /99/ })).toBeVisible();
  const originalUrl = head.url();
  await backToProtocol(head);
  await expect(head).toHaveURL(protocolUrl);

  const item = head.getByRole('article').first();
  const select = item.getByLabel('Вставити значення');
  await select.selectOption((await select.locator('option', { hasText: ': Номер —' }).getAttribute('value'))!);
  await item.getByRole('button', { name: 'Вставити', exact: true }).click();
  const saved = head.waitForResponse((r) => r.request().method() === 'PUT' && r.url().endsWith('/wording'));
  await item.getByRole('button', { name: 'Зберегти пункт 1' }).click();
  expect((await saved).status()).toBe(200);

  await head.goto(originalUrl);
  await head.getByRole('button', { name: 'Заповнити з документа' }).click();
  await head.getByRole('dialog', { name: 'Деякі поля вже заповнені' }).getByRole('button', { name: 'Лише порожні' }).click();
  await splitButton(head).click();
  await expect(head.getByText('Спершу приберіть значення цього документа з тексту протоколу.')).toBeVisible();
  await expect(head).toHaveURL(originalUrl);

  await head.reload();
  await expect(field(head, 'Номер')).toHaveValue('99');
  await openSection(head, 'Документи');
  await expect(head.getByRole('list', { name: 'Документи', exact: true }).getByRole('listitem')).toHaveCount(1);

  await head.context().close();
});
