// The pages of an unsaved layout or sample inside a whole protocol (AC-122, AC-127).
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';

import { getPreviewSampleUrl, previewSample } from '@/api/gen/endpoints/governance/governance';
import type { SamplePreviewRequest } from '@/api/gen/model';
import { uk } from '@/i18n/uk';

import { useDebounced } from '../documents/shared';
import type { ProblemError } from '../upload-refusal';

// A preview is made once the typing has paused this long, so that it does not flood the API.
const pause = 1000;

// The texts beside the pages: from lg it breaks out of the settings column, an A4 page is unreadable in half of it.
// Margins, not a width: a width would stretch the grid tracks around it. The column is centred, so 50% is its middle.
export const splitView = 'grid items-start gap-6 lg:mx-[calc(50%-min(40rem,50vw-1.5rem))] lg:grid-cols-2';

// Every broken rule of a layout's text, in our words.
export function reasonsOf(error: unknown) {
  const t = uk.protocolLayouts;
  const { status, info } = (error ?? {}) as { status?: number; info?: { errors?: { pointer: string; detail: string }[] } };
  if (status !== 422) return [];
  return [
    ...new Set(
      (info?.errors ?? [])
        .filter((e) => e.pointer !== '/name')
        .map((e) => {
          const [, rule, name] = /^(\w+) (\{.+\})$/.exec(e.detail) ?? [];
          return t.rules[rule ?? '']?.(name!) ?? t.fieldErrors.body;
        }),
    ),
  ];
}

// A text with broken rules keeps the last good pages on the screen.
export function useSamplePreview(associationId: string, request: SamplePreviewRequest, visible: boolean, fits: (r: SamplePreviewRequest) => boolean) {
  const queryClient = useQueryClient();
  // A string, so that the same texts in a new object do not start the pause anew.
  const settled = useDebounced(JSON.stringify(request), pause);
  const query = useQuery(
    {
      queryKey: [getPreviewSampleUrl(associationId), settled],
      // The signal drops the request for a text that was typed over.
      queryFn: ({ signal }) => previewSample(associationId, JSON.parse(settled) as SamplePreviewRequest, { signal }),
      enabled: visible && fits(JSON.parse(settled) as SamplePreviewRequest),
      retry: false,
      gcTime: 0,
      refetchOnWindowFocus: false,
    },
    queryClient,
  );
  const [good, setGood] = useState(query.data);
  if (query.data && query.data !== good) setGood(query.data);
  const reasons = reasonsOf(query.error as ProblemError | null);
  const data = query.data ?? good;
  return {
    reasons,
    shown: !!data || reasons.length === 0,
    query: { data, error: reasons.length > 0 ? null : query.error, isFetching: query.isFetching, refetch: query.refetch },
  };
}
