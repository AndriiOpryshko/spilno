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
import { useAllMemberships } from '@/features/identity/shell/use-all-memberships';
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
  // The layout already loaded the roster; this reads the same cache entry.
  const { data: memberships } = useAllMemberships({ refetchOnMount: false });
  const { status, info } = parts(query.error);
  const missing = status === 409 && info?.code === 'governance.settings_missing';

  // A re-read of a form with nothing saved has no data, so it is remembered that the empty form is on screen.
  const [empty, setEmpty] = useState(false);
  if (missing && !empty) setEmpty(true);
  const shown = query.data !== undefined || empty;

  if (query.isPending && !empty) return <PageSkeleton />;
  // A failed re-read keeps the typed values on screen, unless the access itself is gone.
  if (query.isError && !missing && (!shown || status === 401 || status === 403)) {
    const disabledOrGone = status === 404 || info?.code === 'identity.association_disabled';
    // The layout shows the notice once the membership says so; until then the reason is told here.
    const membership = memberships?.data.items.find((m) => m.association_id === associationId);
    if (info?.code === 'identity.association_disabled' && membership?.association_state === 'disabled') return null;
    if (!disabledOrGone) return <RequestFallback error={query.error} onRetry={() => void query.refetch()} />;
    return (
      <InlineAlert title={refusalText(query.error, t.failed)} />
    );
  }
  return (
    <Fields
      associationId={associationId}
      current={missing ? undefined : query.data?.data}
      reread={() => query.refetch()}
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
  reread: () => Promise<unknown>;
}) {
  const queryClient = useQueryClient();
  const save = useSaveAssociationSettings();
  // Only what the person changed is kept here; every other field follows the latest read.
  const [edits, setEdits] = useState<Partial<Record<Name, string>>>({});
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [refusal, setRefusal] = useState<string | undefined>();
  const [done, setDone] = useState(false);
  const [lockedByServer, setLockedByServer] = useState(false);
  // A next number above the start one means a number was already issued (ADR-0017).
  const locked = lockedByServer || (current !== undefined && current.next_number > current.register_start_number);

  const values: Record<Name, string> = {
    meeting_form: edits.meeting_form ?? current?.meeting_form ?? '',
    signers: edits.signers ?? current?.signers ?? '',
    // A locked number is the server's one, whatever was typed.
    register_start_number: (locked && current ? undefined : edits.register_start_number) ?? (current ? String(current.register_start_number) : ''),
  };

  if (leavesPage(save.error)) return <RequestFallback error={save.error} onRetry={save.reset} />;

  const set = (name: Name) => (e: React.ChangeEvent<HTMLInputElement>) => {
    setDone(false);
    setEdits((v) => ({ ...v, [name]: e.target.value }));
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
          // What was sent is saved now; what was typed while it was being sent stays.
          setEdits((v) => Object.fromEntries(Object.entries(v).filter(([name, value]) => value !== values[name as Name])));
          setDone(true);
        },
        onError: (err) => {
          const { status, info } = parts(err);
          if (status === 409 && info?.code === 'governance.register_start_locked') {
            setLockedByServer(true);
            setRefusal(t.locked);
            setEdits((v) => ({ ...v, register_start_number: undefined }));
            void reread();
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
    <form noValidate onSubmit={submit} className="grid gap-4">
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
