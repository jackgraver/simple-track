import http from 'k6/http';
import { fail } from 'k6';
import { Counter } from 'k6/metrics';

export const BASE_URL = (__ENV.BASE_URL || 'https://localhost:8443/api').replace(/\/$/, '');

export const READS = [
  { path: '/auth/me', weight: 10 },
  { path: '/diet/logs/today', weight: 8 },
  { path: '/workout/logs/activity', weight: 6 },
  { path: '/workout/logs/previous', weight: 4 },
  { path: '/workout/programs', weight: 3 },
  { path: '/workout/plans/all', weight: 3 },
  { path: '/workout/exercises/all', weight: 3 },
  { path: '/tracking/weight', weight: 4 },
  { path: '/tracking/steps', weight: 4 },
  { path: '/tracking/water', weight: 4 },
  { path: '/tracking/profile', weight: 2 },
  { path: '/media', weight: 3 },
  { path: '/media/stats', weight: 2 },
  { path: '/money/accounts', weight: 2 },
  { path: '/diet/meals/meal/all', weight: 1 },
];

const upstreamRequests = new Counter('upstream_requests');

// Every upstream the run expects, so the end-of-test summary lists each one's count.
export function upstreamThresholds() {
  const names = (__ENV.UPSTREAMS ?? 'backend-1,backend-2').split(',').filter(Boolean);
  return Object.fromEntries(names.map((n) => [`upstream_requests{upstream:${n}}`, ['count>=0']]));
}

export function login() {
  const body = JSON.stringify({ username: __ENV.USERNAME || 'dev', password: __ENV.PASSWORD || 'dev' });
  const res = http.post(`${BASE_URL}/auth/login`, body, {
    headers: { 'Content-Type': 'application/json' },
    tags: { name: '/auth/login' },
  });
  const token = res.cookies.auth_token && res.cookies.auth_token[0].value;
  if (res.status !== 200 || !token) fail(`login failed: ${res.status} ${res.body}`);
  const me = get({ token }, '/auth/me').json();
  return { token, profileColor: me.user.profile_color };
}

export function request(session, method, path, body) {
  const params = { headers: { Cookie: `auth_token=${session.token}` }, tags: { name: path } };
  if (body !== undefined) params.headers['Content-Type'] = 'application/json';
  const res = http.request(method, BASE_URL + path, body === undefined ? null : JSON.stringify(body), params);
  const upstream = (res.headers['X-Upstream'] || 'direct').replace(/:\d+$/, '');
  upstreamRequests.add(1, { upstream });
  return res;
}

export const get = (session, path) => request(session, 'GET', path);

// A real write in the request transaction that leaves the data as it was. PATCH is not
// idempotent to Caddy, so a failed one is never retried on the other node.
export const touchProfile = (session) => request(session, 'PATCH', '/auth/me', { profile_color: session.profileColor });

export function pickRead() {
  const total = READS.reduce((sum, r) => sum + r.weight, 0);
  let n = Math.random() * total;
  for (const r of READS) {
    n -= r.weight;
    if (n < 0) return r.path;
  }
  return READS[0].path;
}

export function mixedRequest(session, writeShare) {
  return Math.random() < writeShare ? touchProfile(session) : get(session, pickRead());
}
