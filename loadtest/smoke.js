import { check } from 'k6';
import { login, get, touchProfile, READS } from './lib/api.js';

export const options = {
  vus: 1,
  iterations: 1,
  insecureSkipTLSVerify: true,
  thresholds: { checks: ['rate==1'] },
};

export const setup = login;

export default function (session) {
  for (const { path } of READS) {
    check(get(session, path), { [`GET ${path} 200`]: (r) => r.status === 200 });
  }
  check(touchProfile(session), { 'PATCH /auth/me 200': (r) => r.status === 200 });
}
