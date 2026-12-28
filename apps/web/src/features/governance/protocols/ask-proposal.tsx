// «Запропонувати текст» (US-17): a model reads the item's documents and answers with a proposal, held by the server.
import { useIsMutating, useQueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useId, useState } from 'react';

import {
  getListDecisionTemplatesQueryKey,
  getProposeAgendaItemTextsMutationKey,
  type ProposeAgendaItemTextsMutationVariables,
  useApplyItemProposal,
  useListDecisionTemplates,
  useProposeAgendaItemTexts,
  useRejectItemProposal,
} from '@/api/gen/endpoints/governance/governance';
import type { AgendaItem, ProposalRefinement, Protocol } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { InfoHint } from '@/components/ui/info-hint';
import { Label } from '@/components/ui/label';
import { selectClass } from '@/components/ui/select-class';
import { AssociationProblemNotice } from '@/features/identity/association/suspended-notice';
import { isNoAccessProblem } from '@/features/identity/shell/entry';
import { RequestFallback } from '@/features/identity/shell/request-fallback';
import { boardOnlyText, useRights } from '@/features/identity/shell/use-rights';
import { uk } from '@/i18n/uk';

import { InlineAlert } from '../inline-alert';
import type { ProblemError } from '../upload-refusal';
import { pointersOf, Refused, useProtocolWrites } from './writes';

const t = uk.protocolPage.proposal;
const maxFiles = 10;
const maxBytes = 40 * 1024 * 1024;

export function useProposing(associationId: string, protocol: Protocol, item: AgendaItem, enabled: boolean) {
  const queryClient = useQueryClient();
  const writes = useProtocolWrites(associationId, protocol.id);
  // Null until the person picks: the item's own sample stands preselected.
  const [picked, setChosen] = useState<string | null>(null);
  const list = useListDecisionTemplates(associationId, { query: { retry: false, enabled } });
  const templates = list.data?.data.items;
  // A deleted sample is none.
  const chosen = templates?.find((x) => x.id === (picked ?? item.template_id))?.id ?? '';
  const propose = useProposeAgendaItemTexts({
    mutation: {
      onSuccess: () => writes.reread(),
      // The work goes on on the server, or the page is behind: read it again.
      onError: (error: unknown) => {
        const { status } = error as ProblemError;
        if (!status || status >= 500 || status === 404 || status === 409) void writes.reread();
        if (status === 422) void queryClient.invalidateQueries({ queryKey: getListDecisionTemplatesQueryKey(associationId) });
      },
    },
  });
  const apply = useApplyItemProposal({ mutation: writes.mutation });
  const reject = useRejectItemProposal({ mutation: { onSuccess: () => writes.reread(), onError: writes.mutation.onError } });
  // Counted by item, so that a page opened again during a request is locked too.
  const pending =
    useIsMutating({
      mutationKey: getProposeAgendaItemTextsMutationKey(),
      predicate: (m) => (m.state.variables as ProposeAgendaItemTextsMutationVariables | undefined)?.agendaItemId === item.id,
    }) > 0;

  const tooMuch = item.documents.length > maxFiles || item.documents.reduce((sum, d) => sum + d.document.file.size_bytes, 0) > maxBytes;
  // Why nothing can be asked now.
  const why = (description: string) =>
    !protocol.proposing_available
      ? t.off
      : tooMuch
        ? t.tooMuch
        : !description.trim() && item.documents.length === 0
          ? t.nothing
          : pending
            ? t.waiting
            : undefined;

  const ask = (description: string, refine: ProposalRefinement | null, onSuccess?: () => void) => {
    apply.reset();
    reject.reset();
    propose.mutate(
      {
        associationId,
        protocolId: protocol.id,
        agendaItemId: item.id,
        data: { description: description || null, template_id: chosen || null, refine },
      },
      { onSuccess },
    );
  };

  return { propose, apply, reject, pending, why, ask, templates, chosen, setChosen };
}
export type Proposing = ReturnType<typeof useProposing>;

// Words a refused request for a proposal: the code picks them.
export function ProposalRefused({ associationId, proposing }: { associationId: string; proposing: Proposing }) {
  const { propose } = proposing;
  if (!propose.error) return null;
  const error = propose.error as ProblemError;
  const { status, info } = error;
  if (status === 401 || isNoAccessProblem(error)) return <RequestFallback error={error} onRetry={propose.reset} />;
  const code = info?.code ?? '';
  if (code === 'governance.drive_not_connected') return <AssociationProblemNotice error={error} associationId={associationId} />;
  const named = pointersOf(error);
  const title =
    code === 'identity.association_disabled'
      ? uk.association.disabled(info?.detail ?? '')
      : (boardOnlyText(error) ??
        t.refusal[code] ??
        (status === 404
          ? t.notFound
          : named.includes('template_id')
            ? t.templateGone
            : named.includes('description')
              ? uk.protocolPage.fieldErrors.description!
              : !status || status >= 500
                ? t.noAnswer
                : t.failed));
  return <InlineAlert title={title} />;
}

export function AskProposal({ associationId, item, description, proposing }: { associationId: string; item: AgendaItem; description: string; proposing: Proposing }) {
  const id = useId();
  const { selfHosted } = useRights(associationId);
  const { propose, pending, templates, chosen, setChosen } = proposing;
  const why = proposing.why(description);
  // A refused update is said beside the proposal while there is one.
  const failedHere = !item.proposal || !propose.variables?.data.refine;

  return (
    <div className="grid gap-2">
      {!!templates?.length && (
        <div className="grid gap-1.5">
          <Label htmlFor={`${id}-template`}>{t.template}</Label>
          <select id={`${id}-template`} className={selectClass} value={chosen} onChange={(e) => setChosen(e.target.value)}>
            <option value="">{t.anyTemplate}</option>
            {templates.map((x) => (
              <option key={x.id} value={x.id}>
                {x.name}
              </option>
            ))}
          </select>
        </div>
      )}
      <div className="flex flex-wrap items-center gap-1">
        <Button type="button" variant="outline" disabled={!!why} aria-describedby={`${id}-why`} onClick={() => proposing.ask(description, null)}>
          {pending ? t.asking : t.ask}
        </Button>
        <InfoHint id={`${id}-why`}>{why ?? t.askHint}</InfoHint>
        {templates?.length === 0 && (
          <Link className="ml-2 text-[13px] underline" to="/o/$associationId/settings" params={{ associationId }} search={selfHosted ? { tab: 'protocols' } : {}}>
            {t.addTemplates}
          </Link>
        )}
      </div>
      {/* In the page before its text changes, so that the change is announced. */}
      <p role="status" className="text-[13px] text-muted-foreground empty:sr-only">
        {pending ? t.waiting : propose.isSuccess && item.proposal ? t.ready : null}
      </p>
      {!pending && failedHere && <ProposalRefused associationId={associationId} proposing={proposing} />}
      {/* The refusal stays in sight when the proposal it was about is no longer offered. */}
      {!item.proposal && (
        <>
          <Refused error={proposing.apply.error} onRetry={proposing.apply.reset} />
          <Refused error={proposing.reject.error} onRetry={proposing.reject.reset} />
        </>
      )}
      {item.outdated_proposal && (
        <p role="note" className="rounded-md bg-warning-subtle px-3 py-2 text-[13px]">
          {t.outdated}
        </p>
      )}
    </div>
  );
}
