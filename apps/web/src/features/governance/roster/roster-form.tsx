import { useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';

import { getListBoardMembersQueryKey, useCreateBoardMember, useUpdateBoardMember } from '@/api/gen/endpoints/governance/governance';
import { getListMembershipsQueryKey } from '@/api/gen/endpoints/identity/identity';
import { BoardPosition, type BoardMember } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { DateField } from '@/components/ui/date-field';
import { Dialog, DialogContent, DialogTitleWithHint } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label, RequiredNote } from '@/components/ui/label';
import { selectClass } from '@/components/ui/select-class';
import { InlineAlert } from '@/features/governance/inline-alert';
import { boardOnlyText, useRights } from '@/features/identity/shell/use-rights';
import { formatDate, uk } from '@/i18n/uk';

interface Problem {
  detail?: string;
  errors?: { pointer: string; detail: string }[];
}

const t = uk.association.roster;

// Add (no member) or change (a member of the roster) in one dialog; mounted only while it is open.
export function RosterForm({ associationId, member, onClose }: { associationId: string; member?: BoardMember; onClose: () => void }) {
  const queryClient = useQueryClient();
  // A hosted installation takes the position from an approval, so none is chosen or sent there.
  const { selfHosted } = useRights(associationId);
  const [values, setValues] = useState({
    full_name: member?.full_name ?? '',
    sign_in_email: member?.sign_in_email ?? '',
    term_start: member?.term_start ?? '',
    term_end: member?.term_end ?? '',
    position: member?.position ?? BoardPosition.member,
  });
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [refusal, setRefusal] = useState<string | undefined>();
  const create = useCreateBoardMember();
  const update = useUpdateBoardMember();
  const pending = create.isPending || update.isPending;

  const set = (name: keyof typeof values) => (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) => setValues((v) => ({ ...v, [name]: e.target.value }));

  const submit = (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    setFieldErrors({});
    setRefusal(undefined);
    // A partly typed date reads as '' and must not be saved as «no end».
    if (e.currentTarget.querySelector<HTMLInputElement>('#roster-term_end')?.validity.badInput) return setFieldErrors({ term_end: uk.fund.partialDate });
    const data = {
      full_name: values.full_name,
      sign_in_email: values.sign_in_email || null,
      term_start: values.term_start,
      term_end: values.term_end || null,
      ...(selfHosted && { position: values.position }),
    };
    const handlers = {
      onSuccess: () => {
        void queryClient.invalidateQueries({ queryKey: getListBoardMembersQueryKey(associationId) });
        // The person may have changed their own entry, which is what their rights are read from.
        void queryClient.invalidateQueries({ queryKey: getListMembershipsQueryKey() });
        onClose();
      },
      onError: (err: unknown) => {
        const { status, info } = err as { status?: number; info?: Problem & { code?: string } };
        // The reason of a вимкнене ОСББ is the only server text shown; every other refusal speaks from uk.ts.
        if (status === 403 && info?.code === 'identity.association_disabled') return setRefusal(uk.association.disabled(info.detail ?? ''));
        const boardOnly = boardOnlyText(err);
        if (boardOnly) return setRefusal(boardOnly);
        const names = (info?.errors ?? []).map((x) => x.pointer.replace(/^\//, ''));
        if (names.length === 0) return setRefusal(t.failed);
        const inForm = (name: string) => name in values && (name !== 'position' || selfHosted);
        const visible = names.filter(inForm);
        setFieldErrors(Object.fromEntries(visible.map((name) => [name, t.fieldErrors[name] ?? t.failed])));
        // A pointer that matches no field of the form is still said, in the alert.
        const hidden = names.filter((name) => !inForm(name));
        if (hidden.length > 0) setRefusal(t.refusedFields(hidden.map((name) => t.fieldNames[name] ?? name).join(', ')));
      },
    };
    if (member) update.mutate({ associationId, boardMemberId: member.id, data }, handlers);
    else create.mutate({ associationId, data }, handlers);
  };

  const field = (name: keyof typeof values, label: string, control: (p: object) => React.ReactNode, required = false) => {
    const error = fieldErrors[name];
    return (
      <div className="grid gap-1.5">
        <Label htmlFor={`roster-${name}`} required={required}>{label}</Label>
        {control({ id: `roster-${name}`, 'aria-required': required || undefined, 'aria-invalid': error ? true : undefined, 'aria-describedby': error ? `roster-${name}-error` : undefined })}
        {error && (
          <p id={`roster-${name}-error`} className="text-[13px] text-destructive">
            {error}
          </p>
        )}
      </div>
    );
  };

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent>
        <DialogTitleWithHint hint={selfHosted ? `${t.people.hint} ${t.formHint}` : t.formHint}>
          {selfHosted ? (member ? t.people.editTitle : t.people.addTitle) : member ? t.editTitle : t.addTitle}
        </DialogTitleWithHint>
        <form noValidate onSubmit={submit} className="grid gap-4">
          {refusal && <InlineAlert title={refusal} />}
          <RequiredNote />
          {field('full_name', t.fullName, (p) => <Input {...p} value={values.full_name} onChange={set('full_name')} />, true)}
          {field('sign_in_email', t.email, (p) => <Input {...p} type="email" value={values.sign_in_email} onChange={set('sign_in_email')} />)}
          {selfHosted &&
            field('position', t.people.position, (p) => (
              <select {...p} className={selectClass} value={values.position} onChange={set('position')}>
                {Object.values(BoardPosition).map((position) => (
                  <option key={position} value={position}>
                    {t.position[position]}
                  </option>
                ))}
              </select>
            ))}
          {member?.decision_effect === 'ended' ? (
            <>
              <p className="text-sm">{t.term(formatDate(member.term_start), member.term_end ? formatDate(member.term_end) : undefined)}</p>
              <p className="text-[13px] text-muted-foreground">{t.endedTermHint}</p>
            </>
          ) : (
            <>
              {field('term_start', t.termStart, (p) => <DateField {...p} value={values.term_start} onChange={set('term_start')} />, true)}
              {field('term_end', t.termEnd, (p) => <DateField {...p} value={values.term_end} onChange={set('term_end')} />)}
            </>
          )}
          <Button type="submit" disabled={pending}>
            {t.save}
          </Button>
        </form>
      </DialogContent>
    </Dialog>
  );
}
