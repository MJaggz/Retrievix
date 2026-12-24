import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  scenarios: {
    search: {
      executor: 'constant-arrival-rate',
      rate: Number(__ENV.K6_RATE || 10),
      timeUnit: '1s',
      duration: __ENV.K6_DURATION || '30s',
      preAllocatedVUs: Number(__ENV.K6_VUS || 4),
      maxVUs: Number(__ENV.K6_MAX_VUS || 20),
    },
  },
  thresholds: {
    http_req_failed: ['rate<0.01'],
    http_req_duration: ['p(95)<500', 'p(99)<1000'],
  },
};

export default function () {
  const base = __ENV.BASE_URL || 'http://127.0.0.1:8080';
  const response = http.get(`${base}/api/v1/search?q=${encodeURIComponent(__ENV.K6_QUERY || 'retrievix search')}&per_page=10`);
  check(response, { 'search is successful': (r) => r.status === 200 });
  sleep(0.01);
}
