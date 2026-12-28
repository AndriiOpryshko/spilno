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
// The number in the header of the protocol's page; a чернетка and a vote have none.
const numberOf = (page: Page, n: number | string = '\\d+') => page.getByRole('listitem').filter({ hasText: new RegExp(`^№ ${n}$`) });
const stateIs = (page: Page, name: 'формування' | 'голосування' | 'готовий до підпису') =>
  expect(page.getByRole('main').getByText(name, { exact: true })).toBeVisible();

// The link downloads a PDF file under `name`.
async function downloadsPdf(page: Page, link: Locator, name: string) {
  const [download] = await Promise.all([page.waitForEvent('download'), link.click()]);
  expect((await readFile(await download.path())).subarray(0, 4).toString()).toBe('%PDF');
  // The name is read from the header: Chromium turns a Cyrillic one into «download» under a non-UTF-8 locale.
  const disposition = (await api(page).get((await link.getAttribute('href'))!)).headers()['content-disposition'];
  expect(decodeURIComponent(disposition ?? '')).toBe(`attachment; filename*=utf-8''${name}`);
}

async function finishVoting(page: Page, notVoted: number) {
  await page.getByRole('button', { name: 'Завершити голосування' }).click();
  const dialog = page.getByRole('dialog', { name: 'Завершити голосування?' });
  const warning = dialog.getByText('проголосували не за всі пункти');
  if (notVoted) await expect(warning).toContainText(`: ${notVoted}.`);
  else await expect(warning).toHaveCount(0);
  await dialog.getByRole('button', { name: 'Завершити', exact: true }).click();
  await stateIs(page, 'готовий до підпису');
}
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
    // No number before the vote is finished (AC-100).
    await expect(numberOf(head)).toHaveCount(0);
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

test('AC-100–AC-103, AC-115, AC-116: preview and vote without a number, the number on finishing, number and date changed, a return and a second vote', async ({
  browser,
}) => {
  test.setTimeout(90_000);
  const { f, head } = await connected(browser, newFiling());
  await connectStorage(head, newEmail('osbb-storage'));
  await expect(head.getByText(/^Сховище документів:/)).toBeVisible();
  await fillSettings(head);

  const checks = head.getByRole('complementary', { name: 'Перед PDF' });
  const make = checks.getByRole('button', { name: makePdf });
  const item = head.getByRole('article').first();
  const preview = head.getByRole('region', { name: 'Проєкт протоколу' });
  const final = head.getByRole('region', { name: 'PDF для підпису' });
  const earlier = head.getByRole('region', { name: 'Попередні PDF' }).getByRole('listitem');
  const voidPreview = earlier.filter({ hasText: /^Проєкт ·.*недійсний/ });
  const voidFinal = (n: number) => earlier.filter({ hasText: new RegExp(`^№ ${n} ·.*недійсний`) });
  const own = head.getByRole('group', { name: 'Ваш голос, пункт 1' });
  const tally = (inFavour: number) => head.getByText(`За ${inFavour} · Проти 0 · Утримались 0`, { exact: true });

  await test.step('a new protocol has no number, and every blocking line of «Перед PDF» is cleared (AC-100)', async () => {
    await newProtocol(head, '2027-03-10');
    await expect(numberOf(head)).toHaveCount(0);
    await expect(make).toBeDisabled();
    await head.getByRole('button', { name: 'Змінити дату чи головуючого' }).click();
    const dialog = head.getByRole('dialog');
    await dialog.getByLabel('Головуючий').selectOption({ label: f.fullName });
    await dialog.getByRole('button', { name: 'Зберегти' }).click();
    await expect(dialog).toHaveCount(0);
    await item.getByLabel('Назва пункту').fill('Ремонт покрівлі');
    // The meeting's date twice: typed by hand and inserted as a value, which a later change of the date treats apart.
    await item.getByRole('textbox', { name: 'Вирішили' }).fill('Відремонтувати покрівлю після 10.03.2027, засідання ');
    const select = item.getByLabel('Вставити значення');
    await select.selectOption((await select.locator('option', { hasText: 'Засідання: Дата' }).getAttribute('value'))!);
    await item.getByRole('button', { name: 'Вставити', exact: true }).click();
    await item.getByRole('button', { name: 'Зберегти пункт 1' }).click();
    await expect(checks).toContainText('Нічого не заважає');
    await expect(make).toBeEnabled();
  });

  await test.step('the preview is made and voted on without a number (AC-102, AC-31)', async () => {
    await make.click();
    await stateIs(head, 'голосування');
    await expect(numberOf(head)).toHaveCount(0);
    await downloadsPdf(head, preview.getByRole('link'), 'Проєкт протоколу від 10.03.2027.pdf');
    await expect(tally(0)).toBeVisible();
    await own.getByRole('button', { name: 'За', exact: true }).click();
    await expect(tally(1)).toBeVisible();
    await expect(earlier).toHaveCount(0);
  });

  await test.step('the finished vote gives the number and the final PDF, the preview is void (AC-115)', async () => {
    await finishVoting(head, 0);
    await expect(numberOf(head, 31)).toBeVisible();
    await downloadsPdf(head, final.getByRole('link'), 'Протокол № 31 від 10.03.2027.pdf');
    await expect(earlier).toHaveCount(1);
    await expect(voidPreview).toHaveCount(1);
  });

  await test.step('the number is changed by hand, the PDF made again (AC-101)', async () => {
    await head.getByRole('button', { name: 'Змінити номер' }).click();
    const dialog = head.getByRole('dialog', { name: 'Номер протоколу' });
    await expect(dialog).toContainText('Теперішній PDF стане недійсним');
    await dialog.getByRole('textbox', { name: 'Номер протоколу' }).fill('40');
    await dialog.getByRole('button', { name: 'Зберегти' }).click();
    await expect(dialog).toHaveCount(0);
    await expect(numberOf(head, 40)).toBeVisible();
    await expect(voidFinal(31)).toHaveCount(1);
    await downloadsPdf(head, final.getByRole('link'), 'Протокол № 40 від 10.03.2027.pdf');
  });

  await test.step('the date is changed, with the warnings that apply to it (AC-116)', async () => {
    await head.getByRole('button', { name: 'Змінити дату' }).click();
    const dialog = head.getByRole('dialog', { name: 'Змінити дату засідання' });
    await expect(dialog).toContainText('Теперішній PDF стане недійсним');
    const date = dialog.getByLabel('Дата засідання');
    const warnings = dialog.getByRole('status').locator('p');
    const board = /На цю дату склад правління інший/;
    const texts = [/Дата, вставлена в текст, теж зміниться/, /Дата, набрана в тексті руками, залишиться старою/];
    // Before anybody's term there is another board.
    await date.fill('2024-12-02');
    await expect(warnings).toHaveText([board, ...texts]);
    await date.fill('2027-03-12');
    await expect(warnings).toHaveText(texts);
    await dialog.getByRole('button', { name: 'Зберегти' }).click();
    await expect(dialog).toHaveCount(0);
    await expect(head.getByText('Засідання 12.03.2027')).toBeVisible();
    await expect(numberOf(head, 40)).toBeVisible();
    await expect(voidFinal(40)).toHaveCount(1);
    await downloadsPdf(head, final.getByRole('link'), 'Протокол № 40 від 12.03.2027.pdf');
    await expect(tally(1)).toBeVisible();
  });

  await test.step('a return to forming voids every PDF and releases the number (AC-103)', async () => {
    await head.getByRole('button', { name: 'Повернути до формування' }).click();
    const dialog = head.getByRole('dialog');
    await expect(dialog).toContainText('номер 40 звільниться');
    await dialog.getByRole('button', { name: 'Повернути', exact: true }).click();
    await stateIs(head, 'формування');
    await expect(numberOf(head)).toHaveCount(0);
    // The preview, № 31, № 40 of the old date and № 40 of the new one.
    await expect(earlier).toHaveText([/недійсний/, /недійсний/, /недійсний/, /недійсний/]);
    await expect(final).toHaveCount(0);
  });

  await test.step('the second vote is empty and may be finished without it: the released number is free again', async () => {
    await make.click();
    await stateIs(head, 'голосування');
    await expect(numberOf(head)).toHaveCount(0);
    await expect(tally(0)).toBeVisible();
    await expect(own.getByRole('button', { name: 'За', exact: true })).toHaveAttribute('aria-pressed', 'false');
    await finishVoting(head, 1);
    await expect(numberOf(head, 31)).toBeVisible();
    await expect(voidPreview).toHaveCount(2);
    await downloadsPdf(head, final.getByRole('link'), 'Протокол № 31 від 12.03.2027.pdf');
  });

  await head.context().close();
});

test('AC-117: protocols numbered against their dates are renumbered after the list of old and new numbers is accepted', async ({ browser }) => {
  test.setTimeout(90_000);
  const { f, head } = await connected(browser, newFiling());
  await connectStorage(head, newEmail('osbb-storage'));
  await expect(head.getByText(/^Сховище документів:/)).toBeVisible();
  await fillSettings(head);

  const item = head.getByRole('article').first();
  // The later meeting is finished first, so it takes the smaller number.
  const finished = async (date: string, subject: string, number: number) => {
    await newProtocol(head, date, f.fullName);
    await item.getByLabel('Назва пункту').fill(subject);
    await item.getByRole('textbox', { name: 'Вирішили' }).fill('Погодити роботи');
    await item.getByRole('button', { name: 'Зберегти пункт 1' }).click();
    await head.getByRole('button', { name: makePdf }).click();
    await stateIs(head, 'голосування');
    await finishVoting(head, 1);
    await expect(numberOf(head, number)).toBeVisible();
  };
  await finished('2027-05-20', 'Травневе питання', 31);
  await finished('2027-04-01', 'Квітневе питання', 32);

  await head.getByText('Номери йдуть не за датами').waitFor();
  await head.getByRole('link', { name: 'До списку протоколів' }).click();
  await head.getByRole('button', { name: 'Перенумерувати за датами' }).click();
  const dialog = head.getByRole('dialog', { name: 'Перенумерувати за датами?' });
  await expect(dialog).toContainText('старі стануть недійсними');
  await expect(dialog.getByRole('list', { name: 'Нові номери' }).getByRole('listitem')).toHaveText([
    /№ 32 → № 31.*01\.04\.2027/,
    /№ 31 → № 32.*20\.05\.2027/,
  ]);
  await dialog.getByRole('button', { name: 'Перенумерувати', exact: true }).click();
  await expect(dialog).toHaveCount(0);
  const list = head.getByRole('list', { name: 'Усі протоколи' });
  await expect(list.getByRole('link', { name: /Квітневе питання/ })).toContainText('№ 31 ·');
  await expect(list.getByRole('link', { name: /Травневе питання/ })).toContainText('№ 32 ·');
  await expect(head.getByRole('button', { name: 'Перенумерувати за датами' })).toBeDisabled();

  await list.getByRole('link', { name: /Квітневе питання/ }).click();
  await expect(numberOf(head, 31)).toBeVisible();
  await expect(head.getByRole('region', { name: 'Попередні PDF' }).getByRole('listitem').filter({ hasText: /^№ 32 ·.*недійсний/ })).toHaveCount(1);
  await downloadsPdf(head, head.getByRole('region', { name: 'PDF для підпису' }).getByRole('link'), 'Протокол № 31 від 01.04.2027.pdf');
  await expect(head.getByText('Номери йдуть не за датами')).toHaveCount(0);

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
