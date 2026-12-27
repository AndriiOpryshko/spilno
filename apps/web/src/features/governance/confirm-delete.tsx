import { useId, useState } from 'react';

import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogTitle } from '@/components/ui/dialog';
import { InfoHint } from '@/components/ui/info-hint';
import { uk } from '@/i18n/uk';

import { InlineAlert } from './inline-alert';

const t = uk.confirmDelete;

interface ConfirmDeleteProps {
  action: string;
  /** Names the thing when several of these buttons are on one page. */
  label?: string;
  /** Why it cannot be deleted; the button is then off. */
  blocked?: string;
  title: string;
  text: string;
  pending: boolean;
  /** Why the last try failed. */
  refusal?: string;
  onConfirm: () => void;
  onClose: () => void;
}

// A delete button that asks first. When deleting is not possible the button stays in sight, off, with the reason on
// hover: aria-disabled and not disabled, so that it still takes the pointer and the focus.
export function ConfirmDelete({ action, label, blocked, title, text, pending, refusal, onConfirm, onClose }: ConfirmDeleteProps) {
  const [asking, setAsking] = useState(false);
  const blockedId = useId();

  if (blocked) {
    return (
      <span className="flex items-center gap-1">
        <Button variant="outline" aria-disabled aria-label={label} title={blocked} aria-describedby={blockedId} className="cursor-not-allowed opacity-50">
          {action}
        </Button>
        <InfoHint id={blockedId}>{blocked}</InfoHint>
      </span>
    );
  }

  // Not while the request runs: closing forgets it, and nobody would hear that the thing is gone.
  const close = () => {
    if (pending) return;
    setAsking(false);
    onClose();
  };
  return (
    <>
      <Button variant="outline" aria-label={label} onClick={() => setAsking(true)}>
        {action}
      </Button>
      <Dialog open={asking} onOpenChange={(open) => !open && close()}>
        <DialogContent>
          <DialogTitle>{title}</DialogTitle>
          <DialogDescription>{text}</DialogDescription>
          {refusal && <InlineAlert title={refusal} />}
          <DialogFooter>
            <Button variant="outline" disabled={pending} onClick={close}>
              {t.cancel}
            </Button>
            <Button variant="destructive" disabled={pending} onClick={onConfirm}>
              {pending ? t.deleting : t.confirm}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  );
}
