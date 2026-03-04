// k6 Load Test: 티켓 오픈 시 대기열 스파이크 시뮬레이션
//
// 시나리오: BTS 콘서트 티켓 오픈
// - 10초 내에 10,000명이 동시 접속
// - 대기열 진입 → 순번 확인 → 좌석 선택 → 결제
//
// 실행: k6 run queue-spike.js

import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate, Trend } from 'k6/metrics';

// 커스텀 메트릭
const queueEntryDuration = new Trend('queue_entry_duration');
const seatReserveDuration = new Trend('seat_reserve_duration');
const paymentDuration = new Trend('payment_duration');
const errorRate = new Rate('errors');
const doubleBookingRate = new Rate('double_bookings');

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const EVENT_ID = __ENV.EVENT_ID || 'test-event-uuid';

export const options = {
  scenarios: {
    // 시나리오 1: 티켓 오픈 순간 스파이크
    ticket_open_spike: {
      executor: 'ramping-vus',
      startVUs: 10,
      stages: [
        { duration: '5s',  target: 100 },    // 워밍업
        { duration: '10s', target: 10000 },   // 폭발적 증가 (티켓 오픈!)
        { duration: '60s', target: 10000 },   // 유지
        { duration: '30s', target: 100 },     // 감소
      ],
    },
  },
  thresholds: {
    // SLO 기반 임계치
    'http_req_duration{name:queue_entry}': ['p(95)<200', 'p(99)<500'],
    'http_req_duration{name:seat_reserve}': ['p(95)<300', 'p(99)<500'],
    'http_req_duration{name:payment}': ['p(99)<1000'],
    'errors': ['rate<0.001'],             // 에러율 < 0.1%
    'double_bookings': ['rate==0'],       // 이중 예약 0건
    'http_req_failed': ['rate<0.01'],     // HTTP 실패율 < 1%
  },
};

export default function () {
  const headers = {
    'Content-Type': 'application/json',
  };

  // ── Step 1: 대기열 진입 ──
  const queueRes = http.post(
    `${BASE_URL}/api/v1/events/${EVENT_ID}/queue`,
    null,
    { headers, tags: { name: 'queue_entry' } }
  );

  check(queueRes, {
    'queue entry: status 200 or 202': (r) => r.status === 200 || r.status === 202,
  }) || errorRate.add(1);

  queueEntryDuration.add(queueRes.timings.duration);

  if (queueRes.status !== 200 && queueRes.status !== 202) {
    return; // 대기열 진입 실패 → 종료
  }

  // 대기 시뮬레이션 (실제로는 WebSocket으로 순번 확인)
  sleep(Math.random() * 5 + 1);

  // ── Step 2: 좌석 조회 ──
  const seatsRes = http.get(
    `${BASE_URL}/api/v1/events/${EVENT_ID}/seats`,
    { headers, tags: { name: 'get_seats' } }
  );

  if (seatsRes.status !== 200) {
    return;
  }

  // ── Step 3: 좌석 예약 ──
  const seatId = 'random-seat-uuid'; // 실제로는 응답에서 파싱

  const reserveRes = http.post(
    `${BASE_URL}/api/v1/events/${EVENT_ID}/reserve`,
    JSON.stringify({ seat_id: seatId }),
    { headers, tags: { name: 'seat_reserve' } }
  );

  check(reserveRes, {
    'reserve: status 200 or 409': (r) => r.status === 200 || r.status === 409,
  }) || errorRate.add(1);

  seatReserveDuration.add(reserveRes.timings.duration);

  if (reserveRes.status === 409) {
    // 이미 선점된 좌석 → 정상 동작
    return;
  }

  // ── Step 4: 결제 ──
  const idempotencyKey = `idem-${__VU}-${__ITER}-${Date.now()}`;

  const payRes = http.post(
    `${BASE_URL}/api/v1/orders/${seatId}/pay`,
    JSON.stringify({
      idempotency_key: idempotencyKey,
      payment_method: 'card',
    }),
    { headers, tags: { name: 'payment' } }
  );

  check(payRes, {
    'payment: status 200': (r) => r.status === 200,
  }) || errorRate.add(1);

  paymentDuration.add(payRes.timings.duration);

  sleep(1);
}

// 결과 요약
export function handleSummary(data) {
  return {
    'stdout': textSummary(data, { indent: '  ', enableColors: true }),
    'load-test-result.json': JSON.stringify(data, null, 2),
  };
}

// k6 내장 textSummary가 없으면 커스텀
function textSummary(data) {
  return JSON.stringify(data.metrics, null, 2);
}
