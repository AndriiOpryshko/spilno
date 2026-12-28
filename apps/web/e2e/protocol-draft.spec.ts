import { readFile } from 'node:fs/promises';

import { expect, test, type Locator, type Page } from '@playwright/test';

import {
  api,
  base,
  connected,
  connectStorage,
  createCase,
  documentFileField,
  fillSettings,
  newProtocol,
  openSection,
  problemOf,
  uploadIntoItem,
} from './association-support';
import { newEmail, newFiling } from './support';

// «Сторінка протоколу» on the real API: the definition of done of T46 (US-15) and of T49 (number, PDF, vote), every
// step through the screens, and what is left of a справа (AC-43, AC-44, AC-66).

const estimate = { name: 'roof-estimate.pdf', mimeType: 'application/pdf', buffer: Buffer.from('%PDF-1.4 test estimate') };
const estimate2 = { ...estimate, name: 'roof-estimate-2.pdf', buffer: Buffer.from('%PDF-1.4 test estimate, revised') };
const title = 'Кошторис № 14';
const makePdf = 'Сформувати PDF і почати голосування';
// The number of the header, with the button that changes it while the protocol is a чернетка.
const numberOf = (page: Page, n: number) => page.getByRole('listitem').filter({ hasText: new RegExp(`^№ ${n}(Змінити)?$`) });
// Types the sum with 20% ПДВ into a card or the sum window, saves it and confirms.
async function confirmSums(page: Page, total: string) {
  await page.getByLabel('Сума до сплати', { exact: true }).fill(total);
  await page.getByLabel('У сумі є ПДВ 20%').check();
  await page.getByRole('button', { name: 'Зберегти', exact: true }).click();
  const confirm = page.getByRole('button', { name: 'Підтвердити', exact: true });
  await confirm.click();
  await expect(confirm).toHaveCount(0);
}

const openCardOfItem = (page: Page) => page.getByRole('article').first().getByRole('link', { name: `Відкрити ${title}` }).click();
const backToProtocol = (page: Page) => page.getByRole('link', { name: 'Назад до протоколу' }).first().click();

test('US-15: from a new protocol to a text whose sum follows the card of its document (AC-55–AC-65)', async ({ browser }) => {
  test.setTimeout(120_000);
  const { f, head } = await connected(browser, newFiling());
  await connectStorage(head, newEmail('osbb-storage'));
  await expect(head.getByText(/^Сховище документів:/)).toBeVisible();
  await fillSettings(head);

  const item = head.getByRole('article').first();
  // Resolves once the server has the wording, so a reload right after does not cut the request off.
  const save = async () => {
    const saved = head.waitForResponse((r) => r.request().method() === 'PUT' && r.url().endsWith('/wording'));
    await item.getByRole('button', { name: 'Зберегти пункт 1' }).click();
    expect((await saved).status()).toBe(200);
  };
  const field = item.getByRole('textbox', { name: 'Вирішили' });
  const shown = item.getByRole('group', { name: 'Як буде в тексті' });
  const checks = head.getByRole('complementary', { name: 'Перед PDF' });

  await test.step('a date and a головуючий open a чернетка with one empty item', async () => {
    await newProtocol(head, '2027-01-15', f.fullName);
    await expect(head.getByText('Засідання 15.01.2027')).toBeVisible();
    await expect(head.getByText(`Головує ${f.fullName}`)).toBeVisible();
    // The number is given at once, from the first number of the settings (AC-100).
    await expect(numberOf(head, 31)).toBeVisible();
    await expect(head.getByRole('article')).toHaveCount(1);
    await item.getByLabel('Назва пункту').fill('Ремонт покрівлі');
    await save();
    await expect(item.getByRole('heading', { name: 'Пункт 1 · Ремонт покрівлі' })).toBeVisible();
  });
  const protocolUrl = head.url();

  await test.step('a document is uploaded in the item and its sums are confirmed on its card', async () => {
    await uploadIntoItem(head, estimate);
    await expect(head.getByLabel(documentFileField)).toHaveCount(0);
    await item.getByRole('link', { name: `Відкрити ${estimate.name}` }).click();
    await head.getByLabel('Тип').selectOption('estimate');
    await head.getByLabel('Номер').fill('14');
    await confirmSums(head, '48 600,00');
    await backToProtocol(head);
    await expect(head).toHaveURL(protocolUrl);
    await expect(item.getByRole('list', { name: 'Документи пункту' })).toContainText(/Сума до сплати 48\s600,00/);
  });

  await test.step('the number and «Сума до сплати» are inserted into the text', async () => {
    const insert = async (name: string) => {
      const select = item.getByLabel('Вставити значення');
      const option = select.locator('option', { hasText: `${title}: ${name} —` });
      await select.selectOption((await option.getAttribute('value'))!);
      await item.getByRole('button', { name: 'Вставити', exact: true }).click();
    };
    await field.fill('Затвердити кошторис № ');
    await insert('Номер');
    await field.pressSequentially(' на суму ');
    await insert('Сума до сплати');
    await expect(field).toHaveValue(`Затвердити кошторис № [${title}: Номер] на суму [${title}: Сума до сплати]`);
    await expect(shown).toContainText(/Затвердити кошторис № 14 на суму 48\s600,00/);
    await save();
    await head.reload();
    await expect(shown).toContainText(/Затвердити кошторис № 14 на суму 48\s600,00/);
  });

  await test.step('a new version has no sums until its card is filled; the text follows the card (AC-60, AC-61)', async () => {
    await openCardOfItem(head);
    await head.getByLabel('Файл нової версії (PDF, JPEG або PNG, до 20 МБ)').setInputFiles(estimate2);
    await head.getByRole('button', { name: 'Завантажити нову версію' }).click();
    await expect(head.getByText('Заповніть картку', { exact: true })).toBeVisible();
    await backToProtocol(head);
    await expect(shown).toContainText('[немає значення]');
    await expect(item.getByRole('note').filter({ hasText: /було 48\s600,00/ })).toBeVisible();

    await openCardOfItem(head);
    await head.getByLabel('Контрагент', { exact: true }).fill('ТОВ Тест Покрівля');
    await confirmSums(head, '51 300,00');
    await backToProtocol(head);
    await expect(shown).toContainText(/51\s300,00/);
    await expect(shown).not.toContainText('не підтверджено');
    const note = item.getByRole('note').filter({ hasText: /було 48\s600,00.*стало 51\s300,00/ });
    await expect(note).toBeVisible();
    await save();
    await expect(note).toHaveCount(0);
  });

  await test.step('the sum is changed from the text through the window (AC-62)', async () => {
    await shown.getByRole('button', { name: `${title}: Сума до сплати: змінити суму` }).click();
    const window = head.getByRole('dialog', { name: `Суми документа «${title}»` });
    await expect(window.getByText('Перед збереженням перевірте суму в самому документі.', { exact: false })).toBeVisible();
    await expect(window.getByText(/Зараз у документі: 51\s300,00 грн/)).toBeVisible();
    await confirmSums(head, '51 600,00');
    await window.getByRole('button', { name: 'Закрити' }).last().click();
    await expect(window).toHaveCount(0);
    await expect(shown).toContainText(/51\s600,00/);
    await save();
    await expect(item.getByRole('note').filter({ hasText: 'стало' })).toHaveCount(0);
  });

  await test.step('a document whose value is in the text stays in the item (AC-63)', async () => {
    await item.getByRole('button', { name: `Прибрати ${title}` }).click();
    await expect(item.getByText('Значення з цього документа стоїть у тексті рішення.', { exact: false })).toBeVisible();
    await head.reload();
    await expect(item.getByRole('list', { name: 'Документи пункту' })).toContainText(title);
    await expect(checks).toContainText('Нічого не заважає');
  });

  await test.step('a sum typed by hand is advised against and blocks nothing (AC-65)', async () => {
    await head.getByRole('button', { name: 'Додати пункт' }).click();
    const second = head.getByRole('article').nth(1);
    await second.getByLabel('Назва пункту').fill('Оплата робіт');
    await second.getByRole('textbox', { name: 'Вирішили' }).fill('Сплатити 15 000 грн');
    await second.getByRole('button', { name: 'Зберегти пункт 2' }).click();
    await expect(checks.getByRole('listitem')).toHaveText([/Пункт 2: суму вписано руками.*\(порада\)/]);
    await expect(checks).toContainText('Нічого не заважає');
    await expect(checks.getByRole('button', { name: makePdf })).toBeEnabled();
  });

  await test.step('a second protocol takes the same document from «Документи» and shows the same sum (AC-58)', async () => {
    await newProtocol(head, '2027-02-05');
    await head.getByRole('button', { name: 'Вибрати із завантажених' }).click();
    const picker = head.getByRole('dialog');
    await picker.getByRole('checkbox', { name: new RegExp(title) }).check();
    await picker.getByRole('button', { name: 'Додати (1)' }).click();
    await expect(head.getByRole('list', { name: 'Документи пункту' })).toContainText(/Сума до сплати 51\s600,00/);

    await openSection(head, 'Документи');
    const row = head.getByRole('list', { name: 'Документи', exact: true }).getByRole('listitem');
    await expect(row).toHaveCount(1);
    await expect(row).toContainText(/У протоколах:/);
    await expect(row.getByRole('link', { name: '15.01.2027' })).toBeVisible();
    await expect(row.getByRole('link', { name: '05.02.2027' })).toBeVisible();
  });

  await test.step('«Протоколи» find both by the counterparty of the card, and the search stays across the tabs', async () => {
    await openSection(head, 'Протоколи');
    const search = head.getByRole('form', { name: 'Пошук протоколів' });
    await search.getByLabel('Контрагент').fill('тест покрівля');
    await search.getByRole('button', { name: 'Знайти' }).click();
    const found = head.getByRole('list', { name: 'Усі протоколи' }).getByRole('listitem');
    await expect(found).toHaveCount(2);
    await head.getByRole('tab', { name: 'Підписані рішення' }).click();
    await expect(head.getByText('Нічого не знайдено')).toBeVisible();
    await head.getByRole('tab', { name: 'Усі', exact: true }).click();
    await expect(search.getByLabel('Контрагент')).toHaveValue('тест покрівля');
    await expect(found).toHaveCount(2);
    await search.getByLabel('Статус').selectOption({ label: 'Підписаний' });
    await search.getByRole('button', { name: 'Знайти' }).click();
    await expect(head.getByText('Нічого не знайдено')).toBeVisible();
    await search.getByLabel('Статус').selectOption({ label: 'Формування' });
    await search.getByRole('button', { name: 'Знайти' }).click();
    await expect(found).toHaveCount(2);
  });

  await head.context().close();
});

test('AC-100–AC-103: the number is changed, the PDF is made and voted on, and made again after a return to forming (AC-31)', async ({
  browser,
}) => {
  const { f, head } = await connected(browser, newFiling());
  await connectStorage(head, newEmail('osbb-storage'));
  await expect(head.getByText(/^Сховище документів:/)).toBeVisible();
  await fillSettings(head);

  const checks = head.getByRole('complementary', { name: 'Перед PDF' });
  const make = checks.getByRole('button', { name: makePdf });
  const item = head.getByRole('article').first();
  const state = (name: 'формування' | 'голосування') => expect(head.getByRole('main').getByText(name, { exact: true })).toBeVisible();
  const number = numberOf(head, 40);
  const pdf = head.getByRole('region', { name: 'PDF протоколу' });
  const earlier = head.getByRole('region', { name: 'Попередні PDF' });
  const own = head.getByRole('group', { name: 'Ваш голос, пункт 1' });
  const tally = (inFavour: number) => head.getByText(`За ${inFavour} · Проти 0 · Утримались 0`, { exact: true });
  const startsAsPdf = async (link: Locator) => {
    const [download] = await Promise.all([head.waitForEvent('download'), link.click()]);
    expect((await readFile(await download.path())).subarray(0, 4).toString()).toBe('%PDF');
  };

  await test.step('a new protocol has its number, which is changed by hand (AC-100, AC-101)', async () => {
    await newProtocol(head, '2027-03-10');
    await expect(numberOf(head, 31)).toBeVisible();
    await head.getByRole('button', { name: 'Змінити номер' }).click();
    const dialog = head.getByRole('dialog', { name: 'Номер протоколу' });
    await dialog.getByRole('textbox', { name: 'Номер протоколу' }).fill('40');
    await dialog.getByRole('button', { name: 'Зберегти' }).click();
    await expect(dialog).toHaveCount(0);
    await expect(number).toBeVisible();
  });

  await test.step('every blocking line of «Перед PDF» is cleared', async () => {
    await expect(make).toBeDisabled();
    await head.getByRole('button', { name: 'Змінити дату чи головуючого' }).click();
    const dialog = head.getByRole('dialog');
    await dialog.getByLabel('Головуючий').selectOption({ label: f.fullName });
    await dialog.getByRole('button', { name: 'Зберегти' }).click();
    await expect(dialog).toHaveCount(0);
    await item.getByLabel('Назва пункту').fill('Ремонт покрівлі');
    await item.getByRole('textbox', { name: 'Вирішили' }).fill('Відремонтувати покрівлю');
    await item.getByRole('button', { name: 'Зберегти пункт 1' }).click();
    await expect(checks).toContainText('Нічого не заважає');
    await expect(make).toBeEnabled();
  });

  await test.step('the PDF is made, the vote opens and is cast (AC-102, AC-31)', async () => {
    await make.click();
    await state('голосування');
    await startsAsPdf(pdf.getByRole('link'));
    await expect(tally(0)).toBeVisible();
    await own.getByRole('button', { name: 'За', exact: true }).click();
    await expect(tally(1)).toBeVisible();
    await expect(earlier).toHaveCount(0);
  });

  await test.step('a return to forming voids the PDF and keeps the number (AC-103)', async () => {
    await head.getByRole('button', { name: 'Повернути до формування' }).click();
    await head.getByRole('dialog').getByRole('button', { name: 'Повернути', exact: true }).click();
    await state('формування');
    await expect(number).toBeVisible();
    await expect(earlier.getByRole('listitem')).toHaveText([/№ 40 ·.*недійсний/]);
    await expect(pdf).toHaveCount(0);
  });

  await test.step('the second PDF has the same number and its vote is empty', async () => {
    await make.click();
    await state('голосування');
    await expect(number).toBeVisible();
    await startsAsPdf(pdf.getByRole('link'));
    await expect(tally(0)).toBeVisible();
    await expect(own.getByRole('button', { name: 'За', exact: true })).toHaveAttribute('aria-pressed', 'false');
    await expect(earlier.getByRole('listitem')).toHaveText([/№ 40 ·.*недійсний/]);
  });

  await head.context().close();
});

test('AC-66: a draft started from a справа opens with its name, and the old addresses lead to «Документи» (AC-43, AC-44)', async ({
  browser,
}) => {
  const { head, associationId } = await connected(browser, newFiling());
  await fillSettings(head);

  const caseId = await createCase(head, associationId, 'Гідроізоляція покрівлі');
  const meeting = await api(head).post(`${base(associationId)}/meetings`, { data: { title: 'Січневе засідання', held_at: '2027-01-15T16:00:00Z' } });
  expect(meeting.status()).toBe(201);
  const { id: meetingId } = (await meeting.json()) as { id: string };
  const draft = await api(head).post(`${base(associationId)}/meetings/${meetingId}/agenda-items`, { data: { case_id: caseId } });
  expect(draft.status()).toBe(201);

  // A full load: the section is already open, so a click on it would not read the list made over the API.
  await head.goto(`/o/${associationId}/protocols`);
  await head.getByRole('link', { name: /Гідроізоляція покрівлі/ }).click();
  await expect(head.getByRole('article').getByLabel('Назва пункту')).toHaveValue('Гідроізоляція покрівлі');
  await expect(head.locator('aside').getByRole('link', { name: 'Справи' })).toHaveCount(0);

  for (const address of ['/cases', `/cases/${caseId}`, `/o/${associationId}/cases`, `/o/${associationId}/cases/${caseId}/protocol`]) {
    await head.goto(address);
    await expect(head, address).toHaveURL(`/o/${associationId}/documents`);
    await expect(head.getByRole('heading', { level: 1, name: 'Документи' })).toBeVisible();
  }

  // The справа of a protocol is not deleted (AC-43); the чернетка goes for good and the справа may go then (AC-44).
  const deleteCase = () => api(head).delete(`${base(associationId)}/cases/${caseId}`);
  expect(await problemOf(await deleteCase())).toMatchObject({ status: 409 });
  await openSection(head, 'Протоколи');
  await head.getByRole('link', { name: /Гідроізоляція покрівлі/ }).click();
  // The list has a delete button of its own for the row: wait for the page before pressing its one.
  await expect(head.getByRole('article')).toBeVisible();
  await head.getByRole('button', { name: 'Видалити чернетку' }).click();
  await head.getByRole('dialog').getByRole('button', { name: 'Видалити', exact: true }).click();
  await expect(head.getByText('Протоколів ще немає')).toBeVisible();
  expect((await deleteCase()).status()).toBe(204);

  await head.context().close();
});
