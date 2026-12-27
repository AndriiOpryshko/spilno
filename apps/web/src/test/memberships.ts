import type { Membership } from '@/api/gen/model';

// The answer of GET /identity/memberships for a screen rendered on its own.
export const membershipsOf = (association_id: string, position: Membership['position'] = 'head') => ({
  items: [{ association_id, association_name: 'ОСББ «Липки»', association_state: 'connected', board_member_id: position && '00000000-0000-7000-8000-00000000b001', position }],
  next_cursor: null,
});
