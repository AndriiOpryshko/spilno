import { useQueryClient } from '@tanstack/react-query';

import { getListProtocolLayoutsQueryKey } from '@/api/gen/endpoints/governance/governance';

import { invalidateProtocols } from '../protocols/writes';

// After any change of a layout or the default: the list, and the protocols with their previews.
export function useRefreshLayouts(associationId: string) {
  const queryClient = useQueryClient();
  return () =>
    Promise.all([queryClient.invalidateQueries({ queryKey: getListProtocolLayoutsQueryKey(associationId) }), invalidateProtocols(queryClient, associationId)]);
}
