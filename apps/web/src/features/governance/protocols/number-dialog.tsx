import { useId, useState } from 'react';

import { useSetProtocolNumber } from '@/api/gen/endpoints/governance/governance';
import type { Protocol } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogFooter, DialogTitleWithHint } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label, RequiredNote } from '@/components/ui/label';
import { uk } from '@/i18n/uk';

import { InlineAlert } from '../inline-alert';
import { isUnknownOutcome } from '../readiness-card';
import { FinalRefused, pointersOf, useProtocolWrites } from './writes';

const t = uk.protocolPage;

const codeOf = (error: unknown) => (error as { info?: { code?: string } } | null)?.info?.code;

// The number of a protocol готовий до підпису (AC-101). Mounted only while open.
export function NumberDialog({ associationId, protocol, onClose }: { associationId: string; protocol: Protocol; onClose: () => void }) {
  const id = useId();
  const [value, setValue] = useState(protocol.number?.toString() ?? '');
  // The revision the window was opened from: somebody else's later change must be seen before it is written over.
  const [revision, setRevision] = useState(protocol.revision);
  const [invalid, setInvalid] = useState(false);
  const writes = useProtocolWrites(associationId, protocol.id);
  const update = useSetProtocolNumber({
    mutation: {
      ...writes.mutation,
      onError: async (error: unknown) => {
        if (codeOf(error) !== 'governance.draft_revision_conflict' && !isUnknownOutcome(error)) return writes.mutation.onError(error);
        await writes.reread();
        setRevision(writes.latestRevision(protocol.revision));
      },
    },
  });

  const code = codeOf(update.error);
  const stale = code === 'governance.draft_revision_conflict';
  const taken = code === 'governance.protocol_number_taken';
  const cut = isUnknownOutcome(update.error);
  const refused = invalid || pointersOf(update.error).includes('number');
  const fieldError = refused ? t.number.invalid : taken ? t.number.taken(update.variables!.data.number) : undefined;

  const submit = (e: React.FormEvent) => {
    e.preventDefault();
    update.reset();
    const number = /^\d{1,6}$/.test(value.trim()) ? Number(value) : 0;
    setInvalid(number < 1);
    if (number < 1) return;
    update.mutate({ associationId, protocolId: protocol.id, data: { protocol_revision: revision, number } }, { onSuccess: onClose });
  };

  return (
    <Dialog open onOpenChange={(open) => !open && !update.isPending && onClose()}>
      <DialogContent>
        <DialogTitleWithHint hint={t.number.hint}>{t.number.title}</DialogTitleWithHint>
        <form noValidate onSubmit={submit} className="grid gap-4">
          <p className="text-sm">{t.newPdf}</p>
          {stale && <InlineAlert title={t.number.stale(protocol.number)} />}
          {cut && <InlineAlert title={t.number.cut(protocol.number)} />}
          {!stale && !cut && !fieldError && <FinalRefused associationId={associationId} error={update.error} onRetry={update.reset} words={t.number.refusal} />}
          <RequiredNote />
          <div className="grid gap-1.5">
            <Label htmlFor={id} required>
              {t.number.title}
            </Label>
            <Input
              id={id}
              inputMode="numeric"
              aria-required
              aria-invalid={fieldError ? true : undefined}
              aria-describedby={fieldError ? `${id}-error` : undefined}
              value={value}
              onChange={(e) => {
                setValue(e.target.value);
                setInvalid(false);
                update.reset();
              }}
            />
            {fieldError && (
              <p id={`${id}-error`} className="text-[13px] text-destructive">
                {fieldError}
              </p>
            )}
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" disabled={update.isPending} onClick={onClose}>
              {t.cancel}
            </Button>
            <Button type="submit" disabled={update.isPending}>
              {update.isPending ? t.saving : t.save}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
