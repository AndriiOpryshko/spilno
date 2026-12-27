import { useQueryClient } from '@tanstack/react-query';

import { getGetAssociationRequisitesQueryKey, useGetAssociationRequisites, useUpdateAssociationRequisites } from '@/api/gen/endpoints/identity/identity';
import { Input } from '@/components/ui/input';
import { Field } from '@/features/governance/documents/amounts';
import { useRights } from '@/features/identity/shell/use-rights';
import { uk } from '@/i18n/uk';

import { Loaded, RecordForm } from './record-form';

const t = uk.requisites;

const fields = [
  ['phone', t.phone, 'tel'],
  ['email', t.email, 'email'],
  ['iban', t.iban, 'text'],
  ['bank_name', t.bank, 'text'],
] as const;

export function RequisitesForm({ associationId }: { associationId: string }) {
  const queryClient = useQueryClient();
  const query = useGetAssociationRequisites(associationId, { query: { retry: false } });
  const update = useUpdateAssociationRequisites();
  const { canManage } = useRights(associationId);

  const send = async (v: Record<(typeof fields)[number][0], string>) => {
    const saved = await update.mutateAsync({
      associationId,
      data: { phone: v.phone || null, email: v.email || null, iban: v.iban || null, bank_name: v.bank_name || null },
    });
    const key = getGetAssociationRequisitesQueryKey(associationId);
    queryClient.setQueryData(key, saved);
    void queryClient.invalidateQueries({ queryKey: key });
  };

  return (
    <Loaded query={query}>
      {(read) => (
        <RecordForm
          label={t.title}
          current={{ phone: read.phone ?? '', email: read.email ?? '', iban: read.iban ?? '', bank_name: read.bank_name ?? '' }}
          canWrite={canManage}
          savedText={t.saved}
          failedText={t.failed}
          errorTexts={t.fieldErrors}
          send={send}
        >
          {({ values, errors, set }) =>
            fields.map(([name, label, type]) => (
              <Field key={name} id={`requisites-${name}`} label={label} error={errors[name]}>
                {(p) => <Input {...p} type={type} disabled={!canManage} value={values[name]} onChange={(e) => set(name, e.target.value)} />}
              </Field>
            ))
          }
        </RecordForm>
      )}
    </Loaded>
  );
}
