import { type QueryClient } from '@tanstack/react-query';
import { createRootRouteWithContext, Outlet } from '@tanstack/react-router';

import { SiteHeader } from '@/features/identity/shell/site-header';

export const Route = createRootRouteWithContext<{ queryClient: QueryClient }>()({
  component: () => (
    <>
      <SiteHeader />
      <Outlet />
    </>
  ),
});
