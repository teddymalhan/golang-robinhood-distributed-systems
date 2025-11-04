// Volume Test - Sustained high volume
// Industry standard: High constant load over extended period
// Purpose: Test system stability and resource leaks under sustained load

import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate, Trend, Counter } from 'k6/metrics';
import { BASE_URL, thresholds, getRandomUserId, getRandomSymbol, getRandomOrderType, getRandomQuantity, getRandomPrice, createOrderPayload } from './config.js';

// Custom metrics
const orderCreationRate = new Rate('order_creation_success');
const orderCreationDuration = new Trend('order_creation_duration');
const totalOrdersCreated = new Counter('total_orders_created');

export const options = {
  stages: [
    { duration: '1m', target: 30 },   // Ramp up to 30 VUs
    { duration: '10m', target: 30 },  // Sustain 30 VUs for 10 minutes
  ],
  thresholds: {
    ...thresholds,
    'order_creation_success': ['rate>0.95'], // 95% success rate
    'order_creation_duration': ['p(95)<1000'], // 95% under 1s
  },
};

export default function () {
  const userId = getRandomUserId();
  const symbol = getRandomSymbol();
  const orderType = getRandomOrderType();
  const quantity = getRandomQuantity();
  const price = getRandomPrice();

  // Health check (periodic)
  if (Math.random() > 0.9) {
    const healthResponse = http.get(`${BASE_URL}/health`);
    check(healthResponse, {
      'health check status is 200': (r) => r.status === 200,
    });
  }

  sleep(0.5);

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
  
  if (createResponse.status === 201) {
    totalOrdersCreated.add(1);
  }

  // Query orders occasionally
  if (createResponse.status === 201 && Math.random() > 0.7) {
    try {
      const orderBody = JSON.parse(createResponse.body);
      const orderId = orderBody.order_id;

      sleep(0.5);

      const getOrderResponse = http.get(`${BASE_URL}/orders?id=${orderId}`);
      check(getOrderResponse, {
        'get order status is 200': (r) => r.status === 200,
      });

      // Occasionally query user orders
      if (Math.random() > 0.8) {
        sleep(0.5);
        const getUserOrdersResponse = http.get(`${BASE_URL}/orders?user_id=${userId}`);
        check(getUserOrdersResponse, {
          'get user orders status is 200': (r) => r.status === 200,
        });
      }
    } catch (e) {
      // Silently handle parse errors
    }
  }

  sleep(1);
}

