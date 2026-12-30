import { login, mixedRequest, upstreamThresholds } from './lib/api.js';

export const options = {
  insecureSkipTLSVerify: true,
  scenarios: {
    steady: {
      executor: 'constant-arrival-rate',
      rate: Number(__ENV.RATE || 200),
      timeUnit: '1s',
      duration: __ENV.DURATION || '75s',
      preAllocatedVUs: 50,
      maxVUs: Number(__ENV.MAX_VUS || 500),
    },
  },
  thresholds: {
    http_req_failed: ['rate==0'],
    http_req_duration: ['p(99.9)<250'],
    dropped_iterations: ['count==0'],
    ...upstreamThresholds(),
  },
};

export const setup = login;

export default function (session) {
  mixedRequest(session, Number(__ENV.WRITE_SHARE || 0.3));
}
