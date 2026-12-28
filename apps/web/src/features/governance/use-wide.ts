import { useSyncExternalStore } from 'react';

// Tailwind's `lg`: a preview stands beside its text from here on.
const wideQuery = '(min-width: 64rem)';
export function useWide() {
  return useSyncExternalStore(
    (changed) => {
      const media = window.matchMedia?.(wideQuery);
      media?.addEventListener('change', changed);
      return () => media?.removeEventListener('change', changed);
    },
    () => window.matchMedia?.(wideQuery).matches ?? false,
  );
}
