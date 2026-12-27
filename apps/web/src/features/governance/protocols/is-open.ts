import type { ProtocolSummary } from '@/api/gen/model';

// Not finished: it can still be worked on.
export const isOpen = (p: ProtocolSummary) => p.state !== 'signed' && p.state !== 'withdrawn';
