import { defineConfig, devices } from '@playwright/test';

// e2e runs against the real stack: the core service must be up on :8080
// (mprocs or CI starts it) with SPILNO_DEV_SIGN_IN=true, SPILNO_HOSTED=true and SPILNO_OPERATOR_EMAIL; Playwright starts the
// web dev server itself. E2E_WEB_PORT and CORE_API_URL move the web port and the API address.
// E2E_OWNER_DATABASE_URL is the owner connection of the e2e database, for the seed in e2e/seed. On a moved web
// port the API needs SPILNO_WEB_ORIGIN set to the same address: the sign-in and the storage consent return to it.
const webPort = process.env.E2E_WEB_PORT ?? '5180';
const webUrl = `http://localhost:${webPort}`;
// One API serves one mode. E2E_SELF_HOSTED=1: an API without SPILNO_HOSTED runs self-hosted.spec.ts alone.
const selfHosted = process.env.E2E_SELF_HOSTED === '1';

export default defineConfig({
  testDir: './e2e',
  ...(selfHosted ? { testMatch: 'self-hosted.spec.ts' } : { testIgnore: 'self-hosted.spec.ts' }),
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  reporter: process.env.CI ? 'github' : 'list',
  use: {
    baseURL: webUrl,
    trace: 'on-first-retry',
  },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
  webServer: {
    command: `pnpm dev --port ${webPort}`,
    url: webUrl,
    // The оператор's contact address shown to an applicant (AC-05); CORE_API_URL is read by vite's proxy.
    env: { VITE_OPERATOR_CONTACT_EMAIL: process.env.E2E_OPERATOR_EMAIL ?? 'operator@example.test' },
    reuseExistingServer: !process.env.CI,
  },
});
