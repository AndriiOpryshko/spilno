import { useCallback, useEffect, useRef, useState } from 'react';

import { checkSignedCopy } from '@/api/gen/endpoints/governance/governance';
import type { SignedCopyCheck, SignedCopyCheckDifferencesItem } from '@/api/gen/model';
import { formatDate, uk } from '@/i18n/uk';

import type { ProblemError } from '../upload-refusal';

const t = uk.signedCopy;
const limitMs = 60_000;

type Outcome = { result: SignedCopyCheck } | { failed: string };

// The model's look at a chosen scan (AC-142..144): it warns, never blocks and fills nothing in.
export function useScanCheck(associationId: string, protocolId: string) {
  const [checking, setChecking] = useState(false);
  const [outcome, setOutcome] = useState<Outcome>();
  // Ends the running request; its answer is dropped.
  const stop = useRef<() => void>(undefined);
  useEffect(() => () => stop.current?.(), []);

  const start = useCallback(
    (file: File | undefined) => {
      stop.current?.();
      setOutcome(undefined);
      setChecking(!!file);
      if (!file) return;
      const controller = new AbortController();
      let live = true;
      const end = () => {
        live = false;
        clearTimeout(timer);
      };
      const finish = (next: Outcome) => {
        if (!live) return;
        end();
        setOutcome(next);
        setChecking(false);
      };
      const timer = setTimeout(() => {
        finish({ failed: t.notCheckedReason['governance.reading_timeout']! });
        controller.abort();
      }, limitMs);
      stop.current = () => {
        end();
        controller.abort();
      };
      checkSignedCopy(associationId, protocolId, { scan: file }, { signal: controller.signal }).then(
        (response) => finish({ result: response.data }),
        (error: ProblemError) =>
          finish({ failed: t.notCheckedReason[error.status === undefined ? 'network' : (error.info?.code ?? '')] ?? t.notCheckedReason.failed! }),
      );
    },
    [associationId, protocolId],
  );

  const result = outcome && 'result' in outcome ? outcome.result : undefined;
  return { start, checking, outcome, differs: !!result?.differences.length };
}

// A read date that is not a date is shown as read.
const shown = (kind: string, value: string) => (kind === 'meeting_date' && /^\d{4}-\d{2}-\d{2}$/.test(value) ? formatDate(value) : value);

function words({ kind, on_scan, expected }: SignedCopyCheckDifferencesItem) {
  if (kind === 'draft_mark' || kind === 'signatures') return t.difference[kind];
  const scan = on_scan === null ? null : shown(kind, on_scan);
  const ours = expected === null ? null : shown(kind, expected);
  if (kind === 'items') {
    if (scan === null) return t.difference.itemMissing(ours ?? '—');
    if (ours === null) return t.difference.itemExtra(scan);
  }
  return t.difference[kind](scan ?? '—', ours ?? '—');
}

export function ScanCheckStatus({ checking, outcome }: { checking: boolean; outcome: Outcome | undefined }) {
  const result = outcome && 'result' in outcome ? outcome.result : undefined;
  return (
    <div role="status" className="space-y-2 text-sm empty:hidden">
      {checking && <p>{t.checking}</p>}
      {outcome && 'failed' in outcome && (
        // Not an InlineAlert: that is a live region of its own, and this one already speaks.
        <div className="rounded-lg bg-muted px-4 py-3">
          <p className="font-semibold">{t.notChecked}</p>
          <p className="text-[13px]">{outcome.failed}</p>
        </div>
      )}
      {result && result.differences.length === 0 && result.unreadable.length === 0 && <p className="font-medium">{t.matches}</p>}
      {!!result?.differences.length && (
        <div className="space-y-1 rounded-lg border border-warning bg-warning-subtle p-3 break-words">
          <p className="font-semibold">{t.differs}</p>
          <ul className="list-disc pl-5">
            {result.differences.map((d, i) => (
              <li key={i}>{words(d)}</li>
            ))}
          </ul>
        </div>
      )}
      {!!result?.unreadable.length && <p>{t.unreadable(result.unreadable.map((k) => t.kind[k]).join(', '))}</p>}
    </div>
  );
}
