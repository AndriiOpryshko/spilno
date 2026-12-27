import { useAllMemberships } from '@/features/identity/shell/use-all-memberships';

// A вимкнене ОСББ refuses every governance read (ADR-0007); the layout shows the suspended notice,
// so the screens show no records and no load error for it.
export const isDisabledProblem = (error: unknown) => {
  const { status, info } = (error ?? {}) as { status?: number; info?: { code?: string } };
  return status === 403 && info?.code === 'identity.association_disabled';
};

export function useAssociationName(associationId: string) {
  // The layout already loaded the roster; this reads the same cache entry.
  const { data: roster } = useAllMemberships({ refetchOnMount: false });
  return roster?.data.items.find((m) => m.association_id === associationId)?.association_name;
}
