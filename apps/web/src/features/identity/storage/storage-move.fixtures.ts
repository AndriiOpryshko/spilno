import type { StorageConnection, StorageMove, UnreadableFile } from '@/api/gen/model';

// Shared by the tests and the stories of the move.
export const oldAccount = 'osbb@example.test';
export const newAccount = 'osbb-2@example.test';

export const connectionOf = (over: Partial<StorageConnection> = {}): StorageConnection => ({
  connected: true,
  has_files: true,
  google_account_email: oldAccount,
  connected_by_member_id: null,
  connected_at: '2026-11-10T10:00:00Z',
  move: null,
  left_files: [],
  moved_from_account_email: null,
  ...over,
});

export const moveOf = (over: Partial<StorageMove> = {}): StorageMove => ({
  state: 'running',
  problem: null,
  google_account_email: newAccount,
  files_total: 12,
  bytes_total: 24 * 1024 * 1024,
  files_copied: 5,
  bytes_copied: 9 * 1024 * 1024,
  unreadable_files: [],
  ...over,
});

export const unreadable: UnreadableFile[] = [
  { file_id: '00000000-0000-7000-8000-0000000000f1', document_id: '00000000-0000-7000-8000-0000000000d1', name: 'Кошторис.pdf', reason: 'missing' },
  { file_id: '00000000-0000-7000-8000-0000000000f2', document_id: null, name: 'Протокол № 3.pdf', reason: 'changed' },
];
