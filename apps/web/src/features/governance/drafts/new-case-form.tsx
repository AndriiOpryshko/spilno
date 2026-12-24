import { useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';

import { getListCasesQueryKey, useCreateCase } from '@/api/gen/endpoints/governance/governance';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogDescription, DialogTitle } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { InlineAlert } from '@/features/governance/inline-alert';
import { isNoAccessProblem } from '@/features/identity/shell/entry';
import { RequestFallback } from '@/features/identity/shell/request-fallback';
import { uk } from '@/i18n/uk';

interface Problem {
  code?: string;
  detail?: string;
  errors?: { pointer: string }[];
}

const t = uk.newCase;

// A new справа (T37a B2); mounted only while the dialog is open.
export function NewCaseForm({ associationId, onCreated, onClose }: { associationId: string; onCreated: (caseId: string) => void; onClose: () => void }) {
  const queryClient = useQueryClient();
  // On the hook, not on mutate(): this one also runs when the dialog was closed before the answer.
  const create = useCreateCase({
    mutation: { onSuccess: () => void queryClient.invalidateQueries({ queryKey: getListCasesQueryKey(associationId) }) },
  });
  const [title, setTitle] = useState('');
  const [titleError, setTitleError] = useState<string | undefined>();
  const [refusal, setRefusal] = useState<string | undefined>();
  const gone = (create.error as { status?: number } | null)?.status === 401 || isNoAccessProblem(create.error);

  // RequestFallback navigates to /sign-in or /no-access.
  if (gone) return <RequestFallback error={create.error} onRetry={create.reset} />;

  const submit = (e: React.FormEvent) => {
    e.preventDefault();
    setTitleError(undefined);
    setRefusal(undefined);
    create.mutate(
      { associationId, data: { title } },
      {
        onSuccess: (response) => onCreated(response.data.id),
        onError: (err: unknown) => {
          const { status, info } = err as { status?: number; info?: Problem };
          // The reason of a вимкнене ОСББ is the only server text shown.
          if (status === 403 && info?.code === 'identity.association_disabled') return setRefusal(uk.association.disabled(info.detail ?? ''));
          if (status === 404) return setRefusal(t.notFound);
          const names = (info?.errors ?? []).map((x) => x.pointer.replace(/^\//, ''));
          if (status !== 422 || names.length === 0) return setRefusal(t.failed);
          if (names.includes('title')) setTitleError(t.fieldErrors.title);
          const hidden = names.filter((name) => name !== 'title');
          if (hidden.length > 0) setRefusal(t.refusedFields(hidden.join(', ')));
        },
      },
    );
  };

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent>
        <DialogTitle>{t.title}</DialogTitle>
        <DialogDescription>{t.hint}</DialogDescription>
        <form noValidate onSubmit={submit} className="grid gap-4">
          {refusal && <InlineAlert title={refusal} />}
          <div className="grid gap-1.5">
            <Label htmlFor="new-case-title">{t.field}</Label>
            <Input
              id="new-case-title"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              aria-invalid={titleError ? true : undefined}
              aria-describedby={titleError ? 'new-case-title-error' : undefined}
            />
            {titleError && (
              <p id="new-case-title-error" className="text-[13px] text-destructive">
                {titleError}
              </p>
            )}
          </div>
          <Button type="submit" disabled={create.isPending}>
            {t.submit}
          </Button>
        </form>
      </DialogContent>
    </Dialog>
  );
}
