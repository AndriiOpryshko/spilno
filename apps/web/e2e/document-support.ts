import { expect, type Page } from '@playwright/test';

import { connectStorage, documentFileField, type Upload } from './association-support';
import { newEmail } from './support';

// Helpers of the document library and reading specs (US-14, US-16).

// A real PNG that renders, taken from the browser itself.
export const picture = async (page: Page, name: string): Promise<Upload> => ({
  name,
  mimeType: 'image/png',
  buffer: await page.screenshot({ clip: { x: 0, y: 0, width: 240, height: 320 } }),
});

// A PDF of one line of text per page, with a correct cross-reference table.
export function smallPdf(...texts: string[]) {
  // The objects 1–3 are the catalog, the page tree and the font; then a page and its content for each text.
  const pageRefs = texts.map((_, i) => 4 + i * 2);
  const objects = [
    '<< /Type /Catalog /Pages 2 0 R >>',
    `<< /Type /Pages /Kids [${pageRefs.map((n) => `${n} 0 R`).join(' ')}] /Count ${texts.length} >>`,
    '<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>',
    ...texts.flatMap((text, i) => {
      const content = `BT /F1 18 Tf 20 160 Td (${text}) Tj ET`;
      return [
        `<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 200] /Resources << /Font << /F1 3 0 R >> >> /Contents ${pageRefs[i]! + 1} 0 R >>`,
        `<< /Length ${content.length} >>\nstream\n${content}\nendstream`,
      ];
    }),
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
export async function openLibrary(page: Page) {
  await connectStorage(page, newEmail('osbb-storage'));
  await expect(page.getByText(/^Сховище документів:/)).toBeVisible();
  await page.locator('aside').getByRole('link', { name: 'Документи', exact: true }).click();
  await expect(page.getByRole('heading', { level: 1, name: 'Документи' })).toBeVisible();
}

export async function upload(page: Page, file: Upload, label = documentFileField, button = 'Завантажити документ') {
  await page.getByLabel(label).setInputFiles(file);
  await page.getByRole('button', { name: button }).click();
}
