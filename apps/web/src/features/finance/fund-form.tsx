import { useQueryClient } from '@tanstack/react-query';
import { useId, useState } from 'react';

import { getGetAssociationFundQueryKey, useGetAssociationFund, useUpdateAssociationFund } from '@/api/gen/endpoints/finance/finance';
import type { AssociationFund } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { DateField } from '@/components/ui/date-field';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogTitle } from '@/components/ui/dialog';
import { InfoHint } from '@/components/ui/info-hint';
import { Input } from '@/components/ui/input';
import { RequiredNote } from '@/components/ui/label';
import { Field, readAmount, writeAmount } from '@/features/governance/documents/amounts';
import { Loaded, RecordForm } from '@/features/identity/association/record-form';
import { useRights } from '@/features/identity/shell/use-rights';
import { uk } from '@/i18n/uk';

import { DocumentField } from './document-field';

const t = uk.fund;

const fromFund = (f: AssociationFund) => ({
  has_managing_company: f.has_managing_company,
  company_manages_fund: f.company_manages_fund,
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
type Flag = 'has_managing_company' | 'company_manages_fund';

// What each flag's part holds; the company's part includes the fund's.
const fundPart = ['agreement_document_id', 'agreement_signed_on', 'service_fee_kopiyky'] as const;
const partOf = {
  has_managing_company: ['managing_company_name', 'managing_company_edrpou', 'contract_document_id', ...fundPart],
  company_manages_fund: fundPart,
} as const;
const labels = {
  managing_company_name: t.companyName,
  managing_company_edrpou: t.edrpou,
  contract_document_id: t.contractDocument,
  agreement_document_id: t.agreementDocument,
  agreement_signed_on: t.signedOn,
  service_fee_kopiyky: t.serviceFee,
};
// Saved or typed: what saving with the flag off would clear.
const held = (flag: Flag, values: Values, saved: Values) => partOf[flag].filter((name) => values[name].trim() || saved[name]);

function unread(v: Values, form: HTMLFormElement) {
  const errors: Partial<Record<keyof Values, string>> = {};
  const fee = v.has_managing_company && v.company_manages_fund;
  for (const name of ['contribution_kopiyky', ...(fee ? (['service_fee_kopiyky'] as const) : [])] as const) {
    if (readAmount(v[name]) === undefined) errors[name] = t.fieldErrors[name];
  }
  // A partly typed date reads as '' and must not be saved as «no date».
  if (form.querySelector<HTMLInputElement>('input[type="date"]')?.validity.badInput) errors.agreement_signed_on = uk.partialDate;
  return errors;
}

// What a flag hides is sent empty, whatever was typed.
const toInput = (v: Values) => {
  const company = v.has_managing_company;
  const managed = company && v.company_manages_fund;
  return {
    has_managing_company: company,
    company_manages_fund: managed,
    name: v.name || null,
    iban: v.iban || null,
    bank_name: v.bank_name || null,
    contribution_kopiyky: readAmount(v.contribution_kopiyky) ?? null,
    managing_company_name: (company && v.managing_company_name) || null,
    managing_company_edrpou: (company && v.managing_company_edrpou) || null,
    contract_document_id: (company && v.contract_document_id) || null,
    agreement_document_id: (managed && v.agreement_document_id) || null,
    agreement_signed_on: (managed && v.agreement_signed_on) || null,
    service_fee_kopiyky: managed ? (readAmount(v.service_fee_kopiyky) ?? null) : null,
  };
};

export function FundForm({ associationId }: { associationId: string }) {
  const queryClient = useQueryClient();
  const query = useGetAssociationFund(associationId, { query: { retry: false } });
  const update = useUpdateAssociationFund();
  const { canManage } = useRights(associationId);
  const [turningOff, setTurningOff] = useState<{ flag: Flag; box: HTMLInputElement }>();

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
          {({ values, errors, set, reset }) => {
            const text = (name: Exclude<keyof Values, Flag>, label: string, inputMode?: 'numeric' | 'decimal', required?: boolean) => (
              <Field id={`fund-${name}`} label={label} error={errors[name]} required={required}>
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
            const saved = fromFund(read);
            // What was typed under a flag goes with it, or it would later hide somebody else's save.
            const switchOff = (name: Flag) => {
              set(name, false);
              reset(...partOf[name], ...(name === 'has_managing_company' ? (['company_manages_fund'] as const) : []));
            };
            const flag = (name: Flag, label: string) => (
              <FlagBox
                id={`fund-${name}`}
                label={label}
                error={errors[name]}
                disabled={!canManage}
                checked={values[name]}
                onChange={(box) => {
                  if (!box.checked && held(name, values, saved).length > 0) setTurningOff({ flag: name, box });
                  else if (box.checked) set(name, true);
                  else switchOff(name);
                }}
              />
            );
            const company = values.has_managing_company;
            // The fee and its date come together: either one, once entered, asks for the other.
            const dateRequired = canManage && !!values.service_fee_kopiyky.trim();
            const feeRequired = canManage && !!values.agreement_signed_on;
            const cleared = turningOff ? held(turningOff.flag, values, saved) : [];
            return (
              <>
                {canManage && company && <RequiredNote />}
                <Group legend={t.company} hint={company ? t.documentsHint : undefined}>
                  {flag('has_managing_company', t.hasCompany)}
                  {company && (
                    <>
                      {text('managing_company_name', t.companyName, undefined, canManage)}
                      {text('managing_company_edrpou', t.edrpou, 'numeric')}
                      {document('contract_document_id', t.contractDocument)}
                      {flag('company_manages_fund', t.companyManagesFund)}
                    </>
                  )}
                  {company && values.company_manages_fund && (
                    <>
                      {document('agreement_document_id', t.agreementDocument)}
                      <Field id="fund-agreement_signed_on" label={t.signedOn} error={errors.agreement_signed_on} required={dateRequired}>
                        {(p) => <DateField {...p} disabled={!canManage} value={values.agreement_signed_on} onChange={(e) => set('agreement_signed_on', e.target.value)} />}
                      </Field>
                      <Field id="fund-service_fee_kopiyky" label={t.serviceFee} error={errors.service_fee_kopiyky} required={feeRequired}>
                        {(p) => (
                          <div className="flex items-center gap-1">
                            <Input {...p} inputMode="decimal" disabled={!canManage} value={values.service_fee_kopiyky} onChange={(e) => set('service_fee_kopiyky', e.target.value)} />
                            <InfoHint>{t.serviceFeeHint}</InfoHint>
                          </div>
                        )}
                      </Field>
                    </>
                  )}
                </Group>
                <Group legend={t.fund}>
                  {text('name', t.name)}
                  {text('iban', t.iban)}
                  {text('bank_name', t.bank)}
                  {text('contribution_kopiyky', t.contribution, 'decimal')}
                </Group>
                {turningOff && (
                  <Dialog open onOpenChange={(open) => !open && setTurningOff(undefined)}>
                    <DialogContent
                      onCloseAutoFocus={(e) => {
                        e.preventDefault();
                        turningOff.box.focus();
                      }}
                    >
                      <DialogTitle>{turningOff.flag === 'has_managing_company' ? t.offCompanyTitle : t.offFundTitle}</DialogTitle>
                      <DialogDescription>
                        {[
                          t.offCleared(cleared.map((name) => labels[name]).join(', ')),
                          saved.service_fee_kopiyky && t.offFeeRecord,
                          cleared.some((name) => name.endsWith('_document_id')) && t.offFiles,
                        ]
                          .filter(Boolean)
                          .join(' ')}
                      </DialogDescription>
                      <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => setTurningOff(undefined)}>
                          {uk.protocolPage.cancel}
                        </Button>
                        <Button
                          type="button"
                          onClick={() => {
                            switchOff(turningOff.flag);
                            setTurningOff(undefined);
                          }}
                        >
                          {t.off}
                        </Button>
                      </DialogFooter>
                    </DialogContent>
                  </Dialog>
                )}
              </>
            );
          }}
        </RecordForm>
      )}
    </Loaded>
  );
}

function FlagBox({ id, label, error, disabled, checked, onChange }: { id: string; label: string; error?: string; disabled: boolean; checked: boolean; onChange: (box: HTMLInputElement) => void }) {
  return (
    <div className="grid gap-1.5">
      <label className="flex items-center gap-2 text-sm">
        <input type="checkbox" className="size-4 shrink-0 accent-primary" aria-describedby={error ? `${id}-error` : undefined} aria-invalid={error ? true : undefined} disabled={disabled} checked={checked} onChange={(e) => onChange(e.currentTarget)} />
        {label}
      </label>
      {error && (
        <p id={`${id}-error`} className="text-[13px] text-destructive">
          {error}
        </p>
      )}
    </div>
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
