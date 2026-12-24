import { useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';

import { getListProtocolsQueryKey, useAddAgendaItemFromCase } from '@/api/gen/endpoints/governance/governance';
import { uk } from '@/i18n/uk';

interface Props {
  associationId: string;
  meetingId: string;
  caseId: string;
  onOpened: (protocolId: string) => void;
}

const t = uk.drafts;

export function OpenDraftButton({ associationId, meetingId, caseId, onOpened }: Props) {
  const queryClient = useQueryClient();
  const [refusal, setRefusal] = useState<string>();
  const open = useAddAgendaItemFromCase();

  const submit = () =>
    open.mutate(
      { associationId, meetingId, data: { case_id: caseId } },
      {
        onSuccess: ({ data }) => {
          void queryClient.invalidateQueries({ queryKey: getListProtocolsQueryKey(associationId) });
          onOpened(data.id);
        },
        onError: (error: unknown) => {
          const { info } = error as { info?: { code?: string; detail?: string } };
          if (info?.code === 'identity.association_disabled') return setRefusal(t.disabled(info.detail ?? ''));
          if (info?.code === 'governance.settings_missing') return setRefusal(t.settingsMissing);
          if (info?.code === 'governance.protocol_locked') return setRefusal(t.locked);
          setRefusal(info?.detail ?? t.failed);
        },
      },
    );

  return (
    <div>
      {refusal && <p role="alert">{refusal}</p>}
      <button type="button" disabled={open.isPending} onClick={submit}>
        {t.open}
      </button>
    </div>
  );
}
