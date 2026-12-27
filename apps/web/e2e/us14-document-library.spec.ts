import { expect, test, type Page } from '@playwright/test';

import { connected, connectStorage, type Upload } from './association-support';
import { newEmail, newFiling } from './support';

// US-14 through the screens: upload, card, confirmation, library, new version (AC-45, AC-47–AC-50, AC-53, AC-54).

// A real PNG that renders, taken from the browser itself.
const picture = async (page: Page, name: string): Promise<Upload> => ({
  name,
  mimeType: 'image/png',
  buffer: await page.screenshot({ clip: { x: 0, y: 0, width: 240, height: 320 } }),
});

// A one-page PDF with a line of text and a correct cross-reference table.
function smallPdf(text: string) {
  const content = `BT /F1 18 Tf 20 160 Td (${text}) Tj ET`;
  const objects = [
    '<< /Type /Catalog /Pages 2 0 R >>',
    '<< /Type /Pages /Kids [3 0 R] /Count 1 >>',
    '<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 200] /Resources << /Font << /F1 5 0 R >> >> /Contents 4 0 R >>',
    `<< /Length ${content.length} >>\nstream\n${content}\nendstream`,
    '<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>',
  ];
  let pdf = '%PDF-1.4\n';
  const offsets = objects.map((body, i) => {
    const offset = pdf.length;
    pdf += `${i + 1} 0 obj\n${body}\nendobj\n`;
    return offset;
  });
  const xref = pdf.length;
  pdf += `xref\n0 ${objects.length + 1}\n0000000000 65535 f \n`;
  pdf += offsets.map((o) => `${String(o).padStart(10, '0')} 00000 n \n`).join('');
  pdf += `trailer\n<< /Size ${objects.length + 1} /Root 1 0 R >>\nstartxref\n${xref}\n%%EOF\n`;
  return Buffer.from(pdf);
}

// A connected association with its storage, on the library screen.
async function openLibrary(page: Page) {
  await connectStorage(page, newEmail('osbb-storage'));
  await expect(page.getByText(/^Сховище документів:/)).toBeVisible();
  await page.locator('aside').getByRole('link', { name: 'Документи', exact: true }).click();
  await expect(page.getByRole('heading', { level: 1, name: 'Документи' })).toBeVisible();
}

async function upload(page: Page, file: Upload, label = 'Файл (PDF, JPEG або PNG, до 20 МБ)', button = 'Завантажити документ') {
  await page.getByLabel(label).setInputFiles(file);
  await page.getByRole('button', { name: button }).click();
}

// The preview fits the window as it opens and stays in it while the page is scrolled to its end (AC-54).
async function previewStaysInView(page: Page) {
  const preview = page.getByRole('region', { name: 'Перегляд документа' });
  await expect(preview).toBeInViewport({ ratio: 1 });
  await page.evaluate('window.scrollTo(0, document.body.scrollHeight)');
  await expect(preview).toBeInViewport({ ratio: 1 });
}

test('US-14: a document is uploaded, its card filled and confirmed, then replaced by a new version', async ({ browser }) => {
  const { head } = await connected(browser, newFiling());
  // About 100 characters: the heading takes several lines and must not push the preview down.
  const first = await picture(head, `${'roof-estimate-'.repeat(7)}final.png`);
  await head.setViewportSize({ width: 1366, height: 650 });
  await openLibrary(head);
  await expect(head.getByText('Документів ще немає')).toBeVisible();

  // Upload opens the empty card, the picture beside it (AC-45, AC-54).
  await upload(head, first);
  await expect(head).toHaveURL(/\/documents\/[^/]+$/);
  const firstUrl = head.url();
  await expect(head.getByRole('heading', { level: 1, name: first.name })).toBeVisible();
  await expect(head.getByText('Заповніть картку', { exact: true })).toBeVisible();
  await expect(head.getByLabel('Контрагент')).toHaveValue('');
  const image = head.getByRole('img', { name: first.name });
  await expect(image).toHaveAttribute('src', /^blob:/);
  await expect(image).not.toHaveJSProperty('naturalWidth', 0);
  await previewStaysInView(head);

  // Saved, then the sums confirmed together (AC-48–AC-50). Exactly 20% ПДВ, typed as one sum.
  await head.getByLabel('Тип').selectOption('estimate');
  await head.getByLabel('Номер').fill('14');
  await head.getByLabel('Дата', { exact: true }).fill('2026-12-01');
  await head.getByLabel('Контрагент').fill('ТОВ «Тестова покрівля»');
  await head.getByLabel('Сума до сплати', { exact: true }).fill('51 300,00');
  await head.getByLabel('У сумі є ПДВ 20%').check();
  await expect(head.getByText(/^Без ПДВ: 42\s750,00 · ПДВ: 8\s550,00$/)).toBeVisible();
  await head.getByRole('button', { name: 'Зберегти' }).click();
  await expect(head.getByText('Перевірте суми', { exact: true })).toBeVisible();
  const confirm = head.getByRole('button', { name: 'Підтвердити', exact: true });
  await confirm.click();
  await expect(confirm).toHaveCount(0);
  await expect(head.getByText('Підтверджено', { exact: true })).toBeVisible();

  // The library shows it, the filter hides it, the search finds it (AC-53).
  await head.locator('aside').getByRole('link', { name: 'Документи', exact: true }).click();
  const rows = head.getByRole('list', { name: 'Документи' }).getByRole('listitem');
  await expect(rows).toHaveCount(1);
  await expect(rows).toContainText('Кошторис № 14');
  await expect(rows).toContainText(/Сума до сплати 51\s300,00 грн/);
  await expect(rows).toContainText('Підтверджено');
  await head.getByLabel('Лише непідтверджені').check();
  await expect(head.getByText('Таких документів немає')).toBeVisible();
  await head.getByLabel('Лише непідтверджені').uncheck();
  const search = head.getByRole('searchbox');
  await search.fill('немає такого');
  await expect(head.getByText('Таких документів немає')).toBeVisible();
  await search.fill('тестова покр');
  await expect(rows).toContainText('Кошторис № 14');

  // A new version keeps what describes the document, not its date or sums (AC-47).
  await rows.getByRole('link').click();
  await upload(head, await picture(head, 'roof-estimate-2.png'), 'Файл нової версії (PDF, JPEG або PNG, до 20 МБ)', 'Завантажити нову версію');
  await expect(head).not.toHaveURL(firstUrl);
  await expect(head.getByText('Заповніть картку', { exact: true })).toBeVisible();
  await expect(head.getByLabel('Тип')).toHaveValue('estimate');
  await expect(head.getByLabel('Номер')).toHaveValue('14');
  await expect(head.getByLabel('Контрагент')).toHaveValue('ТОВ «Тестова покрівля»');
  await expect(head.getByLabel('Дата', { exact: true })).toHaveValue('');
  await expect(head.getByLabel('Сума до сплати', { exact: true })).toHaveValue('');

  await head.locator('aside').getByRole('link', { name: 'Документи', exact: true }).click();
  await expect(rows).toHaveCount(1);
  await expect(rows).toContainText('Заповніть картку');

  // The earlier version opens from the new one, read-only, with its sums.
  await rows.getByRole('link').click();
  await head.getByRole('navigation', { name: 'Версії' }).getByRole('link', { name: /^Версія 1 / }).click();
  await expect(head).toHaveURL(firstUrl);
  await expect(head.getByText('Цю версію замінено новішою, тому її картку не можна змінити.').first()).toBeVisible();
  await expect(head.getByLabel('Сума до сплати', { exact: true })).toHaveValue(/^51\s300,00$/);
  await expect(head.getByLabel('Сума до сплати', { exact: true })).toBeDisabled();
  await expect(head.getByRole('button', { name: 'Зберегти' })).toBeDisabled();

  // Deleting takes every version with it.
  await head.getByRole('button', { name: 'Видалити', exact: true }).click();
  await head.getByRole('dialog').getByRole('button', { name: 'Видалити', exact: true }).click();
  await expect(head.getByText('Документів ще немає')).toBeVisible();

  await head.context().close();
});

// Only the frame is asserted: what a PDF viewer draws in it differs between browsers. A browser without one (the
// default headless shell) is told so instead, or it would download the file on its own.
test('US-14: a PDF is framed beside its card from a blob URL (AC-54)', async ({ browser }) => {
  const { head } = await connected(browser, newFiling());
  await openLibrary(head);
  const file = { name: 'invoice.pdf', mimeType: 'application/pdf', buffer: smallPdf('Test invoice') };
  await head.setViewportSize({ width: 1366, height: 650 });
  await upload(head, file);
  await expect(head.getByRole('link', { name: 'Завантажити файл' })).toBeVisible();
  if (await head.evaluate<boolean>('navigator.pdfViewerEnabled')) {
    await expect(head.locator(`iframe[title="${file.name}"]`)).toHaveAttribute('src', /^blob:/);
  } else {
    await expect(head.getByText('Не вдалося показати документ.')).toBeVisible();
    await expect(head.locator('iframe')).toHaveCount(0);
  }
  await previewStaysInView(head);

  await head.context().close();
});
