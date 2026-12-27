import { useQueryClient } from '@tanstack/react-query';
import { useId } from 'react';

import { getGetAssociationFundQueryKey, useGetAssociationFund, useUpdateAssociationFund } from '@/api/gen/endpoints/finance/finance';
import type { AssociationFund } from '@/api/gen/model';
import { DateField } from '@/components/ui/date-field';
import { InfoHint } from '@/components/ui/info-hint';
import { Input } from '@/components/ui/input';
import { Field, readAmount, writeAmount } from '@/features/governance/documents/amounts';
import { Loaded, RecordForm } from '@/features/identity/association/record-form';
import { useRights } from '@/features/identity/shell/use-rights';
import { uk } from '@/i18n/uk';

import { DocumentField } from './document-field';

const t = uk.fund;

const fromFund = (f: AssociationFund) => ({
  name: f.name ?? '',
  iban: f.iban ?? '',
  bank_name: f.bank_name ?? '',
  contribution_kopiyky: writeAmount(f.contribution_kopiyky),
  managing_company_name: f.managing_company_name ?? '',
  managing_company_edrpou: f.managing_company_edrpou ?? '',
  contract_document_id: f.contract_document_id ?? '',
  agreement_document_id: f.agreement_document_id ?? '',
  agreement_signed_on: f.agreement_signed_on ?? '',
  service_fee_kopiyky: writeAmount(f.service_fee_kopiyky),
});
type Values = ReturnType<typeof fromFund>;

function unread(v: Values, form: HTMLFormElement) {
  const errors: Partial<Record<keyof Values, string>> = {};
  for (const name of ['contribution_kopiyky', 'service_fee_kopiyky'] as const) {
    if (readAmount(v[name]) === undefined) errors[name] = t.fieldErrors[name];
  }
  // A partly typed date reads as '' and must not be saved as «no date».
  if (form.querySelector<HTMLInputElement>('input[type="date"]')?.validity.badInput) errors.agreement_signed_on = t.partialDate;
  return errors;
}

const toInput = (v: Values) => ({
  name: v.name || null,
  iban: v.iban || null,
  bank_name: v.bank_name || null,
  contribution_kopiyky: readAmount(v.contribution_kopiyky) ?? null,
  managing_company_name: v.managing_company_name || null,
  managing_company_edrpou: v.managing_company_edrpou || null,
  contract_document_id: v.contract_document_id || null,
  agreement_document_id: v.agreement_document_id || null,
  agreement_signed_on: v.agreement_signed_on || null,
  service_fee_kopiyky: readAmount(v.service_fee_kopiyky) ?? null,
});

export function FundForm({ associationId }: { associationId: string }) {
  const queryClient = useQueryClient();
  const query = useGetAssociationFund(associationId, { query: { retry: false } });
  const update = useUpdateAssociationFund();
  const { canManage } = useRights(associationId);

  const send = async (values: Values) => {
    const saved = await update.mutateAsync({ associationId, data: toInput(values) });
    const key = getGetAssociationFundQueryKey(associationId);
    queryClient.setQueryData(key, saved);
    void queryClient.invalidateQueries({ queryKey: key });
  };

  return (
    <Loaded query={query}>
      {(read) => (
        <RecordForm
          label={t.title}
          current={fromFund(read)}
          canWrite={canManage}
          savedText={t.saved}
          failedText={t.failed}
          errorTexts={t.fieldErrors}
          check={unread}
          send={send}
        >
          {({ values, errors, set }) => {
            const text = (name: keyof Values, label: string, inputMode?: 'numeric' | 'decimal') => (
              <Field id={`fund-${name}`} label={label} error={errors[name]}>
                {(p) => <Input {...p} inputMode={inputMode} disabled={!canManage} value={values[name]} onChange={(e) => set(name, e.target.value)} />}
              </Field>
            );
            const document = (name: 'contract_document_id' | 'agreement_document_id', label: string) => (
              <DocumentField
                associationId={associationId}
                label={label}
                value={values[name]}
                error={errors[name]}
                canWrite={canManage}
                onChange={(id) => set(name, id)}
              />
            );
            return (
              <>
                <Group legend={t.fund}>
                  {text('name', t.name)}
                  {text('iban', t.iban)}
                  {text('bank_name', t.bank)}
                  {text('contribution_kopiyky', t.contribution, 'decimal')}
                </Group>
                <Group legend={t.company}>
                  {text('managing_company_name', t.companyName)}
                  {text('managing_company_edrpou', t.edrpou, 'numeric')}
                </Group>
                <Group legend={t.agreement} hint={t.documentsHint}>
                  {document('contract_document_id', t.contractDocument)}
                  {document('agreement_document_id', t.agreementDocument)}
                  <Field id="fund-agreement_signed_on" label={t.signedOn} error={errors.agreement_signed_on}>
                    {(p) => <DateField {...p} disabled={!canManage} value={values.agreement_signed_on} onChange={(e) => set('agreement_signed_on', e.target.value)} />}
                  </Field>
                  <Field id="fund-service_fee_kopiyky" label={t.serviceFee} error={errors.service_fee_kopiyky}>
                    {(p) => (
                      <div className="flex items-center gap-1">
                        <Input {...p} inputMode="decimal" disabled={!canManage} value={values.service_fee_kopiyky} onChange={(e) => set('service_fee_kopiyky', e.target.value)} />
                        <InfoHint>{t.serviceFeeHint}</InfoHint>
                      </div>
                    )}
                  </Field>
                </Group>
              </>
            );
          }}
        </RecordForm>
      )}
    </Loaded>
  );
}

function Group({ legend, hint, children }: { legend: string; hint?: string; children: React.ReactNode }) {
  const id = useId();
  return (
    <fieldset aria-labelledby={id} className="grid gap-4">
      <legend className="mb-2 font-semibold">
        <span id={id}>{legend}</span>
        {hint && <InfoHint>{hint}</InfoHint>}
      </legend>
      {children}
    </fieldset>
  );
}
