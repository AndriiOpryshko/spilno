// A record read and replaced as a whole: the association's data, its requisites and its fund.
import { useMutation } from '@tanstack/react-query';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import { InlineAlert } from '@/features/governance/inline-alert';
import { isNoAccessProblem } from '@/features/identity/shell/entry';
import { PageSkeleton, RequestFallback } from '@/features/identity/shell/request-fallback';
import { boardOnlyText } from '@/features/identity/shell/use-rights';
import { uk } from '@/i18n/uk';

type Problem = { status?: number; info?: { code?: string; detail?: string; errors?: { pointer: string }[] } };

export function Loaded<T>({
  query,
  children,
}: {
  query: { data?: { data: T }; error: unknown; refetch: () => unknown };
  children: (data: T) => React.ReactNode;
}) {
  const error = query.error as Problem | null;
  // A failed re-read keeps the typed values on screen, unless the access itself is gone.
  if (error && (!query.data || error.status === 401 || error.status === 403)) {
    // The layout owns the suspended notice of a вимкнене ОСББ.
    if (error.status === 403 && error.info?.code === 'identity.association_disabled') return null;
    return <RequestFallback error={error} onRetry={() => void query.refetch()} />;
  }
  return query.data ? children(query.data.data) : <PageSkeleton />;
}

// The keys of `Values` are the API's field names: a 422 pointer finds its field by them.
interface Props<Values> {
  label: string;
  current: Values;
  canWrite: boolean;
  submitLabel?: string;
  // Without it the form has no status line.
  savedText?: string;
  failedText: string;
  errorTexts: Record<keyof Values, string>;
  // A 409 code that names a field.
  conflicts?: Record<string, Partial<Record<keyof Values, string>>>;
  // What the form itself cannot read; nothing is sent while there is any.
  check?: (values: Values, form: HTMLFormElement) => Partial<Record<keyof Values, string>>;
  send: (values: Values) => Promise<unknown>;
  children: (state: {
    values: Values;
    errors: Partial<Record<keyof Values, string>>;
    set: <K extends keyof Values>(name: K, value: Values[K]) => void;
    // Forgets what was typed: the fields follow the latest read again.
    reset: (...names: (keyof Values)[]) => void;
  }) => React.ReactNode;
}

export function RecordForm<Values extends Record<string, string | boolean>>({ label, current, canWrite, submitLabel = uk.associationData.save, savedText, failedText, errorTexts, conflicts, check, send, children }: Props<Values>) {
  const save = useMutation({ mutationFn: send });
  // Only what the person changed is kept here; every other field follows the latest read.
  const [edits, setEdits] = useState<Partial<Values>>({});
  const [errors, setErrors] = useState<Partial<Record<keyof Values, string>>>({});
  const [refusal, setRefusal] = useState<string | undefined>();
  const [done, setDone] = useState(false);

  // 401 and «not a current member» are answered by RequestFallback, which navigates away.
  if ((save.error as Problem | null)?.status === 401 || isNoAccessProblem(save.error)) {
    return <RequestFallback error={save.error} onRetry={save.reset} />;
  }

  const values: Values = { ...current, ...edits };

  const submit = (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    setRefusal(undefined);
    setDone(false);
    const unread = check?.(values, e.currentTarget) ?? {};
    setErrors(unread);
    if (Object.keys(unread).length > 0) return;
    save.mutate(values, {
      onSuccess: () => {
        // What was sent is saved now; what was typed while it was being sent stays.
        setEdits((v) => Object.fromEntries(Object.entries(v).filter(([name, typed]) => typed !== values[name])) as Partial<Values>);
        setDone(true);
      },
      onError: (err) => {
        // Typed back to the saved value while the failed save was in flight: no edit, as in `set`.
        setEdits((v) => Object.fromEntries(Object.entries(v).filter(([name, typed]) => typed !== current[name])) as Partial<Values>);
        const { status, info } = err as unknown as Problem;
        const conflict = status === 409 && info?.code ? conflicts?.[info.code] : undefined;
        if (conflict) return setErrors(conflict);
        // The reason of a вимкнене ОСББ is the only server text shown.
        if (status === 403 && info?.code === 'identity.association_disabled') return setRefusal(uk.association.disabled(info.detail ?? ''));
        const broken = (info?.errors ?? []).map((x) => x.pointer.replace(/^\//, '')).filter((name) => name in errorTexts);
        if (status === 422 && broken.length > 0) return setErrors(Object.fromEntries(broken.map((name) => [name, errorTexts[name]])) as Partial<Record<keyof Values, string>>);
        setRefusal(boardOnlyText(err) ?? failedText);
      },
    });
  };

  const set = <K extends keyof Values>(name: K, value: Values[K]) => {
    setDone(false);
    setEdits((v) => {
      const next = { ...v, [name]: value };
      // The saved value is no edit and must follow the next read; during a save `current` is still the old one.
      if (!save.isPending && value === current[name]) delete next[name];
      return next;
    });
  };

  const reset = (...names: (keyof Values)[]) =>
    setEdits((v) => Object.fromEntries(Object.entries(v).filter(([name]) => !names.includes(name))) as Partial<Values>);

  return (
    <form aria-label={label} noValidate onSubmit={submit} className="grid gap-4">
      {refusal && <InlineAlert title={refusal} />}
      {children({ values, errors, set, reset })}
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
