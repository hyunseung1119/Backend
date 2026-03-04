// k6 Smoke Test: 기본 API 동작 확인
//
// 실행: k6 run smoke.js

import http from 'k6/http';
import { check } from 'k6';

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

export const options = {
  vus: 3,
  duration: '1m',
  thresholds: {
    http_req_duration: ['p(95)<500'],
    http_req_failed: ['rate<0.01'],
  },
};

export default function () {
  // Health check
  const health = http.get(`${BASE_URL}/health`);
  check(health, {
    'health: status 200': (r) => r.status === 200,
  });

  // 이벤트 목록
  const events = http.get(`${BASE_URL}/api/v1/events`);
  check(events, {
    'events list: status 200': (r) => r.status === 200,
    'events list: has data': (r) => JSON.parse(r.body).data !== undefined,
  });

  // 이벤트 생성
  const createRes = http.post(
    `${BASE_URL}/api/v1/events`,
    JSON.stringify({
      title: `Test Event ${Date.now()}`,
      venue: 'Test Venue',
      event_date: '2026-12-31T19:00:00Z',
      open_date: '2026-11-01T10:00:00Z',
      total_seats: 100,
    }),
    { headers: { 'Content-Type': 'application/json' } }
  );
  check(createRes, {
    'create event: status 201': (r) => r.status === 201,
  });
}
