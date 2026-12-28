import { readFile } from 'node:fs/promises';

import { expect, test, type Locator, type Page } from '@playwright/test';

import { addBoardMember, connected, connectStorage, fillSettings, newProtocol, openRoster, openSection } from './association-support';
import { newEmail, newFiling } from './support';

// T29 on the real API with the fake storage and the fake reader: a protocol is signed with its scan, corrected and
// renumbered. A file with `spilno-fake:signed` says what the fake reads on it (adapters/readerfake).

const scanFile = (name: string, lines: string[]) => ({ name, mimeType: 'application/pdf', buffer: Buffer.from(['%PDF-1.4', 'spilno-fake:signed', ...lines, ''].join('\n')) });

async function downloads(page: Page, link: Locator, content: Buffer) {
  const [download] = await Promise.all([page.waitForEvent('download'), link.click()]);
  expect(await readFile(await download.path())).toEqual(content);
}

test('AC-14, AC-136, AC-138, AC-139, AC-142: a protocol is signed with its scan, corrected, then renumbered', async ({ browser }) => {
  test.setTimeout(180_000);
  const { f, head } = await connected(browser, newFiling());
  const second = 'Друга Тестова Особа';
  await openRoster(head);
  await addBoardMember(head, { fullName: second, email: newEmail('member'), termStart: '2025-01-01' });
  await connectStorage(head, newEmail('osbb-storage'));
  await expect(head.getByText(/^Сховище документів:/)).toBeVisible();
  await fillSettings(head);

  const item = head.getByRole('article').first();
  // The later meeting is finished first, so it takes the smaller number and the two are out of date order.
  const finished = async (date: string, subject: string) => {
    await newProtocol(head, date, f.fullName);
    await item.getByLabel('Назва пункту').fill(subject);
    await item.getByRole('textbox', { name: 'Вирішили' }).fill('Погодити роботи');
    await item.getByRole('button', { name: 'Зберегти пункт 1' }).click();
    await head.getByRole('button', { name: 'Сформувати PDF і почати голосування' }).click();
    await head.getByRole('button', { name: 'Завершити голосування' }).click();
    await head.getByRole('dialog', { name: 'Завершити голосування?' }).getByRole('button', { name: 'Завершити', exact: true }).click();
    await expect(head.getByRole('button', { name: 'Завантажити підписаний скан' })).toBeVisible();
    return head.url();
  };
  const protocolUrl = await finished('2027-05-20', 'Травневе питання');
  await finished('2027-04-01', 'Квітневе питання');

  const read = ['date=2027-05-20', `code=${f.code}`, 'item=Травневе питання'];
  const wrong = scanFile('wrong.pdf', ['number=99', ...read]);
  const right = scanFile('signed.pdf', ['number=31', ...read]);
  const redated = scanFile('signed-again.pdf', ['number=31', 'date=2027-05-21', `code=${f.code}`, 'item=Травневе питання']);
  const votes = (form: Locator, name: 'За' | 'Проти' | 'Утримались') => form.getByRole('spinbutton', { name, exact: true });

  await test.step('the form starts empty; a scan that differs is named and needs a confirmation, a fitting one does not', async () => {
    await head.goto(protocolUrl);
    await head.getByRole('button', { name: 'Завантажити підписаний скан' }).click();
    const form = head.getByRole('dialog', { name: 'Завантажити підписаний скан' });
    await expect(form).toContainText('Google Gemini');
    for (const name of [f.fullName, second]) await expect(form.getByRole('checkbox', { name })).not.toBeChecked();
    for (const name of ['За', 'Проти', 'Утримались'] as const) await expect(votes(form, name)).toHaveValue('');

    const file = form.getByLabel('Підписаний скан', { exact: true });
    const confirm = form.getByRole('checkbox', { name: 'Це той протокол, завантажити' });
    await file.setInputFiles(wrong);
    await expect(form.getByText('на скані № 99, у протоколі № 31')).toBeVisible();
    await confirm.check();
    await file.setInputFiles(right);
    await expect(form.getByText('Скан схожий на цей протокол')).toBeVisible();
    await expect(confirm).toHaveCount(0);

    await form.getByRole('checkbox', { name: f.fullName }).check();
    await form.getByRole('checkbox', { name: second }).check();
    await votes(form, 'За').fill('2');
    await votes(form, 'Проти').fill('0');
    await votes(form, 'Утримались').fill('0');
    await form.getByRole('button', { name: 'Завантажити', exact: true }).click();
    await expect(head).toHaveURL(/\/registry\/[^/]+$/);
  });
  const signedUrl = head.url();
  const present = head.getByRole('list', { name: 'Були присутні' }).getByRole('listitem');
  const decisions = head.getByRole('list', { name: 'Рішення підписаних протоколів' }).getByRole('listitem');

  await test.step('it is on its page with the votes and who was present, and in «Підписані рішення»', async () => {
    await expect(head.getByRole('heading', { level: 1, name: 'Протокол № 31' })).toBeVisible();
    await expect(head.getByText('за 2 · проти 0 · утрим. 0')).toBeVisible();
    await expect(present).toHaveText([f.fullName, second].sort());
    await head.goto(protocolUrl);
    await expect(head).toHaveURL(signedUrl);
    await openSection(head, 'Протоколи');
    await head.getByRole('tab', { name: 'Підписані рішення' }).click();
    await expect(decisions.filter({ hasText: 'Травневе питання' })).toContainText('№ 31');
  });

  await test.step('the scan and a vote are corrected with a reason; the earlier version and its scan stay', async () => {
    await head.goto(signedUrl);
    await head.getByRole('button', { name: 'Виправити скан чи дані' }).click();
    const form = head.getByRole('dialog', { name: 'Виправити скан чи дані' });
    await expect(form.getByRole('checkbox', { name: second })).toBeChecked();
    await expect(votes(form, 'За')).toHaveValue('2');
    await form.getByLabel('Інший скан (необов’язково)').setInputFiles(redated);
    await expect(form.getByText('на скані дата 21.05.2027, у протоколі 20.05.2027')).toBeVisible();
    await votes(form, 'За').fill('1');
    await votes(form, 'Проти').fill('1');
    await form.getByLabel('Причина').fill('Помилка в голосах');
    const save = form.getByRole('button', { name: 'Зберегти виправлення' });
    await save.click();
    await expect(form.getByText('Перевірте відмінності й підтвердьте.')).toBeVisible();
    await form.getByRole('checkbox', { name: 'Це той протокол, завантажити' }).check();
    await save.click();
    await expect(form).toHaveCount(0);

    await expect(head.getByRole('heading', { name: 'Історія виправлень' })).toBeVisible();
    await expect(head.getByText('за 1 · проти 1 · утрим. 0')).toBeVisible();
    const earlier = head.getByRole('article', { name: 'Версія 1' });
    await expect(earlier).toContainText('Помилка в голосах');
    await expect(earlier).toContainText('за 2 · проти 0 · утрим. 0');
    await downloads(head, earlier.getByRole('link'), right.buffer);
    // The first of «Файли» is the current scan; spilno names the stored file itself.
    await downloads(head, head.getByRole('region', { name: 'Файли' }).getByRole('listitem').first().getByRole('link'), redated.buffer);
  });

  await test.step('renumbering changes the signed one too, and both numbers are shown and found', async () => {
    await openSection(head, 'Протоколи');
    await head.getByRole('button', { name: 'Перенумерувати за датами' }).click();
    const dialog = head.getByRole('dialog', { name: 'Перенумерувати за датами?' });
    await expect(dialog.getByRole('list', { name: 'Нові номери' }).getByRole('listitem')).toHaveText([/№ 32 → № 31.*01\.04\.2027/]);
    const signed = dialog.getByRole('region', { name: 'Підписані протоколи' });
    await expect(signed).toContainText('лишиться старий номер');
    await expect(signed.getByRole('listitem')).toHaveText([/№ 31 → № 32.*20\.05\.2027/]);
    await dialog.getByRole('button', { name: 'Перенумерувати', exact: true }).click();
    await expect(dialog).toHaveCount(0);

    const both = '№ 32 · на папері № 31';
    await expect(head.getByRole('list', { name: 'Усі протоколи' }).getByRole('link', { name: /Травневе питання/ })).toContainText(both);
    await head.getByRole('tab', { name: 'Підписані рішення' }).click();
    const row = decisions.filter({ hasText: 'Травневе питання' });
    await expect(row).toContainText('№ 32');
    await expect(row).toContainText('на папері № 31');

    await head.keyboard.press('Control+KeyK');
    await head.getByRole('searchbox', { name: 'Пошук і команди' }).fill('на папері № 31');
    await head.getByRole('dialog').getByRole('link', { name: /Травневе питання/ }).click();
    await expect(head).toHaveURL(signedUrl);
    await expect(head.getByRole('heading', { level: 1, name: 'Протокол № 32' })).toBeVisible();
    await expect(head.getByText('на папері № 31', { exact: true })).toBeVisible();
  });

  await head.context().close();
});
