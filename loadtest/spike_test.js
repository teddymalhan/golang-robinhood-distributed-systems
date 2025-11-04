// Spike Test - Sudden traffic spikes
// Industry standard: Rapid increase in load followed by rapid decrease
// Purpose: Test system's ability to handle sudden traffic bursts

import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate, Trend } from 'k6/metrics';
import { BASE_URL, thresholds, getRandomUserId, getRandomSymbol, getRandomOrderType, getRandomQuantity, getRandomPrice, createOrderPayload } from './config.js';

// Custom metrics
const orderCreationRate = new Rate('order_creation_success');
const orderCreationDuration = new Trend('order_creation_duration');

export const options = {
  stages: [
    { duration: '30s', target: 10 },   // Normal load
    { duration: '10s', target: 100 },  // Sudden spike to 100 VUs
    { duration: '30s', target: 100 },  // Sustain spike
    { duration: '10s', target: 10 },   // Drop back to normal
    { duration: '30s', target: 10 },   // Normal load
    { duration: '10s', target: 150 }, // Another spike to 150 VUs
    { duration: '30s', target: 150 }, // Sustain spike
    { duration: '10s', target: 10 },   // Drop back to normal
    { duration: '1m', target: 10 },    // Normal load
    { duration: '10s', target: 0 },    // Ramp down
  ],
  thresholds: {
    // Allow some degradation during spikes
    http_req_duration: ['p(95)<2000', 'p(99)<4000'],
    http_req_failed: ['rate<0.03'], // Allow up to 3% error rate during spikes
    'order_creation_success': ['rate>0.92'], // At least 92% success rate
  },
};

export default function () {
  const userId = getRandomUserId();
  const symbol = getRandomSymbol();
  const orderType = getRandomOrderType();
  const quantity = getRandomQuantity();
  const price = getRandomPrice();

  // Create order (primary operation)
  const orderPayload = createOrderPayload(userId, symbol, orderType, quantity, price);
  const createStart = Date.now();
  const createResponse = http.post(
    `${BASE_URL}/orders`,
    JSON.stringify(orderPayload),
    { headers: { 'Content-Type': 'application/json' } }
  );
  const createDuration = Date.now() - createStart;

  const createSuccess = check(createResponse, {
    'create order status is 201': (r) => r.status === 201,
    'create order response has order_id': (r) => {
      if (r.status !== 201) return false;
      try {
        const body = JSON.parse(r.body);
        return body.order_id !== undefined;
      } catch {
        return false;
      }
    },
  });

  orderCreationRate.add(createSuccess);
  orderCreationDuration.add(createDuration);

  // Occasionally query orders (less frequent during spikes)
  if (createResponse.status === 201 && Math.random() > 0.85) {
    try {
      const orderBody = JSON.parse(createResponse.body);
      const orderId = orderBody.order_id;

      sleep(0.3);

      const getOrderResponse = http.get(`${BASE_URL}/orders?id=${orderId}`);
      check(getOrderResponse, {
        'get order status is 200': (r) => r.status === 200,
      });
    } catch (e) {
      // Silently handle parse errors
    }
  }

  sleep(0.5);
}

