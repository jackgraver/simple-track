import { defineConfig, devices } from '@playwright/test';
import { TZ } from './infra/paths';

const CI = !!process.env.CI;

/** Folders whose tests don't depend on layout: desktop only (README "Desktop, mobile or both"). */
const DESKTOP_ONLY = /\/tests\/(examples|finances|optimistic|scale|search)\//;

/** Gym and diet specs whose pages work the same on desktop: phone only, where they're used most. */
const MOBILE_ONLY = [
<<<<<<< HEAD
<<<<<<< HEAD
  /\/tests\/gym\/(?!(logging|plans)\.spec)/,
=======
  /\/tests\/gym\/(?!(home|plans)\.spec)/,
>>>>>>> origin/test/e2e-gym-logging-199
  /\/tests\/diet\/(logmeal-edit|logmeal-saved-foods|quick-log|saved-meals|water-presets)\.spec/,
=======
  /\/tests\/gym\/(?!(home|logging|plans)\.spec)/,
  /\/tests\/diet\/(fat-breakdown|home-edit|home-logging|logmeal-edit|logmeal-saved-foods|quick-log|restaurants|saved-meals|water-presets)\.spec/,
>>>>>>> origin/test/e2e-diet-199
];

export default defineConfig({
  testDir: './tests',
  globalSetup: './global-setup.ts',
  fullyParallel: true,
  forbidOnly: CI,
  workers: Number(process.env.E2E_WORKERS) || (CI ? 2 : 6),
  retries: CI ? 1 : 0,
  failOnFlakyTests: CI,
  timeout: 30_000,
  expect: { timeout: 5_000 },
  // Desktop and mobile render different structure, so snapshots are per project.
  snapshotPathTemplate: '{testDir}/{testFilePath}-snapshots/{arg}-{projectName}{ext}',
  reporter: [
    [CI ? 'dot' : 'list'],
    ['html', { open: 'never' }],
    ['./infra/summary-reporter.ts'],
    ...(CI ? [['json', { outputFile: 'test-results/results.json' }] as const] : []),
  ],
  use: {
    // baseURL is set per worker by the fixtures (the front door starts in global setup).
    timezoneId: TZ,
    locale: 'en-CA',
    serviceWorkers: 'block',
    contextOptions: { reducedMotion: 'reduce' },
    // Every test records and a pass throws it away, so leave out the costly extras (filmstrip, sources).
    trace: { mode: 'retain-on-failure', screenshots: false, snapshots: true, sources: false },
    screenshot: 'only-on-failure',
  },
  projects: [
    { name: 'desktop', use: { ...devices['Desktop Chrome'] }, testIgnore: MOBILE_ONLY, grepInvert: /@phone-only/ },
    { name: 'mobile', use: { ...devices['Pixel 7'] }, testIgnore: DESKTOP_ONLY, grepInvert: /@desktop-only/ },
  ],
});
