import fs from 'node:fs';
import path from 'node:path';
import { test as base, expect, request as pwRequest, type BrowserContext, type Page } from '@playwright/test';
import { Client } from 'pg';
import { startUpstream, type Upstream } from '../infra/upstream';
import { startBackend, type Backend } from '../infra/backend';
import { BACKEND_COOKIE } from '../infra/frontdoor';
import { workerDb } from '../infra/paths';
import { mapStack } from '../infra/sourcemap';
import { appPgUrl, changedRows, cloneTemplate, dropDatabase, dumpData, maxIds, pgUrl, tablesWithId, type TableInfo } from '../infra/postgres';
import { Api } from './api';
import { E2E } from './e2e';
import { Users } from './users';

export type { User } from './users';

export { expect };

/**
 * The suite's default "now": a Thursday at noon in America/Toronto (EST, UTC-5 in January).
 * Mirrors seed.Epoch() in backend/internal/e2e/seed.
 */
export const E2E_EPOCH = new Date('2026-01-15T12:00:00-05:00');

/** The backend's auth cookie; the e2e backend accepts the DEV_AUTH_TOKEN bypass value in it. */
const AUTH_COOKIE = 'auth_token';

interface WorkerStack {
  db: string;
  dbUrl: string;
  backend: Backend;
  upstream: Upstream;
  /** The fixtures' own connection to this worker's DB (change tracking for failure reports). */
  sql: Client;
  tables: TableInfo[];
}

interface Options {
  /** Console errors / page errors to tolerate in this test (README principle 10). */
  allowedErrors: RegExp[];
  /** "Now" for both the server and the browser. `null` = real time, no fake browser clock. */
  now: Date | null;
  /** Set the auth cookie (false for tests of the login UI). */
  authenticated: boolean;
  /** Data on top of the base seed: 'large' = two years of history and odd values (~0.5s per test). */
  seed: 'base' | 'large';
}

interface Fixtures {
  /** Control the backend: faults, holds, clock (backend/internal/e2e). */
  e2e: E2E;
  /** Fake third-party lookup APIs (AniList...) this worker's backend talks to. */
  upstream: Upstream;
  /** Arrange helpers over the real API, authenticated. */
  api: Api;
  /** Direct Postgres access to this worker's DB. Narrow use only: see README principle 7. */
  db: Client;
  /** More signed-in accounts, each with its own api and page: `await users.create('bob')`. */
  users: Users;
  _isolate: void;
  _conventions: void;
}

const PG_PORT = () => Number(process.env.E2E_PG_PORT);
const authCookieHeader = () => `${AUTH_COOKIE}=${process.env.E2E_AUTH_TOKEN}`;

export const test = base.extend<Fixtures & Options, { stack: WorkerStack }>({
  allowedErrors: [[], { option: true }],
  now: [E2E_EPOCH, { option: true }],
  authenticated: [true, { option: true }],
  seed: ['base', { option: true }],

  baseURL: async ({}, use) => use(process.env.E2E_BASE_URL),

  _conventions: [
    async ({ authenticated }, use, testInfo) => {
      const module = path.relative(testInfo.project.testDir, testInfo.file).split(path.sep)[0];
      if (!testInfo.tags.includes(`@${module}`)) {
        throw new Error(`Tag this test @${module}, after its folder tests/${module}/ (e2e/README.md "Adding a test").`);
      }
      if (!authenticated && module !== 'auth') {
        throw new Error('authenticated: false is for tests/auth/ only; other tests use the bypass cookie (README principle 4).');
      }
      await use();
    },
    { auto: true },
  ],

  // One database + backend per worker, cloned from the template.
  stack: [
    async ({}, use, workerInfo) => {
      const db = workerDb(workerInfo.parallelIndex);
      await cloneTemplate(PG_PORT(), db);
      const dbUrl = pgUrl(PG_PORT(), db);
      const upstream = await startUpstream();
      const backend = await startBackend(`w${workerInfo.parallelIndex}`, appPgUrl(PG_PORT(), db), dbUrl, {
        LOOKUP_ANILIST_URL: `${upstream.url}/anilist`,
        LOOKUP_OPENLIBRARY_URL: `${upstream.url}/openlibrary`,
        LOOKUP_ITUNES_URL: `${upstream.url}/itunes`,
      });
      const sql = new Client({ connectionString: dbUrl });
      try {
        await sql.connect();
        const tables = await tablesWithId(sql);
        await use({ db, dbUrl, backend, upstream, sql, tables });
      } finally {
        await sql.end().catch(() => {});
        await backend.stop();
        await upstream.stop();
      }
      if (process.env.E2E_KEEP !== '1') await dropDatabase(PG_PORT(), db);
    },
    { scope: 'worker', timeout: 60_000 },
  ],

  e2e: async ({ stack }, use) => {
    const ctx = await pwRequest.newContext();
    await use(new E2E(ctx, stack.backend.url));
    await ctx.dispose();
  },

  upstream: async ({ stack }, use) => use(stack.upstream),

  api: async ({ stack }, use) => {
    const ctx = await pwRequest.newContext({ extraHTTPHeaders: { cookie: authCookieHeader() } });
    await use(new Api(ctx, stack.backend.url));
    await ctx.dispose();
  },

  db: async ({ stack }, use) => {
    const client = new Client({ connectionString: stack.dbUrl });
    await client.connect();
    await use(client);
    await client.end();
  },

  // Before each test: fresh seed data and a fixed clock. After: fail on leftover faults/holds,
  // and on failure attach the backend log slice and a data dump (README "Reading a failure").
  _isolate: [
    async ({ stack, e2e, now, seed }, use, testInfo) => {
      await e2e.reset();
      stack.upstream.reset();
      if (seed !== 'base') await e2e.seedProfile(seed);
      if (now) await e2e.setClock(now);
      const logStart = fs.statSync(stack.backend.logFile).size;
      const idsAtStart = await maxIds(stack.sql, stack.tables);

      await use();

      if (testInfo.status === 'passed') {
        const leftovers = await e2e.leftovers();
        if (leftovers.length) throw new Error(`e2e leftovers:\n  ${leftovers.join('\n  ')}`);
      }
      if (testInfo.status !== testInfo.expectedStatus) {
        // Written next to trace.zip in test-results/<test>/, and linked from the HTML report.
        const logPath = testInfo.outputPath('backend.log');
        fs.writeFileSync(logPath, fs.readFileSync(stack.backend.logFile).subarray(logStart));
        await testInfo.attach('backend.log', { path: logPath, contentType: 'text/plain' });
        const dumpPath = testInfo.outputPath('db.sql');
        fs.writeFileSync(dumpPath, await dumpData(stack.db).catch((e) => `pg_dump failed: ${e}`));
        await testInfo.attach('db.sql', { path: dumpPath, contentType: 'text/plain' });
        // Rows this test created, updated or deleted: the part of db.sql that usually matters.
        const changesPath = testInfo.outputPath('db-changes.txt');
        fs.writeFileSync(
          changesPath,
          await changedRows(stack.sql, stack.tables, idsAtStart).catch((e) => `change query failed: ${e}`),
        );
        await testInfo.attach('db-changes.txt', { path: changesPath, contentType: 'text/plain' });
      }
    },
    { auto: true },
  ],

  context: async ({ context, stack, baseURL, authenticated, _isolate }, use) => {
    void _isolate; // ordering: the DB is reset before the browser exists
    await prepareContext(context, stack, baseURL!, authenticated ? process.env.E2E_AUTH_TOKEN! : null);
    await use(context);
  },

  page: async ({ page, now, allowedErrors, e2e }, use) => {
    if (now) await page.clock.install({ time: now });
    const problems = watchConsole(page);
    await use(page);
    failOnBrowserErrors(problems, allowedErrors, e2e);
  },

  users: async (
    {
      browser, api, stack, baseURL, now, allowedErrors, e2e, _isolate,
      contextOptions, viewport, isMobile, hasTouch, deviceScaleFactor, userAgent, locale, timezoneId, serviceWorkers,
    },
    use,
  ) => {
    void _isolate;
    const watched: string[][] = [];
    const users = new Users(
      api,
      stack.backend.url,
      browser,
      // The project's device and context options, as the `page` fixture's context gets them.
      { ...contextOptions, viewport, isMobile, hasTouch, deviceScaleFactor, userAgent, locale, timezoneId, serviceWorkers, baseURL },
      (context, token) => prepareContext(context, stack, baseURL!, token),
      async (page) => {
        if (now) await page.clock.install({ time: now });
        watched.push(watchConsole(page));
      },
    );
    await use(users);
    await users.dispose();
    failOnBrowserErrors(watched.flat(), allowedErrors, e2e);
  },
});

/** Built files (hashed names, so they never change) already fetched by this worker: ~80 requests per test. */
const builtFiles = new Map<string, { status: number; headers: Record<string, string>; body: Buffer }>();

/**
 * Every context goes through the front door to this worker's backend, signed in with `authToken`
 * (the dev bypass value or a real session), and is hermetic.
 */
async function prepareContext(context: BrowserContext, stack: WorkerStack, baseURL: string, authToken: string | null) {
  const cookies = [{ name: BACKEND_COOKIE, value: String(stack.backend.port), url: baseURL }];
  if (authToken) cookies.push({ name: AUTH_COOKIE, value: authToken, url: baseURL });
  await context.addCookies(cookies);

  // The app skips preloading other pages' code on Save-Data connections (preloadChunks.ts, unit
  // tested). Without this every page load fetches ~100 chunks the test never uses.
  await context.addInitScript(() =>
    Object.defineProperty(navigator, 'connection', { value: { saveData: true }, configurable: true }),
  );

  // Hermetic: nothing leaves the front door. External stylesheets/fonts get an empty 200 so the
  // page doesn't log load errors for them.
  await context.route(
    (url) => !url.href.startsWith(baseURL) && url.protocol.startsWith('http'),
    (route) =>
      route.request().resourceType() === 'stylesheet'
        ? route.fulfill({ status: 200, contentType: 'text/css', body: '' })
        : route.abort('blockedbyclient'),
  );

  // Chrome cancels in-flight requests with ERR_NETWORK_CHANGED when any host interface changes
  // (docker starting elsewhere), which blanks the page if a JS chunk is hit. Node isn't affected.
  // /api stays on Chrome so the network-failure tests still see real failures.
  await context.route(
    (url) => url.href.startsWith(baseURL) && !url.pathname.startsWith('/api/'),
    async (route) => {
      if (route.request().method() !== 'GET') return route.fallback();
      try {
        const { pathname } = new URL(route.request().url());
        const cached = builtFiles.get(pathname);
        if (cached) return await route.fulfill(cached);
        const res = await route.fetch();
        if (pathname.startsWith('/assets/') && res.ok()) {
          builtFiles.set(pathname, { status: res.status(), headers: res.headers(), body: await res.body() });
        }
        return await route.fulfill({ response: res });
      } catch {
        return route.fallback();
      }
    },
  );
}

function failOnBrowserErrors(problems: string[], allowedErrors: RegExp[], e2e: E2E) {
  const unexpected = problems.filter(
    (p) =>
      !allowedErrors.some((re) => re.test(p)) &&
      !(e2e.expectServerErrors && /\b5\d\d\b/.test(p)) &&
      !(e2e.expectNetworkErrors && /net::ERR_|Network Error|Failed to fetch/i.test(p)),
  );
  if (unexpected.length && test.info().status === 'passed') {
    throw new Error(
      `Unexpected browser errors (allow with test.use({ allowedErrors: [/.../] })):\n  ${unexpected.map(readableStack).join('\n  ')}`,
    );
  }
}

/** Console errors, uncaught page errors and 5xx responses seen by the page. */
function watchConsole(page: Page): string[] {
  const out: string[] = [];
  page.on('console', (m) => {
    if (m.type() === 'error') out.push(`console.error: ${m.text()}`);
  });
  page.on('pageerror', (e) => out.push(`pageerror: ${e.message}`));
  page.on('response', (r) => {
    if (r.status() >= 500) out.push(`HTTP ${r.status()} ${r.request().method()} ${r.url()}`);
  });
  return out;
}

/**
 * Wait until the opened page has its data: the route is resolved, no query is loading (retries
 * included, so a 5xx is seen) and the result is rendered. Faster than `networkidle`, which adds
 * 500ms of silence. Call it once the app is on screen.
 */
export async function pageSettled(page: Page) {
  await page.evaluate(async () => {
    type App = {
      config: { globalProperties: { $router: { isReady(): Promise<void> } } };
      _context: { provides: { VUE_QUERY_CLIENT: { isFetching(): number } } };
    };
    const app = (document.querySelector('#app') as unknown as { __vue_app__: App }).__vue_app__;
    const queries = app._context.provides.VUE_QUERY_CLIENT;
    const frame = () => new Promise(requestAnimationFrame);
    await app.config.globalProperties.$router.isReady();
    await document.fonts.ready;
    // Several idle frames in a row: a finished query can start the next one when it renders.
    for (let idle = 0; idle < 3; ) {
      await frame();
      idle = queries.isFetching() ? 0 : idle + 1;
    }
  });
}

/** Tries a query makes before its error shows (shouldRetryQuery in frontend/src/api/queryClient.ts). */
export const QUERY_ATTEMPTS = 3;

/**
 * Count failed GETs to `path` and skip the retry backoff after each one, until every automatic
 * attempt failed. Arm the fault with `times: QUERY_ATTEMPTS`, so the page's Retry then succeeds.
 */
export async function failAllAttempts(page: Page, path: RegExp, open: () => Promise<unknown>) {
  let failures = 0;
  page.on('response', (r) => {
    if (r.request().method() === 'GET' && path.test(new URL(r.url()).pathname) && r.status() === 500) failures++;
  });
  await open();
  for (let i = 1; i <= QUERY_ATTEMPTS; i++) {
    // At least: on a busy machine a retry can run on real time before the poll looks.
    await expect.poll(() => failures).toBeGreaterThanOrEqual(i);
    if (i < QUERY_ATTEMPTS) await page.clock.runFor(5_000);
  }
}

/**
 * Resolves when the page gets a successful response for `route` ("POST /tracking/grocery/items",
 * backend path, same syntax as e2e.hold; ":param" segments match anything). Start it before the
 * action, await it before a reload: an optimistic row is on screen before its request is even sent,
 * so reloading right after it appears can cancel the write.
 */
export function waitForApi(page: Page, route: string) {
  const [method, path] = route.trim().split(/\s+/);
  const re = new RegExp(`/api${path.replace(/:[^/]+/g, '[^/]+')}(\\?|$)`);
  return page.waitForResponse(
    (r) => r.request().method() === method.toUpperCase() && re.test(new URL(r.url()).pathname + '?') && r.ok(),
  );
}

/**
 * Skip past feedback that blocks the next click: a toast over the button (3-6s) or a Save button that
 * still reads "Saved" (2s). Assert the feedback first. Without this the click waits in real time.
 */
export const feedbackGone = (page: Page): Promise<void> => page.clock.runFor(7_000);

/**
 * What the app read out to screen readers (frontend `announce`), e.g. a save confirmed in place. The
 * text clears after 3s. Assert the visible confirmation too, where there is one.
 */
export const expectAnnounced = (page: Page, text: string | RegExp): Promise<void> =>
  expect(page.locator('[data-announcer]')).toHaveText(text);

/** Entries stored in the app's durable outbox (frontend/src/api/outbox.ts). */
export function outboxCount(page: Page): Promise<number> {
  return page.evaluate(async () => {
    // Opening without a version would create the database without its store; wait for the app's own open.
    if (!(await indexedDB.databases()).some((d) => d.name === 'st-outbox')) return 0;
    return new Promise<number>((resolve, reject) => {
      const open = indexedDB.open('st-outbox');
      open.onerror = () => reject(open.error);
      open.onsuccess = () => {
        const count = open.result.transaction('entries').objectStore('entries').count();
        count.onsuccess = () => resolve(count.result);
        count.onerror = () => reject(count.error);
      };
    });
  });
}

/** Like waitForApi, for `n` successful responses (several writes fired by one click). */
export function waitForApiCount(page: Page, route: string, n: number): Promise<void> {
  const [method, path] = route.trim().split(/\s+/);
  const re = new RegExp(`/api${path.replace(/:[^/]+/g, '[^/]+')}(\\?|$)`);
  return new Promise((resolve) => {
    let seen = 0;
    const onResponse = (r: import('@playwright/test').Response) => {
      if (r.request().method() !== method.toUpperCase() || !re.test(new URL(r.url()).pathname + '?') || !r.ok()) return;
      if (++seen < n) return;
      page.off('response', onResponse);
      resolve();
    };
    page.on('response', onResponse);
  });
}

/**
 * Restart a page whose writes a `page.route(routeUrl, ...)` holds unanswered (a killed PWA), with
 * that route lifted, and resolve with `expectReplay`, started before the restarted page loads.
 * `page.unroute` alone releases the held requests from the old page, which then race the reload.
 */
export async function restartReachable<T>(page: Page, routeUrl: string, expectReplay: () => Promise<T>): Promise<T> {
  const url = page.url();
  await page.goto('about:blank');
  await page.unroute(routeUrl);
  const replayed = expectReplay();
  await page.goto(url);
  return replayed;
}

/** Source-mapped stack with app frames (frontend/src) kept and library frames cut to a couple. */
function readableStack(problem: string): string {
  const [head, ...frames] = mapStack(problem).split('\n');
  const app = frames.filter((f) => f.includes('frontend/src/'));
  const kept = app.length ? app.slice(0, 6) : frames.slice(0, 3);
  const cut = frames.length - kept.length;
  return [head, ...kept, ...(cut > 0 ? [`    … ${cut} library frame${cut === 1 ? '' : 's'}`] : [])].join('\n');
}
