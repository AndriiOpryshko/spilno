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

export function LeaveDialog({ blocker }: { blocker: ReturnType<typeof useLeaveBlocker> }) {
  return (
    <Dialog open={blocker.status === 'blocked'} onOpenChange={(open) => !open && blocker.reset?.()}>
      <DialogContent>
        <DialogTitle>{t.title}</DialogTitle>
        <DialogDescription>{t.text}</DialogDescription>
        <DialogFooter>
          <Button variant="outline" onClick={() => blocker.reset?.()}>
            {t.stay}
          </Button>
          <Button variant="destructive" onClick={() => blocker.proceed?.()}>
            {t.go}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
