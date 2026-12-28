import '@testing-library/jest-dom/vitest';
import { cleanup } from '@testing-library/react';
import { afterEach } from 'vitest';

// Taken before any test can fake the timers: a faked one would never fire and the hook would hang.
const realSetTimeout = setTimeout;

afterEach(async () => {
  cleanup();
  // TanStack Query hands an answer to React on a `setTimeout(0)`: let the queued one fire while jsdom is still there.
  await new Promise((resolve) => realSetTimeout(resolve, 0));
});
