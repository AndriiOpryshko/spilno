import { expect, test, type Browser, type Page } from '@playwright/test';

import { newEmail, operatorEmail } from './support';

// The installation that serves one association (repo ADR 0007, 0008). It needs an API started WITHOUT SPILNO_HOSTED and
// with SPILNO_DEV_STORAGE: run with E2E_SELF_HOSTED=1. On an empty database the browser opens the association; one
// opened before (a second run, or `api open-association`) is taken as it is.

// A retry would find the association already opened, skip the first run and pass as «flaky».
test.describe.configure({ retries: 0 });

const signIn = (page: Page, email: string) => page.goto(`/api/identity/sign-in?as=${encodeURIComponent(email)}`);

async function sessionOf(browser: Browser, email: string) {
  const page = await (await browser.newContext()).newPage();
  await signIn(page, email);
  await page.goto('/');
  await expect(page).toHaveURL(/\/o\/[^/]+\/protocols$/);
  return page;
}

const associationIdOf = (page: Page) => new URL(page.url()).pathname.split('/')[2]!;

async function noHostedLinks(page: Page) {
  await expect(page.getByRole('link', { name: 'Мої заявки' })).toHaveCount(0);
  await expect(page.getByRole('link', { name: 'Заявка на підключення' })).toHaveCount(0);
  await expect(page.getByRole('link', { name: 'Оператор', exact: true })).toHaveCount(0);
}

const section = (page: Page, name: string) => page.getByRole('navigation').getByRole('link', { name, exact: true }).click();
const heading = (page: Page, name: string) => expect(page.getByRole('heading', { level: 1, name, exact: true })).toBeVisible();

const openTab = (page: Page, name: 'ОСББ' | 'Компанія і фонд' | 'Протоколи' | 'Сховище') => page.getByRole('tab', { name, exact: true }).click();

const settingsForm = (page: Page) => page.getByRole('form', { name: 'Налаштування протоколу' });

async function saveProtocolSettings(page: Page) {
  await openTab(page, 'Протоколи');
  const form = settingsForm(page);
  await form.getByLabel('Форма засідання').selectOption({ index: 1 });
  await form.getByLabel('Хто підписує протокол').selectOption({ index: 1 });
  // Read-only once a number was issued (a second run).
  const first = form.getByLabel('Перший номер у реєстрі протоколів');
  if (await first.isEditable()) await first.fill('1');
  await form.getByRole('button', { name: 'Зберегти' }).click();
  await expect(page.getByText('Налаштування збережено')).toBeVisible();
}

// The first run of an empty installation: the admin, on no roster, opens it and configures it.
async function openIfEmpty(browser: Browser, run: string) {
  const admin = await (await browser.newContext()).newPage();
  await signIn(admin, operatorEmail);
  await admin.goto('/');
  const first = admin.getByRole('heading', { level: 1, name: 'Відкрийте своє ОСББ' });
  await expect(first.or(admin.getByRole('heading', { level: 1, name: 'Протоколи', exact: true }))).toBeVisible();
  if (await first.isVisible()) {
    await admin.getByLabel('Назва').fill('ОСББ Тест');
    await admin.getByLabel('ЄДРПОУ').fill('12345678');
    await admin.getByLabel('Адреса').fill('вул. Тестова, 1');
    await admin.getByRole('button', { name: 'Відкрити ОСББ' }).click();
    await expect(admin).toHaveURL(/\/o\/[^/]+\/settings$/);
    await saveProtocolSettings(admin);
    await openTab(admin, 'ОСББ');
    const data = admin.getByRole('form', { name: 'Дані ОСББ' });
    await data.getByLabel('Назва').fill(`ОСББ Тест ${run}`);
    await data.getByRole('button', { name: 'Зберегти' }).click();
    await expect(data.getByText('Дані ОСББ збережено')).toBeVisible();
    await expect(admin.locator('header').getByText(`ОСББ Тест ${run}`)).toBeVisible();

    await openTab(admin, 'Сховище');
    // The development consent: connect, then connect the same account again.
    await admin.getByRole('link', { name: 'Підключити сховище' }).click();
    await expect(admin.getByText(/^Сховище документів:/)).toBeVisible();
    // The page is on the tab already, so only the answer tells that the reconnect finished.
    const reconnected = admin.waitForResponse((r) => r.request().method() === 'POST' && new URL(r.url()).pathname.endsWith('/storage-connection'));
    await admin.getByRole('link', { name: 'Підключити знову або змінити акаунт' }).click();
    expect((await reconnected).status()).toBe(201);
    await expect(admin).toHaveURL(/\/settings\?tab=storage$/);
    await expect(admin.getByText(/^Сховище документів:/)).toBeVisible();
  }
  await admin.context().close();
}

async function addPerson(admin: Page, name: string, email: string, position: string) {
  await admin.getByRole('button', { name: 'Додати людину' }).click();
  const form = admin.getByRole('dialog');
  await form.getByLabel('ПІБ').fill(name);
  await form.getByLabel('Електронна пошта').fill(email);
  await form.getByLabel('Посада').selectOption({ label: position });
  await form.getByLabel('Початок строку').fill('2025-01-01');
  await form.getByRole('button', { name: 'Зберегти' }).click();
  await expect(form).toBeHidden();
  await expect(admin.getByRole('listitem').filter({ hasText: name })).toContainText(position);
}

// The sections of «Налаштування»: what was saved is there after a reload.
async function fillRequisitesAndFund(admin: Page, run: string) {
  const iban = 'UA983000000000000000000000001';
  await admin.goto('/');
  await admin.getByRole('link', { name: 'Налаштування', exact: true }).click();
  const contacts = admin.getByRole('form', { name: 'Контакти і рахунок ОСББ' });
  await contacts.getByLabel('Пошта').fill('board@example.test');
  await contacts.getByLabel('IBAN').fill(iban);
  await contacts.getByLabel('Банк').fill(`Банк ${run}`);
  await contacts.getByRole('button', { name: 'Зберегти' }).click();
  await expect(contacts.getByText('Контакти й рахунок збережено')).toBeVisible();

  await openTab(admin, 'Компанія і фонд');
  const fund = admin.getByRole('form', { name: 'Фонд і управляюча компанія' });
  // Both flags are kept from an earlier run.
  await fund.getByLabel('ОСББ працює з управляючою компанією').check();
  await fund.getByLabel('Фондом керує управляюча компанія').check();
  await fund.getByLabel('Назва фонду').fill(`Фонд ${run}`);
  await fund.getByLabel('IBAN рахунку фонду').fill(iban);
  await fund.getByLabel('Внесок за м² на місяць, грн').fill('7,5');
  await fund.getByLabel('Назва компанії').fill(`Компанія ${run}`);
  await fund.getByLabel('ЄДРПОУ').fill('12345678');
  await fund.getByLabel('Дата додаткової угоди').fill('2027-01-12');
  await fund.getByLabel('Винагорода на місяць, грн').fill('1500,05');
  await fund.getByRole('button', { name: 'Зберегти' }).click();
  await expect(fund.getByText('Дані фонду й компанії збережено')).toBeVisible();

  await admin.reload();
  await expect(fund.getByLabel('Назва фонду')).toHaveValue(`Фонд ${run}`);
  await openTab(admin, 'ОСББ');
  await expect(contacts.getByLabel('IBAN')).toHaveValue(iban);
  await expect(contacts.getByLabel('Банк')).toHaveValue(`Банк ${run}`);
  await openTab(admin, 'Компанія і фонд');
  await expect(fund.getByLabel('Внесок за м² на місяць, грн')).toHaveValue('7,50');
  await expect(fund.getByLabel('Винагорода на місяць, грн')).toHaveValue(/^1\s500,05$/);

  // The company stops managing the fund: its values are gone after the save and a reload.
  const managed = fund.getByLabel('Фондом керує управляюча компанія');
  await managed.click();
  await admin.getByRole('dialog').getByRole('button', { name: 'Вимкнути' }).click();
  await fund.getByRole('button', { name: 'Зберегти' }).click();
  await expect(fund.getByText('Дані фонду й компанії збережено')).toBeVisible();
  await admin.reload();
  await expect(managed).not.toBeChecked();
  await managed.check();
  await expect(fund.getByLabel('Дата додаткової угоди')).toHaveValue('');
  await expect(fund.getByLabel('Винагорода на місяць, грн')).toHaveValue('');
}

test('the admin adds the board and the ревізор, a member writes, the ревізор only reads, a stranger is refused', async ({ browser }) => {
  const member = newEmail('member');
  const auditor = newEmail('auditor');
  const run = member.split(/[-@]/)[1]!;
  const subject = `Ліфт ${run}`;

  await openIfEmpty(browser, run);

  const admin = await sessionOf(browser, operatorEmail);
  await noHostedLinks(admin);
  await section(admin, 'Правління');
  await heading(admin, 'Правління і ревізор');
  await addPerson(admin, `Член ${run}`, member, 'член правління');
  await addPerson(admin, `Ревізор ${run}`, auditor, 'ревізор');
  await admin.goto('/applications');
  await expect(admin).toHaveURL(/\/no-access$/);
  await noHostedLinks(admin);

  await fillRequisitesAndFund(admin, run);

  const board = await sessionOf(browser, member);
  await board.getByRole('link', { name: 'Налаштування', exact: true }).click();
  await noHostedLinks(board);
  await saveProtocolSettings(board);
  await board.getByRole('link', { name: 'До протоколів' }).click();
  await board.getByRole('button', { name: 'Новий протокол' }).click();
  await board.getByRole('dialog').getByLabel('Дата засідання').fill('2027-01-13');
  // The ревізор is offered to nobody as головуючий.
  await expect(board.getByRole('option', { name: `Член ${run}` })).toBeAttached();
  await expect(board.getByRole('option', { name: `Ревізор ${run}` })).toHaveCount(0);
  await board.getByRole('button', { name: 'Створити й відкрити' }).click();
  await heading(board, 'Протокол засідання правління');
  await board.getByRole('button', { name: 'Додати пункт' }).click();
  await board.getByLabel('Назва пункту').fill(subject);
  await board.getByRole('button', { name: 'Зберегти пункт 1' }).click();
  await expect(board.getByRole('heading', { name: `Пункт 1 · ${subject}` })).toBeVisible();

  const reader = await sessionOf(browser, auditor);
  const associationId = associationIdOf(reader);
  await noHostedLinks(reader);
  await expect(reader.getByText('Лише перегляд').filter({ visible: true })).toHaveCount(1);
  const absent = (...names: (string | RegExp)[]) => Promise.all(names.map((name) => expect(reader.getByRole('button', { name })).toHaveCount(0)));

  const row = reader.getByRole('link', { name: new RegExp(subject) });
  await expect(row).toBeVisible();
  await absent('Новий протокол', /^Видалити чернетку/);
  await row.click();
  await expect(reader.getByRole('heading', { name: `Пункт 1 · ${subject}` })).toBeVisible();
  await absent('Додати пункт', 'Змінити дату чи головуючого', /^Видалити/, /^Зберегти/, 'Завантажити документ', 'Вибрати із завантажених');
  await expect(reader.getByRole('textbox')).toHaveCount(0);

  await section(reader, 'Документи');
  await heading(reader, 'Документи');
  await absent('Завантажити документ', /^Видалити/);

  await section(reader, 'Правління');
  await expect(reader.getByRole('listitem').filter({ hasText: `Ревізор ${run}` })).toBeVisible();
  await absent('Додати людину', /^Змінити/);

  await section(reader, 'ОСББ');
  await expect(reader.getByText(/сховище не підключене|Сховище документів:/)).toBeVisible();
  await expect(reader.getByRole('link', { name: /^Підключити/ })).toHaveCount(0);
  await expect(reader.getByRole('link', { name: 'Подати запит на передачу' })).toHaveCount(0);

  await reader.getByRole('link', { name: 'Налаштування', exact: true }).click();
  await openTab(reader, 'Протоколи');
  await expect(reader.getByLabel('Форма засідання')).toBeDisabled();
  await absent('Зберегти');
  await openTab(reader, 'ОСББ');
  await expect(reader.getByRole('form', { name: 'Дані ОСББ' }).getByLabel('Назва')).toBeDisabled();
  await absent('Зберегти');
  await openTab(reader, 'Компанія і фонд');
  await expect(reader.getByRole('form', { name: 'Фонд і управляюча компанія' }).getByLabel('Назва фонду')).toBeDisabled();
  await absent('Зберегти');
  await noHostedLinks(reader);

  const refused = await reader.context().request.post(`/api/governance/associations/${associationId}/protocols`, { data: { meeting_date: '2027-01-14' } });
  expect(refused.status()).toBe(403);
  expect(((await refused.json()) as { code?: string }).code).toBe('identity.board_only');

  const stranger = await (await browser.newContext()).newPage();
  await signIn(stranger, newEmail('stranger'));
  await expect(stranger).toHaveURL(/\/no-access$/);
  await expect(stranger.getByRole('link', { name: 'Увійти іншим акаунтом' })).toBeVisible();
  await noHostedLinks(stranger);
});
