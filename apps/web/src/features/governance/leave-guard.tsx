import { useBlocker } from '@tanstack/react-router';

import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogTitle } from '@/components/ui/dialog';
import { uk } from '@/i18n/uk';

const t = uk.protocolPage.leave;

// Leaving with unsaved input asks first, on a navigation and on closing the tab. Render LeaveDialog with the result.
export function useLeaveBlocker(unsaved: () => boolean) {
  return useBlocker({
    // Nobody is held on the page once the access is gone.
    shouldBlockFn: ({ next }) => unsaved() && !['/sign-in', '/no-access'].includes(next.pathname),
    enableBeforeUnload: unsaved,
    withResolver: true,
  });
}

export function LeaveDialog({
  blocker,
  words = t,
  onGo,
}: {
  // The blocker of a navigation, or the same three fields for closing a window with typed values.
  blocker: { status: string; reset?: () => void; proceed?: () => void };
  // When what would be lost is not typed text.
  words?: { title: string; text: string };
  onGo?: () => void;
}) {
  return (
    <Dialog open={blocker.status === 'blocked'} onOpenChange={(open) => !open && blocker.reset?.()}>
      <DialogContent>
        <DialogTitle>{words.title}</DialogTitle>
        <DialogDescription>{words.text}</DialogDescription>
        <DialogFooter>
          <Button variant="outline" onClick={() => blocker.reset?.()}>
            {t.stay}
          </Button>
          <Button
            variant="destructive"
            onClick={() => {
              onGo?.();
              blocker.proceed?.();
            }}
          >
            {t.go}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
