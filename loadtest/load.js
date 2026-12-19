import { login, mixedRequest, upstreamThresholds } from './lib/api.js';

const rate = Number(__ENV.RATE || 50);

export const options = {
  insecureSkipTLSVerify: true,
  scenarios: {
    load: {
      executor: 'ramping-arrival-rate',
      startRate: 0,
      timeUnit: '1s',
      preAllocatedVUs: 20,
      maxVUs: Number(__ENV.MAX_VUS || 200),
      stages: [
        { target: rate, duration: __ENV.RAMP || '30s' },
        { target: rate, duration: __ENV.HOLD || '1m' },
        { target: 0, duration: '10s' },
      ],
    },
  },
  thresholds: {
    http_req_failed: ['rate<0.01'],
    http_req_duration: ['p(95)<300', 'p(99)<1000'],
    dropped_iterations: ['count==0'],
    ...upstreamThresholds(),
  },
};

export const setup = login;

export default function (session) {
  mixedRequest(session, Number(__ENV.WRITE_SHARE || 0.05));
}
