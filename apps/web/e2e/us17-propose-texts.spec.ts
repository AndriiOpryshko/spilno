import { expect, test, type Browser, type Locator, type Page } from '@playwright/test';

import { connected, connectStorage, fillSettings, newProtocol, uploadIntoItem } from './association-support';
import { smallPdf } from './document-support';
import { newEmail, newFiling, settingsLink } from './support';

// US-17 through the screens, with the fake model (SPILNO_DEV_READER, readerfake/writer.go): it asks who pays when no
// sample is sent, adds «Що змінити» to «Розгляд», and «окремо» in «Ваш опис» makes one question of each document
// (AC-26, AC-84–AC-91, AC-97).

const whoPays = 'Хто платить і з яких коштів?';

const texts = (item: Locator) => ['Розгляд', 'Запропонував', 'Вирішили'].map((name) => item.getByRole('textbox', { name, exact: true }));
const proposalOf = (page: Page, n: number) => page.getByRole('region', { name: `Пропозиція моделі до пункту ${n}` });
const beforePdf = (page: Page) => page.getByRole('complementary', { name: 'Перед PDF' });

async function save(page: Page, item: Locator, n = 1) {
  const saved = page.waitForResponse((r) => r.request().method() === 'PUT' && r.url().endsWith('/wording'));
  await item.getByRole('button', { name: `Зберегти пункт ${n}` }).click();
  expect((await saved).status()).toBe(200);
}

// A new association with storage and settings, on a чернетка with one empty item.
async function drafting(browser: Browser) {
  const { f, head } = await connected(browser, newFiling());
  await connectStorage(head, newEmail('osbb-storage'));
  await expect(head.getByText(/^Сховище документів:/)).toBeVisible();
  await fillSettings(head);
  return { f, head };
}

// A PDF uploaded into the only item, its card filled by the fake reader and its sums confirmed.
async function confirmedDocument(page: Page, name: string, number = '14') {
  await uploadIntoItem(page, { name, mimeType: 'application/pdf', buffer: smallPdf(name) });
  await page.getByRole('link', { name: `Відкрити ${name}` }).click();
  await page.getByRole('button', { name: 'Заповнити з документа' }).click();
  await expect(page.getByLabel('Номер', { exact: true })).toHaveValue('14');
  await page.getByLabel('Номер', { exact: true }).fill(number);
  await page.getByRole('button', { name: 'Зберегти', exact: true }).click();
  const confirm = page.getByRole('button', { name: 'Підтвердити', exact: true });
  await confirm.click();
  await expect(confirm).toHaveCount(0);
  await page.getByRole('link', { name: 'Назад до протоколу' }).first().click();
}

test('US-17: sample, document, comment, proposal, one wish, taken and saved', async ({ browser }) => {
  test.setTimeout(120_000);
  const { f, head } = await drafting(browser);

  await test.step('a sample with the share of the house is added in «Налаштування»', async () => {
    await settingsLink(head).click();
    await head.getByRole('button', { name: 'Додати зразок' }).click();
    await head.getByRole('dialog').getByRole('button', { name: 'Частка спільних витрат' }).click();
    const form = head.getByRole('form', { name: 'Новий зразок' });
    // Without its texts the sample is a note with areas, so the fake writes its own wording, the comment in it.
    for (const field of texts(form)) await field.fill('');
    await form.getByLabel('Площа нашого будинку, м²').fill('4000');
    await form.getByLabel('Площа всіх будинків, м²').fill('50000');
    await form.getByRole('button', { name: 'Зберегти' }).click();
    await expect(head.getByText('Зразок збережено')).toBeVisible();
    await head.getByRole('link', { name: 'До протоколів' }).click();
  });

  await newProtocol(head, '2027-01-15', f.fullName);
  const item = head.getByRole('article');
  await confirmedDocument(head, 'estimate.pdf');
  const proposal = proposalOf(head, 1);

  await test.step('the proposal appears beside the text and nothing is in the fields yet', async () => {
    await item.getByLabel('Ваш опис').fill('Замінити циркуляційний насос.');
    await item.getByLabel('Зразок', { exact: true }).selectOption({ label: 'Частка спільних витрат' });
    await item.getByRole('button', { name: 'Запропонувати текст' }).click();
    await expect(proposal).toContainText('Зразок: «Частка спільних витрат»');
    await expect(proposal).toContainText('Замінити циркуляційний насос.');
    await expect(proposal).toContainText(/51\s300,00/);
    for (const field of texts(item)) await expect(field).toHaveValue('');
  });

  await test.step('«Що змінити» redoes it, and a text typed by hand comes back after it', async () => {
    const [, , decision] = texts(item);
    await decision!.fill('Мій власний текст.');
    await proposal.getByRole('button', { name: 'Замінити мій текст' }).click();
    await proposal.getByRole('button', { name: 'Показати пропозицію' }).click();
    await proposal.getByLabel('Що змінити').fill('Роботи виконати до опалювального сезону.');
    await proposal.getByRole('button', { name: 'Оновити пропозицію' }).click();
    await expect(proposal).toContainText('Роботи виконати до опалювального сезону.');
    await expect(proposal.getByLabel('Що змінити')).toHaveValue('');
    await item.getByRole('button', { name: 'Повернути мій текст' }).click();
    await expect(decision!).toHaveValue('Мій власний текст.');
    await decision!.fill('');
    for (const field of texts(item)) await expect(field).toHaveValue('');
  });

  await test.step('the text is taken and saved, and is there after a reload', async () => {
    await proposal.getByRole('button', { name: 'Взяти текст' }).click();
    for (const field of texts(item)) await expect(field).not.toHaveValue('');
    await save(head, item);
    await head.reload();

    const [report, motion, decision] = texts(item);
    await expect(report!).toHaveValue(new RegExp(`^Доповідач: .*Роботи виконати до опалювального сезону\\.$`));
    await expect(motion!).toHaveValue(/^Затвердити кошторис № /);
    await expect(decision!).toHaveValue(/^Затвердити кошторис № .*Частка будинку: /);
    // The values are the card's, the share is 4 000 of 50 000 м² of its total.
    const shown = item.getByRole('group', { name: 'Як буде в тексті' }).last();
    await expect(shown).toContainText(/кошторис № 14 .*сума: 51\s300,00.*Частка будинку: 4\s104,00.*\(8,00\s%\)/);
    await expect(shown).not.toContainText('не підтверджено');
    await expect(proposal).toHaveCount(0);
    await expect(beforePdf(head)).toContainText('Нічого не заважає');
  });

  await head.context().close();
});

test('US-17: the model’s question is answered and two questions become two items with their documents', async ({ browser }) => {
  test.setTimeout(120_000);
  const { f, head } = await drafting(browser);
  await newProtocol(head, '2027-01-15', f.fullName);
  const items = head.getByRole('article');
  await confirmedDocument(head, 'first.pdf');
  await confirmedDocument(head, 'second.pdf', '15');

  await items.getByLabel('Ваш опис').fill('Кожен кошторис окремо.');
  await items.getByRole('button', { name: 'Запропонувати текст' }).click();
  const proposal = proposalOf(head, 1);
  await expect(proposal.getByRole('heading', { name: 'Питання 2' })).toBeVisible();

  // No sample: the model asks, and the answer stands where the text had «___».
  await expect(proposal).toContainText('Кошти: ___');
  await proposal.getByLabel(whoPays).fill('з резервного фонду');
  await proposal.getByRole('button', { name: 'Оновити пропозицію' }).click();
  await expect(proposal).toContainText('Кошти: з резервного фонду');
  await expect(proposal.getByLabel(whoPays)).toHaveCount(0);

  await proposal.getByRole('button', { name: 'Створити 2 пункти' }).click();
  await expect(items).toHaveCount(2);
  await head.reload();
  await expect(items).toHaveCount(2);
  for (const [i, number] of ['14', '15'].entries()) {
    const item = items.nth(i);
    await expect(item.getByRole('list', { name: 'Документи пункту' }).getByRole('listitem')).toHaveCount(1);
    await expect(item.getByRole('button', { name: `Прибрати Кошторис № ${number}` })).toBeVisible();
    await expect(item.getByRole('textbox', { name: 'Вирішили' })).toHaveValue(new RegExp(`Кошторис № ${number}.*Кошти: з резервного фонду\\.$`));
  }
  await expect(beforePdf(head)).toContainText('Нічого не заважає');

  await head.context().close();
});

test('US-17: the three texts are written by hand and the model is never asked', async ({ browser }) => {
  const { f, head } = await connected(browser, newFiling());
  const asked: string[] = [];
  head.on('request', (r) => void (r.url().includes('/proposals') && asked.push(r.url())));
  await fillSettings(head);
  await newProtocol(head, '2027-01-15', f.fullName);
  const item = head.getByRole('article');

  await item.getByLabel('Назва пункту').fill('Прибирання прибудинкової території');
  const typed = ['Доповідач: про стан двору.', 'Провести прибирання.', 'Провести прибирання до 1 квітня.'];
  for (const [i, field] of texts(item).entries()) await field.fill(typed[i]!);
  await save(head, item);
  await head.reload();

  for (const [i, field] of texts(item).entries()) await expect(field).toHaveValue(typed[i]!);
  await expect(beforePdf(head)).toContainText('Нічого не заважає');
  expect(asked).toHaveLength(0);

  await head.context().close();
});
