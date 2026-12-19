import { login, mixedRequest, upstreamThresholds } from './lib/api.js';

export const options = {
  insecureSkipTLSVerify: true,
  scenarios: {
    breakpoint: {
      executor: 'ramping-arrival-rate',
      startRate: 10,
      timeUnit: '1s',
      preAllocatedVUs: 50,
      maxVUs: Number(__ENV.MAX_VUS || 1000),
      stages: [{ target: Number(__ENV.MAX_RATE || 3000), duration: __ENV.DURATION || '3m' }],
    },
  },
  thresholds: {
    http_req_failed: [{ threshold: 'rate<0.01', abortOnFail: true, delayAbortEval: '5s' }],
    http_req_duration: [{ threshold: 'p(95)<500', abortOnFail: true, delayAbortEval: '5s' }],
    ...upstreamThresholds(),
  },
};

export const setup = login;

export default function (session) {
  mixedRequest(session, Number(__ENV.WRITE_SHARE || 0.05));
}
