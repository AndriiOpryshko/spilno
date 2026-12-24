import { useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';

import { getGetAssociationSettingsQueryKey, useGetAssociationSettings, useSaveAssociationSettings } from '@/api/gen/endpoints/governance/governance';
import type { AssociationSettings } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { InlineAlert } from '@/features/governance/inline-alert';
import { isNoAccessProblem } from '@/features/identity/shell/entry';
import { PageSkeleton, RequestFallback } from '@/features/identity/shell/request-fallback';
import { uk } from '@/i18n/uk';

interface Problem {
  code?: string;
  detail?: string;
  errors?: { pointer: string }[];
}

const t = uk.settings;

const parts = (err: unknown) => {
  const { status, info } = (err ?? {}) as { status?: number; info?: Problem };
  return { status, info };
};

// 401 and «not a current member» are answered by RequestFallback, which navigates away.
const leavesPage = (err: unknown) => parts(err).status === 401 || isNoAccessProblem(err);

// The text of a refusal that names no field, or `fallback`. The reason of a вимкнене ОСББ is the only server text shown.
const refusalText = (err: unknown, fallback: string) => {
  const { status, info } = parts(err);
  if (status === 403 && info?.code === 'identity.association_disabled') return uk.association.disabled(info.detail ?? '');
  if (status === 404) return t.notFound;
  return fallback;
};

// The association settings (T37a B1).
export function SettingsForm({ associationId }: { associationId: string }) {
  const query = useGetAssociationSettings(associationId);
  const { status, info } = parts(query.error);
  const missing = status === 409 && info?.code === 'governance.settings_missing';

  if (query.isPending) return <PageSkeleton />;
  // A failed re-read keeps the typed values on screen, unless the access itself is gone.
  if (query.isError && !missing && (!query.data || status === 401 || status === 403)) {
    const disabledOrGone = status === 404 || info?.code === 'identity.association_disabled';
    if (!disabledOrGone) return <RequestFallback error={query.error} onRetry={() => void query.refetch()} />;
    return (
      <div className="max-w-2xl px-4 py-6 lg:px-8">
        <InlineAlert title={refusalText(query.error, t.failed)} />
      </div>
    );
  }
  return (
    <Fields
      associationId={associationId}
      current={missing ? undefined : query.data?.data}
      reread={async () => (await query.refetch()).data?.data}
    />
  );
}

type Name = 'meeting_form' | 'signers' | 'register_start_number';

function Fields({
  associationId,
  current,
  reread,
}: {
  associationId: string;
  current?: AssociationSettings;
  reread: () => Promise<AssociationSettings | undefined>;
}) {
  const queryClient = useQueryClient();
  const save = useSaveAssociationSettings();
  const [values, setValues] = useState<Record<Name, string>>({
    meeting_form: current?.meeting_form ?? '',
    signers: current?.signers ?? '',
    register_start_number: current ? String(current.register_start_number) : '',
  });
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [refusal, setRefusal] = useState<string | undefined>();
  const [done, setDone] = useState(false);
  const [lockedByServer, setLockedByServer] = useState(false);
  // A next number above the start one means a number was already issued (ADR-0017).
  const locked = lockedByServer || (current !== undefined && current.next_number > current.register_start_number);

  if (leavesPage(save.error)) return <RequestFallback error={save.error} onRetry={save.reset} />;

  const set = (name: Name) => (e: React.ChangeEvent<HTMLInputElement>) => {
    setDone(false);
    setValues((v) => ({ ...v, [name]: e.target.value }));
  };
  const restoreNumber = (from: AssociationSettings | undefined) => {
    if (from) setValues((v) => ({ ...v, register_start_number: String(from.register_start_number) }));
  };

  const submit = (e: React.FormEvent) => {
    e.preventDefault();
    setFieldErrors({});
    setRefusal(undefined);
    setDone(false);
    const data = { meeting_form: values.meeting_form, signers: values.signers, register_start_number: Number(values.register_start_number) };
    save.mutate(
      { associationId, data },
      {
        onSuccess: (response) => {
          queryClient.setQueryData(getGetAssociationSettingsQueryKey(associationId), response);
          setDone(true);
        },
        onError: (err) => {
          const { status, info } = parts(err);
          if (status === 409 && info?.code === 'governance.register_start_locked') {
            setLockedByServer(true);
            setRefusal(t.locked);
            restoreNumber(current);
            void reread().then(restoreNumber);
            return;
          }
          const names = (info?.errors ?? []).map((x) => x.pointer.replace(/^\//, ''));
          if (status !== 422 || names.length === 0) return setRefusal(refusalText(err, t.failed));
          setFieldErrors(Object.fromEntries(names.filter((n) => n in values).map((n) => [n, t.fieldErrors[n] ?? t.failed])));
          const hidden = names.filter((n) => !(n in values));
          if (hidden.length > 0) setRefusal(t.refusedFields(hidden.map((n) => t.fieldNames[n] ?? n).join(', ')));
        },
      },
    );
  };

  const field = (name: Name, label: string, props?: React.ComponentProps<typeof Input>, hint?: string) => {
    const error = fieldErrors[name];
    const describedBy = [error && `settings-${name}-error`, hint && `settings-${name}-hint`].filter(Boolean).join(' ');
    return (
      <div className="grid gap-1.5">
        <Label htmlFor={`settings-${name}`}>{label}</Label>
        <Input
          {...props}
          id={`settings-${name}`}
          value={values[name]}
          onChange={set(name)}
          aria-invalid={error ? true : undefined}
          aria-describedby={describedBy || undefined}
        />
        {error && (
          <p id={`settings-${name}-error`} className="text-[13px] text-destructive">
            {error}
          </p>
        )}
        {hint && (
          <p id={`settings-${name}-hint`} className="text-[13px] text-muted-foreground">
            {hint}
          </p>
        )}
      </div>
    );
  };

  return (
    <form noValidate onSubmit={submit} className="grid max-w-2xl gap-4 px-4 py-6 lg:px-8">
      <p className="text-sm text-muted-foreground">{t.intro}</p>
      {refusal && <InlineAlert title={refusal} />}
      {field('meeting_form', t.meetingForm)}
      {field('signers', t.signers)}
      {field(
        'register_start_number',
        t.registerStart,
        { type: 'number', min: 1, readOnly: locked },
        // After a 409 the alert above already says it.
        locked && refusal !== t.locked ? t.locked : undefined,
      )}
      <Button type="submit" disabled={save.isPending} className="justify-self-start">
        {save.isPending ? t.saving : t.save}
      </Button>
      <p role="status" className="text-sm font-semibold">
        {done ? t.saved : null}
      </p>
    </form>
  );
}
