import http from "k6/http";
import { check } from "k6";

const BASE_URL = __ENV.BASE_URL || "http://meeting-room-booking-app:8080";
const ROOM_ID = __ENV.ROOM_ID || "11111111-1111-1111-1111-111111111111";
const DATE = __ENV.DATE || "2026-12-15";

export const options = {
  scenarios: {
    api_load: {
      executor: "constant-arrival-rate",
      rate: 100,
      timeUnit: "1s",
      duration: "60s",
      preAllocatedVUs: 50,
      maxVUs: 200,
    },
  },
  thresholds: {
    http_req_failed: ["rate<0.001"],
    checks: ["rate>0.999"],
    http_req_duration: ["p(95)<500"],
  },
};

export function setup() {
  const loginRes = http.post(
    `${BASE_URL}/dummyLogin`,
    JSON.stringify({ role: "user" }),
    {
      headers: { "Content-Type": "application/json" },
      timeout: "5s",
    }
  );

  check(loginRes, {
    "dummyLogin status is 200": (r) => r.status === 200,
    "dummyLogin has token": (r) => !!r.json("token"),
  });

  const token = loginRes.json("token");
  const authHeaders = { Authorization: `Bearer ${token}` };

  const warmupSlots = http.get(
    `${BASE_URL}/rooms/${ROOM_ID}/slots/list?date=${DATE}`,
    { headers: authHeaders, timeout: "5s" }
  );

  check(warmupSlots, {
    "warmup slots status is 200": (r) => r.status === 200,
  });

  return { token };
}

export default function (data) {
  const authHeaders = { Authorization: `Bearer ${data.token}` };

  const roll = Math.random();

  if (roll < 0.8) {
    const slotsRes = http.get(
      `${BASE_URL}/rooms/${ROOM_ID}/slots/list?date=${DATE}`,
      { headers: authHeaders, timeout: "5s" }
    );
    check(slotsRes, { "slots/list status is 200": (r) => r.status === 200 });
    return;
  }

  const infoRes = http.get(`${BASE_URL}/_info`, { timeout: "5s" });
  check(infoRes, { "_info status is 200": (r) => r.status === 200 });
}
