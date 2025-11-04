// Smoke Test - Verify basic functionality with minimal load
// Industry standard: 1-2 VUs for 1-2 minutes
// Purpose: Ensure the system is working correctly before running larger tests

import http from 'k6/http';
import { check, sleep } from 'k6';
import { BASE_URL, thresholds, getRandomUserId, getRandomSymbol, getRandomOrderType, getRandomQuantity, getRandomPrice, createOrderPayload } from './config.js';

export const options = {
  stages: [
    { duration: '30s', target: 1 }, // Warm up
    { duration: '1m', target: 2 },  // Light load
  ],
  thresholds: thresholds,
};

export default function () {
  // Test health check endpoint
  const healthResponse = http.get(`${BASE_URL}/health`);
  check(healthResponse, {
    'health check status is 200': (r) => r.status === 200,
    'health check response time < 100ms': (r) => r.timings.duration < 100,
  });

  sleep(1);

  // Test creating an order
  const userId = getRandomUserId();
  const symbol = getRandomSymbol();
  const orderType = getRandomOrderType();
  const quantity = getRandomQuantity();
  const price = getRandomPrice();
  
  const orderPayload = createOrderPayload(userId, symbol, orderType, quantity, price);
  const createResponse = http.post(
    `${BASE_URL}/orders`,
    JSON.stringify(orderPayload),
    { headers: { 'Content-Type': 'application/json' } }
  );

  check(createResponse, {
    'create order status is 201': (r) => r.status === 201,
    'create order response has order_id': (r) => {
      const body = JSON.parse(r.body);
      return body.order_id !== undefined;
    },
    'create order response time < 500ms': (r) => r.timings.duration < 500,
  });

  // If order was created, test getting it
  if (createResponse.status === 201) {
    const orderBody = JSON.parse(createResponse.body);
    const orderId = orderBody.order_id;

    sleep(0.5);

    const getOrderResponse = http.get(`${BASE_URL}/orders?id=${orderId}`);
    check(getOrderResponse, {
      'get order status is 200': (r) => r.status === 200,
      'get order response has correct order_id': (r) => {
        const body = JSON.parse(r.body);
        return body.order_id === orderId;
      },
      'get order response time < 300ms': (r) => r.timings.duration < 300,
    });

    sleep(0.5);

    // Test getting orders by user
    const getUserOrdersResponse = http.get(`${BASE_URL}/orders?user_id=${userId}`);
    check(getUserOrdersResponse, {
      'get user orders status is 200': (r) => r.status === 200,
      'get user orders returns array': (r) => {
        const body = JSON.parse(r.body);
        return Array.isArray(body);
      },
      'get user orders response time < 300ms': (r) => r.timings.duration < 300,
    });
  }

  sleep(2);
}

