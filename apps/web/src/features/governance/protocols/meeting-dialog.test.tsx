import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

import type { Protocol } from '@/api/gen/model';
import { uk } from '@/i18n/uk';
import { starsIn } from '@/test/required-marks';

import { MeetingDialog } from './meeting-dialog';

const protocol = {
  id: 'p1',
  revision: 1,
  meeting: { meeting_date: '2027-01-12', chair_board_member_id: null },
  roster_in_force: [],
} as unknown as Protocol;

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe('MeetingDialog required mark', () => {
  it('marks the date alone', () => {
    vi.stubGlobal('fetch', vi.fn(() => new Promise<Response>(() => {})));
    render(
      <QueryClientProvider client={new QueryClient()}>
        <MeetingDialog associationId="a1" protocol={protocol} onClose={() => {}} />
      </QueryClientProvider>,
    );
    const dialog = screen.getByRole('dialog');
    expect(Array.from(dialog.querySelectorAll('[aria-required]'))).toEqual([screen.getByLabelText(uk.protocols.dialog.date)]);
    expect(starsIn(dialog)).toBe(1);
    expect(screen.getByText(uk.requiredNote)).toBeInTheDocument();
  });
});
