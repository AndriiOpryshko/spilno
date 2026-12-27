import { expect, test, type Browser, type Page } from '@playwright/test';

import { newEmail, operatorEmail } from './support';

// The installation that serves one association (repo ADR 0007). It needs an API started WITHOUT SPILNO_HOSTED and an
// association opened on it with `api open-association -head ... -term-start ...`: run with E2E_SELF_HOSTED=1.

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

test('the admin adds the board and the ревізор, a member writes, the ревізор only reads, a stranger is refused', async ({ browser }) => {
  const member = newEmail('member');
  const auditor = newEmail('auditor');
  const run = member.split(/[-@]/)[1]!;
  const subject = `Ліфт ${run}`;

  const admin = await sessionOf(browser, operatorEmail);
  await noHostedLinks(admin);
  await section(admin, 'Правління');
  await heading(admin, 'Правління і ревізор');
  await addPerson(admin, `Член ${run}`, member, 'член правління');
  await addPerson(admin, `Ревізор ${run}`, auditor, 'ревізор');
  await admin.goto('/applications');
  await expect(admin).toHaveURL(/\/no-access$/);
  await noHostedLinks(admin);

  const board = await sessionOf(browser, member);
  await board.getByRole('link', { name: 'Налаштування', exact: true }).click();
  await noHostedLinks(board);
  await board.getByLabel('Форма засідання').selectOption({ index: 1 });
  await board.getByLabel('Хто підписує протокол').selectOption({ index: 1 });
  await board.getByLabel('Перший номер у реєстрі протоколів').fill('1');
  await board.getByRole('button', { name: 'Зберегти' }).click();
  await expect(board.getByText('Налаштування збережено')).toBeVisible();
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
  await expect(reader.getByRole('link', { name: 'Підключити сховище' })).toHaveCount(0);
  await expect(reader.getByRole('link', { name: 'Подати запит на передачу' })).toHaveCount(0);

  await reader.getByRole('link', { name: 'Налаштування', exact: true }).click();
  await expect(reader.getByLabel('Форма засідання')).toBeDisabled();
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
