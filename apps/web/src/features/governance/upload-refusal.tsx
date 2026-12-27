import { AssociationProblemNotice } from '@/features/identity/association/suspended-notice';
import { boardOnlyText } from '@/features/identity/shell/use-rights';
import { uk } from '@/i18n/uk';

import { InlineAlert } from './inline-alert';

const maxBytes = 20 * 1024 * 1024;
const maxNameLength = 255;
export const allowedTypes = ['application/pdf', 'image/jpeg', 'image/png'];

export type ProblemError = { status?: number; info?: { code?: string; detail?: string } };
export type Refusal = 'choose' | 'invalid' | 'empty' | 'name' | ProblemError;

// The same rule the server applies (governance.file_invalid); nothing is sent for a file it would refuse.
// The name is counted in characters (code points), as the server does.
export function checkFile(file: File): 'invalid' | 'empty' | 'name' | undefined {
  if (file.size === 0) return 'empty';
  const nameLength = [...file.name].length;
  if (nameLength === 0 || nameLength > maxNameLength) return 'name';
  if (file.size > maxBytes || !allowedTypes.includes(file.type)) return 'invalid';
}

export function UploadRefusal({ refusal, associationId, newVersion }: { refusal: Refusal; associationId: string; newVersion: boolean }) {
  if (refusal === 'choose') return <InlineAlert title={newVersion ? uk.documents.chooseVersion : uk.documents.chooseFile} />;
  if (refusal === 'empty') return <InlineAlert title={uk.documents.fileEmpty} />;
  if (refusal === 'name') return <InlineAlert title={uk.documents.fileNameInvalid} />;
  if (refusal === 'invalid' || refusal.info?.code === 'governance.file_invalid') return <InlineAlert title={uk.documents.fileInvalid} />;
  const boardOnly = boardOnlyText(refusal);
  if (boardOnly) return <InlineAlert title={boardOnly} />;
  const { status, info } = refusal;
  const known =
    (status === 403 && info?.code === 'identity.association_disabled') || (status === 409 && info?.code === 'governance.drive_not_connected');
  return known ? <AssociationProblemNotice error={refusal} associationId={associationId} /> : <InlineAlert title={uk.documents.uploadFailed} />;
}
