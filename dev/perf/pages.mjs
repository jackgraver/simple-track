// Cold page loads through Caddy, throttled like the 2026-11-23 gym baseline: 390x844, slow 4G,
// 4x CPU, empty cache, signed in. See README.md.
import { createRequire } from 'node:module';
import { args, markdownTable, ORIGIN, printConditions, saveJSON, spread } from './lib.mjs';

const { chromium } = createRequire(new URL('../../frontend/package.json', import.meta.url))('playwright');

const SLOW_4G = { offline: false, latency: 150, downloadThroughput: (1.6e6 / 8), uploadThroughput: (750e3 / 8) };
const CPU_SLOWDOWN = 4;
const SETTLE_MS = 500;

const opts = args({ calls: { type: 'boolean', default: false }, 'save-data': { type: 'boolean', default: false } });

const browser = await chromium.launch({
  // perf.test is Caddy's random host port. Everything else (cover images) goes nowhere.
  args: [`--host-resolver-rules=MAP perf.test:443 127.0.0.1:${process.env.PERF_CADDY_PORT}, MAP * ~NOTFOUND, EXCLUDE 127.0.0.1`],
});
const contextOptions = {
  viewport: { width: 390, height: 844 }, deviceScaleFactor: 3, isMobile: true, hasTouch: true,
  ignoreHTTPSErrors: true, timezoneId: 'America/Edmonton', locale: 'en-CA',
};

const { storageState, mediaId } = await signIn();
const routes = pageRoutes(mediaId).filter((r) => r.includes(opts.only));
const results = Object.fromEntries(routes.map((r) => [r, []]));
printConditions();
await load(routes[0]); // discarded: warms the browser process, the pool and Postgres' cache
for (let run = 0; run < Number(opts.runs); run++) {
  for (const route of routes) results[route].push(await load(route));
}
await browser.close();

const column = (runs, key, digits) => spread(runs.map((r) => r[key]), digits);
console.log(markdownTable(
  ['Route (cold)', 'FCP ms', 'LCP ms', 'Settled ms', 'CLS', 'Long tasks ms', 'JS KB by LCP', 'JS KB total', 'API calls', 'API KB', 'DOM nodes', '/auth/me done ms', 'First data request ms'],
  routes.map((route) => {
    const r = results[route];
    return [route, column(r, 'fcp'), column(r, 'lcp'), column(r, 'settled'), column(r, 'cls', 3), column(r, 'longTasks'), column(r, 'jsKBByLCP'), column(r, 'jsKB'),
      column(r, 'apiCalls'), column(r, 'apiKB'), column(r, 'domNodes'), column(r, 'authDone'), column(r, 'firstData')];
  }),
));
if (opts.calls) {
  for (const route of routes) {
    console.log(`\n${route}`);
    for (const call of results[route][0].calls) console.log(`  ${call}`);
  }
}
saveJSON(opts.json, results);

async function signIn() {
  const context = await browser.newContext(contextOptions);
  const page = await context.newPage();
  await page.goto(`${ORIGIN}/auth/signin`);
  const mediaId = await page.evaluate(async () => {
    const login = await fetch('/api/auth/login', {
      method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ username: 'dev', password: 'dev' }),
    });
    if (!login.ok) throw new Error(`login failed: ${login.status}`);
    const { items } = await (await fetch('/api/media')).json();
    return items[0].ID;
  });
  // Cookies only: a real cold start has no localStorage to resume from.
  const storageState = { cookies: await context.cookies(), origins: [] };
  await context.close();
  return { storageState, mediaId };
}

function pageRoutes(mediaId) {
  return [
    '/home',
    '/diet', '/diet/log', '/diet/edit-planned', '/diet/saved-meals', '/diet/targets', '/diet/restaurants', '/grocery',
    '/media', '/media?view=all', '/media/rank', `/media/${mediaId}`,
    '/gym', '/gym/logging', '/gym/progression', '/gym/weight',
  ];
}

async function load(route) {
  const context = await browser.newContext({ ...contextOptions, storageState });
  const page = await context.newPage();
  const cdp = await context.newCDPSession(page);
  await cdp.send('Network.enable');
  await cdp.send('Network.emulateNetworkConditions', SLOW_4G);
  await cdp.send('Emulation.setCPUThrottlingRate', { rate: CPU_SLOWDOWN });

  const requests = new Map();
  let started;
  cdp.on('Network.requestWillBeSent', (e) => {
    started ??= e.timestamp;
    requests.set(e.requestId, { url: e.request.url, method: e.request.method, type: e.type, start: e.timestamp });
  });
  cdp.on('Network.loadingFinished', (e) => Object.assign(requests.get(e.requestId) ?? {}, { bytes: e.encodedDataLength, end: e.timestamp }));

  // The app skips its idle chunk preloads on Save-Data connections: an A/B for what they cost.
  if (opts['save-data']) await page.addInitScript(() => Object.defineProperty(navigator, 'connection', { value: { saveData: true } }));
  await page.addInitScript(() => {
    window.__perf = { lcp: 0, cls: 0, longTasks: 0 };
    const observe = (type, add) => new PerformanceObserver((list) => list.getEntries().forEach(add)).observe({ type, buffered: true });
    observe('largest-contentful-paint', (e) => { window.__perf.lcp = e.startTime; });
    observe('layout-shift', (e) => { if (!e.hadRecentInput) window.__perf.cls += e.value; });
    observe('longtask', (e) => { window.__perf.longTasks += e.duration; });
  });
  await page.goto(ORIGIN + route, { waitUntil: 'networkidle' });
  await page.waitForTimeout(SETTLE_MS);

  const landed = new URL(page.url()).pathname;
  if (landed !== new URL(route, ORIGIN).pathname) throw new Error(`${route} redirected to ${landed}`);
  const vitals = await page.evaluate(() => ({
    ...window.__perf,
    fcp: performance.getEntriesByName('first-contentful-paint')[0]?.startTime ?? NaN,
    domNodes: document.querySelectorAll('*').length,
  }));
  await context.close();

  const all = [...requests.values()].filter((r) => r.url.startsWith(ORIGIN));
  const ms = (t) => (t - started) * 1000;
  const kb = (rows) => rows.reduce((sum, r) => sum + (r.bytes ?? 0), 0) / 1024;
  const api = all.filter((r) => r.url.startsWith(`${ORIGIN}/api/`));
  const js = all.filter((r) => new URL(r.url).pathname.endsWith('.js'));
  const auth = api.find((r) => r.url.endsWith('/auth/me'));
  const data = api.filter((r) => r !== auth);
  return {
    ...vitals,
    settled: ms(Math.max(...all.map((r) => r.end ?? 0))),
    jsKBByLCP: kb(js.filter((r) => ms(r.end) <= vitals.lcp)), jsKB: kb(js), jsFiles: js.length,
    apiCalls: api.length, apiKB: kb(api),
    authDone: ms(auth.end),
    firstData: data.length ? ms(Math.min(...data.map((r) => r.start))) : NaN,
    calls: api.map((r) => `${ms(r.start).toFixed(0)}-${ms(r.end).toFixed(0)} ms  ${((r.bytes ?? 0) / 1024).toFixed(1)} KB  ${r.method} ${r.url.slice(ORIGIN.length + 4)}`),
    js: js.map((r) => ({ file: new URL(r.url).pathname.split('/').pop(), kb: (r.bytes ?? 0) / 1024, start: ms(r.start), end: ms(r.end) })),
  };
}
