import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';

import { uk } from '@/i18n/uk';
import { starsIn } from '@/test/required-marks';

import { DocumentUpload } from './document-upload';

function open(blocked?: string) {
  return render(
    <QueryClientProvider client={new QueryClient()}>
      <DocumentUpload associationId="a1" blocked={blocked} onUploaded={() => {}} />
    </QueryClientProvider>,
  ).container;
}

afterEach(cleanup);

describe('DocumentUpload required mark', () => {
  it('marks the file', () => {
    const container = open();
    expect(screen.getByLabelText(uk.documents.fileLabel)).toHaveAttribute('aria-required', 'true');
    expect(container.querySelectorAll('[aria-required]')).toHaveLength(1);
    expect(starsIn(container)).toBe(1);
    expect(screen.getByText(uk.requiredNote)).toBeInTheDocument();
  });

  it('marks nothing while nothing can be uploaded', () => {
    const container = open('Сховище не підключене');
    expect(container.querySelector('[aria-required]')).toBeNull();
    expect(starsIn(container)).toBe(0);
    expect(screen.queryByText(uk.requiredNote)).toBeNull();
  });
});
