import { readFile } from 'node:fs/promises';

import { expect, test, type Page, type Request } from '@playwright/test';

import { connected, connectStorage, fillSettings, newProtocol, uploadIntoItem } from './association-support';
import { picture, smallPdf } from './document-support';
import { newEmail, newFiling, settingsLink } from './support';

// «Зі старого протоколу» through the screens, with the fake model (SPILNO_DEV_READER, readerfake): an earlier protocol
// becomes samples and a layout without its facts, a proposal made by a sample shows in the preview, an old fact of a
// sample is flagged, the vote PDF is of the own layout with the new sum, and a scan leaves only after its own press.

// Invented: two questions, a table of two bills and a company, names, numbers and sums that must not travel.
const example = new URL('./fixtures/old-protocol.docx', import.meta.url).pathname;
const oldFacts = [
  '1 234,00', '4 321,50', '5 000,00', '093-АБ1', '094-АБ2', 'К-0000/76/26', '09.04.2026', '13.05.2026', '01.05.2026',
  'Приклад-Сервіс', 'Приклад-Дім', 'ПРИКЛАД-ДІМ', 'Тестенк', 'Прикладн', 'Зразков', 'Марія', '00000000', 'Тестова',
];
const question = 'Про оплату рахунків за ремонт ліфта';
const layoutName = 'Вигляд зі старого протоколу';
const heading = 'ОБ’ЄДНАННЯ СПІВВЛАСНИКІВ БАГАТОКВАРТИРНОГО БУДИНКУ';
// The form's own spaces, and the no-break ones of printed money, as one kind.
const plain = (s: string) => s.replace(/\s+/g, ' ');

async function fromOldProtocol(page: Page, file: string | { name: string; mimeType: string; buffer: Buffer }) {
  await page.getByRole('button', { name: 'Додати зразок' }).click();
  await page.getByRole('dialog').getByRole('button', { name: 'Зі старого протоколу' }).click();
  await page.getByLabel('Файл: .docx, PDF, JPEG або PNG').setInputFiles(file);
  await page.getByRole('button', { name: 'Прочитати файл' }).click();
}

async function pdfText(path: string) {
  const { getDocument } = await import('pdfjs-dist/legacy/build/pdf.mjs');
  const file = await getDocument({ data: new Uint8Array(await readFile(path)), verbosity: 0 }).promise;
  let out = '';
  for (let n = 1; n <= file.numPages; n++) {
    const { items } = await (await file.getPage(n)).getTextContent();
    out += items.map((i) => ('str' in i ? i.str + (i.hasEOL ? '\n' : '') : '')).join('');
  }
  return plain(out);
}

test('an earlier protocol becomes samples and a layout, and its old facts never pass unmarked', async ({ browser }) => {
  test.setTimeout(180_000);
  const { f, head } = await connected(browser, newFiling());
  await connectStorage(head, newEmail('osbb-storage'));
  await expect(head.getByText(/^Сховище документів:/)).toBeVisible();
  await fillSettings(head);
  const asked: Request[] = [];
  head.on('request', (r) => void (/\/(sample|scan)-compositions$/.test(r.url()) && asked.push(r)));

  await test.step('a .docx is read, only the shown texts go to the model, and samples and a layout are saved', async () => {
    await settingsLink(head).click();
    await fromOldProtocol(head, example);
    await expect(head.getByText('У Google ще нічого не надіслано')).toBeVisible();
    const questions = head.getByRole('group', { name: /^Питання \d$/ });
    await expect(questions).toHaveCount(2);
    const shown = [];
    for (const group of await questions.all()) {
      const value = (name: string) => group.getByLabel(name, { exact: true }).inputValue();
      shown.push({
        name: await value('Назва питання'),
        report: (await value('Розгляд')) || null,
        motion: (await value('Запропонував')) || null,
        decision: (await value('Вирішили')) || null,
      });
    }
    const layout = await head.getByRole('textbox', { name: 'Вигляд протоколу' }).inputValue();
    expect(shown[0]!.decision).toContain('{сума_рахунка}');
    expect(asked).toHaveLength(0);

    await head.getByRole('button', { name: 'Скласти зразки із цього тексту' }).click();
    const save = head.getByRole('tabpanel', { name: 'Текст' }).getByRole('button', { name: 'Зберегти', exact: true });
    await expect(save).toBeVisible();
    expect(asked).toHaveLength(1);
    const body = asked[0]!.postDataJSON() as unknown;
    expect(body).toEqual({ layout, questions: shown });
    for (const fact of oldFacts) expect(plain(JSON.stringify(body)), fact).not.toContain(fact);

    // The person leaves an old sum in the first sample: it is saved only once they have seen it.
    const first = head.getByRole('group', { name: 'Питання 1' }).getByLabel('Вирішили', { exact: true });
    await first.fill(`${await first.inputValue()} Торік платили 1 234,00 грн.`);
    await save.click();
    await head.getByRole('button', { name: 'Зберегти все одно' }).click();
    await expect(head.getByText('Вибране й оригінал збережено')).toBeVisible();
    await head.getByRole('button', { name: 'Готово' }).click();
    await expect(head.getByRole('list', { name: 'Зразки', exact: true }).getByRole('listitem')).toHaveCount(2);
    await head.getByRole('link', { name: 'До протоколів' }).click();
  });

  await newProtocol(head, '2027-01-15', f.fullName);
  const item = head.getByRole('article');
  const proposal = head.getByRole('region', { name: 'Пропозиція моделі до пункту 1' });
  const preview = head.getByRole('region', { name: 'Сторінки протоколу' });
  const texts = ['Розгляд', 'Запропонував', 'Вирішили'].map((name) => item.getByRole('textbox', { name, exact: true }));
  const ask = async (description: string) => {
    await item.getByLabel('Ваш опис').fill(description);
    await item.getByRole('button', { name: 'Запропонувати текст' }).click();
  };

  await test.step('a bill with a new confirmed sum, a sample picked, and the proposal stands in the preview', async () => {
    await uploadIntoItem(head, { name: 'bill.pdf', mimeType: 'application/pdf', buffer: smallPdf('bill') });
    await head.getByRole('link', { name: 'Відкрити bill.pdf' }).click();
    await head.getByRole('button', { name: 'Заповнити з документа' }).click();
    await expect(head.getByLabel('Номер', { exact: true })).toHaveValue('14');
    await head.getByLabel('Тип', { exact: true }).selectOption({ label: 'Рахунок' });
    await head.getByLabel('Сума до сплати', { exact: true }).fill('7 320,00');
    await head.getByLabel('У сумі є ПДВ 20%').check();
    await head.getByRole('button', { name: 'Зберегти', exact: true }).click();
    const confirm = head.getByRole('button', { name: 'Підтвердити', exact: true });
    await confirm.click();
    await expect(confirm).toHaveCount(0);
    await head.getByRole('link', { name: 'Назад до протоколу' }).first().click();

    await item.getByLabel('Зразок', { exact: true }).selectOption({ label: question });
    await ask('');
    await expect(proposal).toContainText(`Зразок: «${question}»`);
    await expect(proposal).toContainText(/7\s320,00/);
    await expect(proposal).not.toContainText(/1\s234,00/);
    for (const field of texts) await expect(field).toHaveValue('');
    await expect(head.getByText('Синє: пропозиція, ще не в протоколі')).toBeVisible();
    await expect(preview).toContainText(/7\s320,00/);
  });

  await test.step('the model puts the old sum of the sample back: it is flagged', async () => {
    await ask('spilno-fake:old_facts');
    await expect(proposal.getByRole('listitem').filter({ hasText: /«1\s234,00.*взято зі зразка: перевірте/ })).toBeVisible();
    await expect(preview).toContainText(/1\s234,00/);
  });

  await test.step('the good proposal is taken, the own layout picked, and the vote PDF has the new sum only', async () => {
    await ask('');
    await expect(proposal).not.toContainText(/1\s234,00/);
    await proposal.getByRole('button', { name: 'Взяти текст' }).click();
    await expect(texts[2]!).not.toHaveValue('');
    const saved = head.waitForResponse((r) => r.request().method() === 'PUT' && r.url().endsWith('/wording'));
    await item.getByRole('button', { name: 'Зберегти пункт 1' }).click();
    expect((await saved).status()).toBe(200);

    const picked = head.waitForResponse((r) => r.request().method() === 'PUT' && r.url().endsWith('/layout'));
    await head.getByRole('combobox', { name: 'Вигляд протоколу' }).selectOption({ label: layoutName });
    expect((await picked).status()).toBe(200);
    await expect(preview).toContainText(heading);

    await head.getByRole('complementary', { name: 'Перед PDF' }).getByRole('button', { name: 'Сформувати PDF і почати голосування' }).click();
    const link = head.getByRole('region', { name: 'Проєкт протоколу' }).getByRole('link');
    const [download] = await Promise.all([head.waitForEvent('download'), link.click()]);
    const printed = await pdfText(await download.path());
    expect(printed).toContain(heading);
    expect(printed).toContain('7 320,00');
    for (const fact of ['1 234,00', '4 321,50', '093-АБ1', 'Марія']) expect(printed, fact).not.toContain(fact);
  });

  await test.step('a scan leaves only after «Надіслати весь файл у Google»', async () => {
    await settingsLink(head).click();
    const send = head.getByRole('button', { name: 'Надіслати весь файл у Google' });
    const before = asked.length;

    await fromOldProtocol(head, await picture(head, 'scan.png'));
    await expect(send).toBeVisible();
    await head.getByRole('button', { name: 'Вибрати інший файл' }).click();
    await head.getByLabel('Файл: .docx, PDF, JPEG або PNG').setInputFiles({ name: 'scan.pdf', mimeType: 'application/pdf', buffer: smallPdf('') });
    await head.getByRole('button', { name: 'Прочитати файл' }).click();
    await expect(send).toBeVisible();
    expect(asked).toHaveLength(before);

    await send.click();
    await expect(head.getByRole('tabpanel', { name: 'Текст' }).getByRole('button', { name: 'Зберегти', exact: true })).toBeVisible();
    expect(asked.slice(before).map((r) => r.url())).toEqual([expect.stringMatching(/\/scan-compositions$/)]);
  });

  await head.context().close();
});
