import type { SignedCopyCorrection, SignedCopyUpload } from './gen/model';

// The multipart body of signing and correcting (orval.config.ts). `meeting_facts` must be a JSON part: the request
// validator refuses it as plain text, which is how the generated client would send it.
export function signedCopyForm(body: SignedCopyUpload | SignedCopyCorrection) {
  const form = new FormData();
  for (const [name, value] of Object.entries(body)) {
    if (value === undefined) continue;
    form.append(name, name === 'meeting_facts' ? new Blob([JSON.stringify(value)], { type: 'application/json' }) : (value as string | Blob));
  }
  return form;
}
