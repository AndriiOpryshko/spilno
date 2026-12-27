import { useMutation } from '@tanstack/react-query';
import { useState } from 'react';

import type { AssociationInput } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { InlineAlert } from '@/features/governance/inline-alert';
import { isNoAccessProblem } from '@/features/identity/shell/entry';
import { RequestFallback } from '@/features/identity/shell/request-fallback';
import { boardOnlyText } from '@/features/identity/shell/use-rights';
import { uk } from '@/i18n/uk';

const t = uk.associationData;

type Name = keyof AssociationInput;
const names: [Name, string][] = [
  ['association_name', t.name],
  ['edrpou', t.edrpou],
  ['association_address', t.address],
];

interface Props {
  label: string;
  current?: Partial<Record<Name, string | null>>;
  canWrite?: boolean;
  submitLabel: string;
  failedText: string;
  savedText?: string;
  send: (data: AssociationInput) => Promise<unknown>;
}

// The name, code and address of an association: opening it and correcting it.
export function AssociationForm({ label, current, canWrite = true, submitLabel, failedText, savedText, send }: Props) {
  const save = useMutation({ mutationFn: send });
  // Only what the person changed is kept here; every other field follows the latest read.
  const [edits, setEdits] = useState<Partial<AssociationInput>>({});
  const [fieldErrors, setFieldErrors] = useState<Partial<Record<Name, string>>>({});
  const [refusal, setRefusal] = useState<string | undefined>();
  const [done, setDone] = useState(false);

  // 401 and «not a current member» are answered by RequestFallback, which navigates away.
  if ((save.error as { status?: number } | null)?.status === 401 || isNoAccessProblem(save.error)) {
    return <RequestFallback error={save.error} onRetry={save.reset} />;
  }

  const value = (name: Name) => edits[name] ?? current?.[name] ?? '';

  const submit = (e: React.FormEvent) => {
    e.preventDefault();
    setFieldErrors({});
    setRefusal(undefined);
    setDone(false);
    const data: AssociationInput = { association_name: value('association_name'), edrpou: value('edrpou'), association_address: value('association_address') };
    save.mutate(data, {
      onSuccess: () => {
        // What was sent is saved now; what was typed while it was being sent stays.
        setEdits((v) => Object.fromEntries(Object.entries(v).filter(([name, typed]) => typed !== data[name as Name])));
        setDone(true);
      },
      onError: (err) => {
        const { status, info } = err as unknown as { status?: number; info?: { code?: string; detail?: string; errors?: { pointer: string }[] } };
        if (status === 409 && info?.code === 'identity.association_already_connected') return setFieldErrors({ edrpou: t.edrpouTaken });
        // The reason of a вимкнене ОСББ is the only server text shown.
        if (status === 403 && info?.code === 'identity.association_disabled') return setRefusal(uk.association.disabled(info.detail ?? ''));
        const pointed = (info?.errors ?? []).map((x) => x.pointer.replace(/^\//, ''));
        const broken = names.filter(([name]) => pointed.includes(name)).map(([name]) => [name, uk.applications.filing.fieldErrors[name]]);
        if (status === 422 && broken.length > 0) return setFieldErrors(Object.fromEntries(broken));
        setRefusal(boardOnlyText(err) ?? failedText);
      },
    });
  };

  return (
    <form aria-label={label} noValidate onSubmit={submit} className="grid gap-4">
      {refusal && <InlineAlert title={refusal} />}
      {names.map(([name, text]) => (
        <div key={name} className="grid gap-1.5">
          <Label htmlFor={`association-${name}`}>{text}</Label>
          <Input
            id={`association-${name}`}
            inputMode={name === 'edrpou' ? 'numeric' : undefined}
            disabled={!canWrite}
            aria-invalid={fieldErrors[name] ? true : undefined}
            aria-describedby={fieldErrors[name] ? `association-${name}-error` : undefined}
            value={value(name)}
            onChange={(e) => {
              setDone(false);
              setEdits((v) => ({ ...v, [name]: e.target.value }));
            }}
          />
          {fieldErrors[name] && (
            <p id={`association-${name}-error`} className="text-[13px] text-destructive">
              {fieldErrors[name]}
            </p>
          )}
        </div>
      ))}
      {canWrite && (
        <Button type="submit" disabled={save.isPending} className="justify-self-start">
          {submitLabel}
        </Button>
      )}
      {savedText && (
        <p role="status" className="text-sm font-semibold">
          {done ? savedText : null}
        </p>
      )}
    </form>
  );
}
