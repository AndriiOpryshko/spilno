import { expect, type Browser, type Page } from '@playwright/test';

// Helpers shared by the association-onboarding specs. Every spec makes its own people and its own
// ЄДРПОУ (random), so the specs run in parallel without sharing a code or an account.

export const operatorEmail = process.env.E2E_OPERATOR_EMAIL ?? 'operator@example.test';

const digits = () => String(Math.floor(10_000_000 + Math.random() * 89_999_999));
const token = () => Math.random().toString(36).slice(2, 10);

export const newCode = digits;
export const newEmail = (role: string) => `${role}-${token()}@example.test`;

export interface Filing {
  code: string;
  name: string;
  address: string;
  fullName: string;
  termStart: string;
  termEnd?: string;
}

export const newFiling = (): Filing => {
  const code = newCode();
  return {
    code,
    name: `ОСББ Тест ${code}`,
    address: 'вул. Тестова, 1',
    fullName: 'Тест Тестенко Тестович',
    termStart: '2025-01-01',
  };
};

export const daysAgo = (n: number) => new Date(Date.now() - n * 86_400_000).toISOString().slice(0, 10);
// The day the screens print for an instant is the Kyiv calendar day (formatDate in src/i18n/uk.ts), whatever
// the time zone of the runner.
export const today = () => new Date().toLocaleDateString('uk-UA', { timeZone: 'Europe/Kyiv' });

export const extractFile = { name: 'extract.pdf', mimeType: 'application/pdf', buffer: Buffer.from('%PDF-1.4 test extract') };

// The sign-in shim (SPILNO_DEV_SIGN_IN) takes the code as a verified email address: start the
// sign-in for the state, hand the callback the address, keep the session cookie in this browser.
export async function signInAs(page: Page, email: string) {
  const api = page.context().request;
  const start = await api.get('/api/identity/sign-in', { maxRedirects: 0 });
  const location = start.headers()['location'];
  expect(location, 'sign-in start must redirect to the provider').toBeTruthy();
  const state = new URL(location ?? '', 'http://localhost').searchParams.get('state') ?? '';
  const done = await api.get('/api/identity/sign-in/callback', { params: { code: email, state }, maxRedirects: 0 });
  expect(done.status(), 'sign-in callback must set the session').toBe(302);
}

// The «Увійти» button, as a person presses it. The shim signs in its one fixed address, the оператор's,
// so every other person of a spec still comes through signInAs.
export async function signInByButton(page: Page) {
  await page.goto('/');
  await page.getByRole('link', { name: 'Увійти' }).click();
  await operatorEntry(page);
}

const settingsLink = (page: Page) => page.getByRole('link', { name: 'Налаштування', exact: true });

// `/` lands the оператор on the picker, which links to the section, or inside their only association, where it
// is a tab behind «Налаштування».
async function operatorEntry(page: Page) {
  const entry = page.getByRole('link', { name: 'Оператор', exact: true });
  await expect(entry.or(settingsLink(page))).toBeVisible();
  if (!(await entry.isVisible())) await settingsLink(page).click();
  await expect(entry).toBeVisible();
  return entry;
}

export async function sessionFor(browser: Browser, email: string) {
  const context = await browser.newContext();
  const page = await context.newPage();
  await signInAs(page, email);
  return page;
}

export const isInsideAssociation = (page: Page) => /^\/o\/[^/]+/.test(new URL(page.url(), 'http://localhost').pathname);

export async function fillFiling(page: Page, f: Partial<Filing>) {
  const text = (label: string, value: string | undefined) =>
    value === undefined ? undefined : page.getByLabel(label, { exact: true }).fill(value);
  await text('ЄДРПОУ', f.code);
  await text('Назва ОСББ', f.name);
  await text('Адреса', f.address);
  await text('ПІБ голови', f.fullName);
  await text('Початок строку повноважень', f.termStart);
  await text('Кінець строку повноважень (необов’язково)', f.termEnd);
}

// The заявка на підключення form the way a person reaches it, by its lasting link: «Подати заявку на підключення»
// on the list of заявки and the picker, the tab «Заявка на підключення» of the settings area. A page that is already
// inside an association goes through «Налаштування»; any other page enters through `/`, which lands a person without
// an association on their заявки and a person with several (or the оператор without one) on the picker. So the form
// is reachable whatever rosters the person is on, the оператор included.
export async function openConnectionForm(page: Page) {
  if (!isInsideAssociation(page)) await page.goto('/');
  const tab = page.getByRole('link', { name: 'Заявка на підключення', exact: true });
  const picker = page.getByRole('link', { name: 'Подати заявку на підключення', exact: true });
  await expect(tab.or(picker).or(settingsLink(page)).first(), 'the list of заявки, the picker and the settings area must offer the form').toBeVisible();
  if (await settingsLink(page).isVisible()) {
    await settingsLink(page).click();
    await tab.click();
  } else {
    await tab.or(picker).first().click();
  }
  await expect(page.getByRole('heading', { name: 'Заявка на підключення' })).toBeVisible();
}

export async function fileConnection(page: Page, f: Filing) {
  await openConnectionForm(page);
  await fillFiling(page, f);
  await page.getByLabel('Витяг (до 5 МБ)').setInputFiles(extractFile);
  await page.getByRole('button', { name: 'Подати заявку' }).click();
}

export async function fileAndConfirm(page: Page, f: Filing) {
  await fileConnection(page, f);
  await expect(page.getByText('Заявку подано, очікує розгляду оператором')).toBeVisible();
}

// The id of the applicant's заявка, read from their own list.
export async function applicationIdOf(page: Page, name: string) {
  await page.goto('/applications');
  const href = await page.getByRole('link', { name, exact: true }).getAttribute('href');
  return (href ?? '').split('/').pop() ?? '';
}

export interface Check {
  signer: string;
  head: string;
  edrpou: string;
  datedOn: string;
}

export const checkFor = (f: Filing, over: Partial<Check> = {}): Check => ({
  signer: f.fullName,
  head: f.fullName,
  edrpou: f.code,
  datedOn: daysAgo(1),
  ...over,
});

// The review page by its address: for the specs whose subject is the decision, not the way to it.
export async function openReview(page: Page, applicationId: string) {
  await page.goto(`/operator/applications/${applicationId}`);
  await expect(page.getByRole('heading', { name: 'Перевірка витягу' })).toBeVisible();
}

// The оператор's section from wherever `/` lands them.
export async function openQueue(page: Page) {
  await page.goto('/');
  await (await operatorEntry(page)).click();
  await expect(page.getByRole('heading', { name: 'Заявки та запити' })).toBeVisible();
}

export const queueRow = (page: Page, name: string) =>
  page.getByRole('listitem').filter({ has: page.getByRole('link', { name, exact: true }) });

// The review page the way the оператор reaches it: the queue, then the заявка's row.
export async function openReviewFromQueue(page: Page, name: string) {
  await openQueue(page);
  await page.getByRole('link', { name, exact: true }).click();
  await expect(page.getByRole('heading', { name: 'Перевірка витягу' })).toBeVisible();
}

// The association card from the sidebar; a page that is not inside an association yet enters through `/`.
export async function openCard(page: Page) {
  if (!isInsideAssociation(page)) await page.goto('/');
  await page.getByRole('link', { name: 'ОСББ', exact: true }).click();
  await expect(page).toHaveURL(/\/o\/[^/]+\/association/);
}

export async function recordCheck(page: Page, c: Check) {
  await page.getByLabel('Підписант', { exact: true }).fill(c.signer);
  await page.getByLabel('Дата підпису').fill(daysAgo(1));
  await page.getByLabel('Керівник за витягом').fill(c.head);
  await page.getByLabel('ЄДРПОУ за витягом').fill(c.edrpou);
  await page.getByLabel('Дата витягу').fill(c.datedOn);
  await page.getByRole('button', { name: 'Записати перевірку' }).click();
  await expect(page.getByText(/^з КЕП, перевірено оператором/).first()).toBeVisible();
}

// The оператор, in a session of their own, records the check and approves the заявка or the запит.
export async function approveApplication(browser: Browser, id: string, check: Check) {
  const operator = await sessionFor(browser, operatorEmail);
  await openReview(operator, id);
  await recordCheck(operator, check);
  await operator.getByRole('button', { name: 'Схвалити' }).click();
  await expect(operator.getByText(/^Заявка схвалена/)).toBeVisible();
  await operator.context().close();
}

// A connected association through the UI: file, check, approve. Returns the applicant's page.
export async function connectAssociation(browser: Browser, f: Filing, applicantEmail: string) {
  const applicant = await sessionFor(browser, applicantEmail);
  await fileAndConfirm(applicant, f);
  const id = await applicationIdOf(applicant, f.name);
  await approveApplication(browser, id, checkFor(f));
  return { applicant, id };
}
