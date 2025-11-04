// Stress Test - Beyond normal capacity
// Industry standard: Gradually increase load until system breaks
// Purpose: Find breaking point and identify bottlenecks

import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate, Trend } from 'k6/metrics';
import { BASE_URL, thresholds, getRandomUserId, getRandomSymbol, getRandomOrderType, getRandomQuantity, getRandomPrice, createOrderPayload } from './config.js';

// Custom metrics
const orderCreationRate = new Rate('order_creation_success');
const orderCreationDuration = new Trend('order_creation_duration');

export const options = {
  stages: [
    { duration: '1m', target: 10 },   // Start with normal load
    { duration: '2m', target: 20 },   // Increase to 20 VUs
    { duration: '2m', target: 50 },   // Increase to 50 VUs
    { duration: '2m', target: 100 }, // Increase to 100 VUs
    { duration: '2m', target: 150 }, // Increase to 150 VUs
    { duration: '2m', target: 200 },  // Increase to 200 VUs (stress level)
    { duration: '3m', target: 200 },  // Stay at 200 VUs to see how system handles it
    { duration: '2m', target: 0 },   // Ramp down
  ],
  thresholds: {
    // Relaxed thresholds for stress test
    http_req_duration: ['p(95)<2000', 'p(99)<5000'], // Allow higher latency under stress
    http_req_failed: ['rate<0.05'], // Allow up to 5% error rate under stress
    'order_creation_success': ['rate>0.90'], // At least 90% success rate
  },
};

export default function () {
  const userId = getRandomUserId();
  const symbol = getRandomSymbol();
  const orderType = getRandomOrderType();
  const quantity = getRandomQuantity();
  const price = getRandomPrice();

  // Health check (less frequent under stress)
  if (Math.random() > 0.8) {
    const healthResponse = http.get(`${BASE_URL}/health`);
    check(healthResponse, {
      'health check status is 200': (r) => r.status === 200,
    });
  }

  sleep(0.2); // Reduced sleep time for higher throughput

  // Create order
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

  // Only occasionally query orders to reduce load
  if (createResponse.status === 201 && Math.random() > 0.9) {
    try {
      const orderBody = JSON.parse(createResponse.body);
      const orderId = orderBody.order_id;

      sleep(0.2);

      const getOrderResponse = http.get(`${BASE_URL}/orders?id=${orderId}`);
      check(getOrderResponse, {
        'get order status is 200': (r) => r.status === 200,
      });
    } catch (e) {
      // Silently handle parse errors
    }
  }

  sleep(0.5); // Minimal sleep for maximum stress
}

