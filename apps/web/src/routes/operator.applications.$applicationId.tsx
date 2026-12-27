import { createFileRoute } from '@tanstack/react-router';

import { ReviewPage } from '@/features/identity/operator/review-page';
import { BackLink } from '@/features/identity/shell/settings-shell';

function ReviewRoute() {
  const { applicationId } = Route.useParams();
  return (
    <>
      <BackLink to="/operator/applications" />
      <ReviewPage applicationId={applicationId} />
    </>
  );
}

export const Route = createFileRoute('/operator/applications/$applicationId')({
  component: ReviewRoute,
});
