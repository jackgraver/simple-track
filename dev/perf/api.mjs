// Per-route server latency, one request at a time, straight to the backend. Latency, query count
// and size come from the server's own access log (backend/cmd/server/requestlog.go), matched by
// request ID, so the client and the network aren't in the numbers. See README.md.
import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { args, markdownTable, median, ORIGIN, percentile, printConditions, saveJSON, spread } from './lib.mjs';

const WARMUP = 5;
const opts = args({ requests: { type: 'string', default: '100' } });
const base = `http://127.0.0.1:${process.env.PERF_BACKEND_PORT}`;

const day = (offset) => new Date(Date.now() + offset * 86_400_000).toLocaleDateString('en-CA', { timeZone: 'America/Edmonton' });
const today = day(0);
const month = today.slice(0, 7);
const week = Array.from({ length: 7 }, (_, i) => `date=${day(-i)}`).join('&');

const cookie = await login();
const { items } = await (await call('GET', '/media')).json();
const { exercises } = await (await call('GET', '/workout/exercises/all?limit=1')).json();
const { presets } = await (await call('GET', '/tracking/water/presets')).json();

// What the pages request (perf:pages --calls lists it), finance left out.
const reads = [
  '/auth/me',
  '/sharing/grants',
  '/sharing/people',
  '/progress/weeks/current',
  '/progress/phases',
  '/progress/goals',
  `/progress/changes?from=${day(-179)}&to=${today}`,
  `/diet/logs/today?date=${today}`,
  `/diet/logs/days?${week}`,
  `/diet/logs/month-planned-summary?month=${month}`,
  '/diet/plans/plan/all',
  '/diet/meals/food/all?limit=50',
  '/diet/meals/food/all?limit=50&q=sam',
  '/diet/meals/saved-meal/all',
  '/diet/restaurants',
  '/tracking/grocery/items',
  '/tracking/grocery/suggestions',
  `/tracking/water?date=${today}`,
  '/tracking/water/presets',
  '/tracking/weight',
  '/tracking/steps',
  '/tracking/profile',
  '/workout/programs',
  '/workout/plans/all',
  `/workout/plans/1/sessions?date=${today}`,
  `/workout/schedule?from=${day(-1)}&to=${day(19)}`,
  `/workout/logs/previous?date=${today}`,
  '/workout/logs/activity?mode=rolling&weeks=52',
  `/workout/logs/timing?days=90&plan_ids=1&before=${today}`,
  '/workout/exercises/all?limit=20',
  `/workout/exercises/progression/${exercises[0].ID}`,
  '/media/stats',
  '/media?status=in_progress&sort=updated',
  '/media?status=planned&sort=priority',
  '/media?status=completed&sort=finished',
  '/media?q=sample',
  `/media/${items[0].ID}`,
  '/media/ranking?type=movie',
  '/media/comparisons?type=movie',
  // Not called by the frontend; kept because they return the most.
  '/diet/meals/meal/all',
  `/diet/logs/month?month=${day(-60).slice(0, 7)}`,
].map((path) => ({ name: path.replaceAll(/\d{4}-\d\d(-\d\d)?/g, '…').replace(/(date=…&){2,}date=…/, 'date=… x7'), run: async () => [await call('GET', path)] }));

// Each write is undone by the next request, so runs start from the same data.
const writes = [
  {
    name: 'log and delete a set',
    run: async () => {
      const id = randomUUID();
      const body = { client_id: id, date: today, exercise_id: 1, reps: 8, weight: 135, weight_setup: '' };
      return [await call('POST', '/workout/sets', body), await call('DELETE', `/workout/sets/${id}`)];
    },
  },
  {
    name: 'log and delete water',
    run: async () => {
      const id = randomUUID();
      const body = { client_id: id, date: today, amount_oz: 8, preset_id: presets[0].ID };
      return [await call('POST', '/tracking/water', body), await call('DELETE', `/tracking/water/${id}`)];
    },
  },
];

const targets = [...reads, ...writes].filter((t) => t.name.includes(opts.only));
printConditions();
for (const t of targets) for (let i = 0; i < WARMUP; i++) await t.run();

const requestIDs = []; // [run][target name] -> ids, in rounds over every route so noise spreads evenly
const since = new Date().toISOString();
for (let run = 0; run < Number(opts.runs); run++) {
  const ids = new Map();
  for (let i = 0; i < Number(opts.requests); i++) {
    for (const t of targets) {
      for (const res of await t.run()) {
        await res.arrayBuffer().catch(() => {});
        const label = res.label === 'GET' ? t.name : `${res.label} ${new URL(res.url).pathname.replace(/[0-9a-f-]{36}$/, ':id')}`;
        if (!ids.has(label)) ids.set(label, []);
        ids.get(label).push(res.headers.get('x-request-id'));
      }
    }
  }
  requestIDs.push(ids);
}

const logged = accessLog(since);
const results = [...requestIDs[0].keys()].map((name) => {
  const runs = requestIDs.map((ids) => ids.get(name).map((id) => logged.get(id)));
  const all = runs.flat();
  return {
    name,
    p50: runs.map((r) => percentile(r.map((e) => e.latency_ms), 50)),
    p95: runs.map((r) => percentile(r.map((e) => e.latency_ms), 95)),
    queries: median(all.map((e) => e.db_queries)),
    repeated: Math.max(0, ...(all[0].db_repeated ?? []).map((r) => r.count)),
    kb: median(all.map((e) => e.bytes)) / 1024,
  };
}).sort((a, b) => median(b.p95) - median(a.p95));

console.log(markdownTable(
  ['Route', 'p50 ms', 'p95 ms', 'queries', 'most repeated', 'KB uncompressed'],
  results.map((r) => [`\`${r.name}\``, spread(r.p50, 2), spread(r.p95, 2), r.queries, r.repeated ? `${r.repeated}x` : '', r.kb.toFixed(1)]),
));
saveJSON(opts.json, results);

async function login() {
  const res = await fetch(`${base}/auth/login`, {
    method: 'POST', headers: { 'Content-Type': 'application/json', Origin: ORIGIN }, body: JSON.stringify({ username: 'dev', password: 'dev' }),
  });
  if (!res.ok) throw new Error(`login failed: ${res.status} ${await res.text()}`);
  return res.headers.getSetCookie()[0].split(';')[0];
}

async function call(method, path, body) {
  const res = await fetch(base + path, {
    method, headers: { Cookie: cookie, Origin: ORIGIN, ...(body && { 'Content-Type': 'application/json' }) }, body: body && JSON.stringify(body),
  });
  if (!res.ok) throw new Error(`${method} ${path}: ${res.status} ${await res.text()}`);
  return Object.assign(res, { label: method });
}

function accessLog(from) {
  const files = process.env.PERF_COMPOSE_FILE.split(':');
  const logs = ['compose', ...files.flatMap((f) => ['-f', f]), 'logs', '--no-log-prefix', '--since', from, 'backend'];
  const lines = execFileSync('docker', logs, { encoding: 'utf8', maxBuffer: 2 ** 30 }).split('\n');
  const byID = new Map();
  for (const line of lines) {
    if (!line.includes('"http.request"')) continue;
    const entry = JSON.parse(line);
    byID.set(entry.request_id, entry);
  }
  return byID;
}
