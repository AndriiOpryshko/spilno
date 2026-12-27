import { createFileRoute } from '@tanstack/react-router';

import { ApplicationDetail } from '@/features/identity/applications/application-detail';
import { BackLink } from '@/features/identity/shell/settings-shell';

function DetailRoute() {
  const { applicationId } = Route.useParams();
  return (
    <>
      <BackLink to="/applications" />
      <ApplicationDetail applicationId={applicationId} />
    </>
  );
}

export const Route = createFileRoute('/applications/$applicationId')({
  component: DetailRoute,
});
