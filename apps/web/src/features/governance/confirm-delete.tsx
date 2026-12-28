import { useId, useState } from 'react';

import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogTitle } from '@/components/ui/dialog';
import { InfoHint } from '@/components/ui/info-hint';
import { boardOnlyText } from '@/features/identity/shell/use-rights';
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
  /** The error of the last try, null when there is none. */
  error: unknown;
  /** What to say by problem code, and `failed` for the rest. */
  refusals: Record<string, string> & { failed: string };
  onConfirm: () => void;
  onClose: () => void;
  /** For a confirmation that is not a deletion. */
  words?: { confirm: string; deleting: string; cancel?: string };
}

function refusalText(error: unknown, refusals: ConfirmDeleteProps['refusals']) {
  const { status, info } = error as { status?: number; info?: { code?: string; detail?: string } };
  if (status === 403 && info?.code === 'identity.association_disabled') return uk.association.disabled(info.detail ?? '');
  return boardOnlyText(error) ?? refusals[info?.code ?? ''] ?? refusals.failed;
}

// A delete button that asks first. When deleting is not possible the button stays in sight, off, with the reason on
// hover: aria-disabled and not disabled, so that it still takes the pointer and the focus.
export function ConfirmDelete({ action, label, blocked, title, text, pending, error, refusals, onConfirm, onClose, words = t }: ConfirmDeleteProps) {
  const [asking, setAsking] = useState(false);
  const blockedId = useId();

  // An open dialog keeps the server's reason on screen, whatever the refreshed data says.
  if (blocked && !asking) {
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
          {error ? <InlineAlert title={refusalText(error, refusals)} /> : null}
          <DialogFooter>
            <Button variant="outline" disabled={pending} onClick={close}>
              {words.cancel ?? t.cancel}
            </Button>
            <Button variant="destructive" disabled={pending} onClick={onConfirm}>
              {pending ? words.deleting : words.confirm}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  );
}
