import type { AssociationInput } from '@/api/gen/model';
import { Input } from '@/components/ui/input';
import { RequiredNote } from '@/components/ui/label';
import { Field } from '@/features/governance/documents/amounts';
import { uk } from '@/i18n/uk';

import { RecordForm } from './record-form';

const t = uk.associationData;

type Name = keyof AssociationInput;
const names: [Name, string][] = [
  ['association_name', t.name],
  ['edrpou', t.edrpou],
  ['association_address', t.address],
];
const errorTexts = Object.fromEntries(names.map(([name]) => [name, uk.applications.filing.fieldErrors[name]])) as Record<Name, string>;

interface Props {
  label: string;
  current?: Partial<Record<Name, string | null>>;
  canWrite?: boolean;
  submitLabel: string;
  failedText: string;
  savedText?: string;
  send: (data: AssociationInput) => Promise<unknown>;
}

// The name, code and address of an association: opening it and correcting it.
export function AssociationForm({ current, canWrite = true, send, ...texts }: Props) {
  return (
    <RecordForm
      {...texts}
      current={{ association_name: current?.association_name ?? '', edrpou: current?.edrpou ?? '', association_address: current?.association_address ?? '' }}
      canWrite={canWrite}
      errorTexts={errorTexts}
      conflicts={{ 'identity.association_already_connected': { edrpou: t.edrpouTaken } }}
      send={send}
    >
      {({ values, errors, set }) => (
        <>
          {canWrite && <RequiredNote />}
          {names.map(([name, label]) => (
            <Field key={name} id={`association-${name}`} label={label} error={errors[name]} required={canWrite}>
              {(p) => <Input {...p} inputMode={name === 'edrpou' ? 'numeric' : undefined} disabled={!canWrite} value={values[name]} onChange={(e) => set(name, e.target.value)} />}
            </Field>
          ))}
        </>
      )}
    </RecordForm>
  );
}
