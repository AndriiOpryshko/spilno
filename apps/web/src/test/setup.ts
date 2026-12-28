import '@testing-library/jest-dom/vitest';
import { cleanup, configure } from '@testing-library/react';
import { afterEach } from 'vitest';

// The first render of a file also loads its lazy routes, which on a busy machine takes more than the default second.
configure({ asyncUtilTimeout: 5000 });

// Taken before any test can fake the timers: a faked one would never fire and the hook would hang.
const realSetTimeout = setTimeout;

afterEach(async () => {
  cleanup();
  // TanStack Query hands an answer to React on a `setTimeout(0)`: let the queued one fire while jsdom is still there.
  await new Promise((resolve) => realSetTimeout(resolve, 0));
});
