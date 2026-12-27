import { inflateSync } from 'node:zlib';

import { expect, test, type Browser, type Locator, type Page } from '@playwright/test';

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
const itemDocuments = (page: Page) => page.getByRole('article').first().getByRole('list', { name: 'Документи пункту' });
const backToProtocol = (page: Page) => page.getByRole('link', { name: 'Назад до протоколу' }).first().click();
const section = (page: Page, name: string | RegExp) => page.getByRole('region', { name, exact: true });
const mainButton = (page: Page) => page.getByRole('button', { name: 'Зберегти картки й підтвердити суми' });
const readButton = (scope: Page | Locator) => scope.getByRole('button', { name: 'Заповнити з документа' });
// The documents the address of the window after a split names.
const windowIds = (page: Page) => new URL(page.url()).searchParams.get('ids')!.split(',');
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

type Amount = { amount_kopiyky: number | null; confirmed_at: string | null };
async function cardOf(page: Page, associationId: string, id: string) {
  const res = await api(page).get(`${base(associationId)}/documents/${id}`);
  expect(res.status()).toBe(200);
  return ((await res.json()) as { card: { revision: number; amounts_state: string; total: Amount } }).card;
}

// The bytes behind «Завантажити файл», with the deflated streams of the cut file opened.
async function downloaded(page: Page, scope: Locator) {
  const href = await scope.getByRole('link', { name: 'Завантажити файл' }).getAttribute('href');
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

async function expectInvoice(scope: Locator) {
  await expect(scope.getByLabel('Тип', { exact: true })).toHaveValue('invoice');
  await expect(scope.getByLabel('Номер', { exact: true })).toHaveValue('7/26');
  await expect(scope.getByLabel('Контрагент', { exact: true })).toHaveValue('ФОП Тестовий Тест');
  await expect(scope.getByLabel('Сума до сплати', { exact: true })).toHaveValue(/^12\s000,00$/);
  await expect(scope.getByText('Заповнила модель')).toHaveCount(7);
}

async function expectEstimate(scope: Locator) {
  await expect(scope.getByLabel('Тип', { exact: true })).toHaveValue('estimate');
  await expect(scope.getByLabel('Номер', { exact: true })).toHaveValue('15');
  await expect(scope.getByLabel('Контрагент', { exact: true })).toHaveValue('ТОВ «Приклад-Сервіс»');
  await expect(scope.getByLabel('Сума до сплати', { exact: true })).toHaveValue(/^6\s000,00$/);
  await expect(scope.getByText('Заповнила модель')).toHaveCount(8);
}

test('US-16: one file with two documents is read, split and both are confirmed in one window (AC-78, AC-79, AC-80, AC-82)', async ({ browser }) => {
  test.setTimeout(90_000);
  const { head, associationId, protocolUrl } = await inProtocol(browser);
  await openOriginal(head);
  await expect(head.getByRole('heading', { level: 1, name: 'two.pdf' })).toBeVisible();
  const originalUrl = head.url();
  const originalId = documentId(head);
  const protocolId = new URL(protocolUrl).pathname.split('/').at(-1)!;

  await test.step('reading leaves the form as it was and names both documents (AC-78)', async () => {
    await readButton(head).click();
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

  const invoice = section(head, 'Рахунок № 7/26');
  const estimate = section(head, 'Кошторис № 15');
  let ids: string[] = [];
  let windowUrl = '';

  await test.step('«Розділити» opens one window with both documents, filled and not saved (AC-79, AC-82)', async () => {
    await splitButton(head).click();
    await expect(head).toHaveURL(/\/documents\/split\?/);
    windowUrl = head.url();
    expect(new URL(windowUrl).searchParams.get('protocol')).toBe(protocolId);
    ids = windowIds(head);
    expect(ids).toHaveLength(2);
    expect(ids).not.toContain(originalId);
    await expectInvoice(invoice);
    await expectEstimate(estimate);
    for (const id of ids) expect((await cardOf(head, associationId, id)).revision).toBe(0);
    for (const [scope, own, other] of [
      [invoice, 'first-page', 'second-page'],
      [estimate, 'second-page', 'first-page'],
    ] as const) {
      const pdf = await downloaded(head, scope);
      expect(pageCount(pdf)).toBe(1);
      expect(pdf).toContain(own);
      expect(pdf).not.toContain(other);
    }
    const plan = head.getByText('Що зробить кнопка').locator('..').getByRole('listitem');
    await expect(plan).toHaveText([/Рахунок № 7\/26: Сума до сплати 12\s000,00/, /Кошторис № 15: Сума до сплати 6\s000,00/]);
  });

  await test.step('leaving before the press asks nothing and loses no document', async () => {
    await backToProtocol(head);
    await expect(head).toHaveURL(protocolUrl);
    await expect(head.getByRole('dialog')).toHaveCount(0);
    await expect(itemDocuments(head).getByRole('listitem')).toHaveCount(2);
    for (const id of ids) expect((await cardOf(head, associationId, id)).revision).toBe(0);
    await head.goto(windowUrl);
  });

  await test.step('one press saves both cards and confirms both sums (AC-82)', async () => {
    await expectInvoice(invoice);
    await expectEstimate(estimate);
    await mainButton(head).click();
    await expect(head.getByText('Усі картки збережено.')).toBeVisible();
    const cards = await Promise.all(ids.map((id) => cardOf(head, associationId, id)));
    expect(cards.map((c) => c.total.amount_kopiyky)).toEqual([1200000, 600000]);
    for (const c of cards) {
      expect(c.revision).toBe(2);
      expect(c.amounts_state).toBe('confirmed');
      expect(c.total.confirmed_at).not.toBeNull();
    }
  });

  await test.step('the item rests on both new documents and the original is gone (AC-80)', async () => {
    await head.getByRole('link', { name: 'Назад до протоколу' }).last().click();
    await expect(head).toHaveURL(protocolUrl);
    const inItem = itemDocuments(head).getByRole('listitem');
    await expect(inItem).toHaveCount(2);
    await expect(inItem.filter({ hasText: 'Рахунок № 7/26' })).toHaveCount(1);
    await expect(inItem.filter({ hasText: 'Кошторис № 15' })).toHaveCount(1);

    await openSection(head, 'Документи');
    const rows = head.getByRole('list', { name: 'Документи', exact: true }).getByRole('listitem');
    await expect(rows).toHaveCount(2);
    await expect(rows.filter({ hasText: 'Рахунок № 7/26' })).toContainText('Підтверджено');
    await expect(rows.filter({ hasText: 'Кошторис № 15' })).toContainText('Підтверджено');

    await rows.getByRole('link', { name: /Рахунок № 7\/26/ }).click();
    await expect(head.getByRole('heading', { level: 1, name: 'Рахунок № 7/26' })).toBeVisible();
    await expect(head.getByRole('button', { name: 'Зберегти', exact: true })).toBeVisible();
    await expect(head.getByText('Кошторис № 15')).toHaveCount(0);
    await head.goto(originalUrl);
    await expect(head.getByText('Такого документа немає')).toBeVisible();
  });

  await head.context().close();
});

test('US-16: a page left out blocks the split; a shared page passes and the moved document opens empty (AC-79)', async ({ browser }) => {
  const { head } = await inProtocol(browser);
  await openOriginal(head);
  await readButton(head).click();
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
  await expect(head).toHaveURL(/\/documents\/split\?/);
  await expectInvoice(section(head, 'Рахунок № 7/26'));
  expect(requests).toHaveLength(1);

  // The moved one has no name from the model: it is called by its file.
  const moved = head.getByRole('region', { name: /^(?!Перегляд).*с\. 1–2\.pdf$/ });
  await expect(moved.getByLabel('Номер', { exact: true })).toHaveValue('');
  await expect(moved.getByLabel('Контрагент', { exact: true })).toHaveValue('');
  await expect(moved.getByLabel('Сума до сплати', { exact: true })).toHaveValue('');
  await expect(moved.getByText('Заповнила модель')).toHaveCount(0);
  const pdf = await downloaded(head, moved);
  expect(pageCount(pdf)).toBe(2);
  // It holds both pages, so reading it again finds both documents again.
  await readButton(moved).click();
  await expect(moved.getByText('У файлі кілька документів: 2')).toBeVisible();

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
  await readButton(head).click();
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
