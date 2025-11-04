// K6 Load Test Configuration
// Industry-standard load testing scenarios

export const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

// Test data
export const SYMBOLS = ['AAPL', 'GOOGL', 'MSFT', 'TSLA'];
export const ORDER_TYPES = ['MARKET', 'LIMIT'];

// Helper function to generate random user ID
export function getRandomUserId() {
  return `user_${Math.floor(Math.random() * 1000)}`;
}

// Helper function to get random symbol
export function getRandomSymbol() {
  return SYMBOLS[Math.floor(Math.random() * SYMBOLS.length)];
}

// Helper function to get random order type
export function getRandomOrderType() {
  return ORDER_TYPES[Math.floor(Math.random() * ORDER_TYPES.length)];
}

// Helper function to generate random quantity
export function getRandomQuantity() {
  return Math.floor(Math.random() * 100) + 1; // 1-100 shares
}

// Helper function to generate random price (for limit orders)
export function getRandomPrice() {
  return parseFloat((Math.random() * 500 + 50).toFixed(2)); // $50-$550
}

// Helper function to create order payload
export function createOrderPayload(userId, symbol, orderType, quantity, price) {
  const payload = {
    user_id: userId,
    symbol: symbol,
    order_type: orderType,
    quantity: quantity,
  };
  
  if (orderType === 'LIMIT') {
    payload.price = price;
  }
  
  return payload;
}

// Thresholds for performance metrics (industry standards)
export const thresholds = {
  http_req_duration: ['p(95)<500', 'p(99)<1000'], // 95% of requests < 500ms, 99% < 1s
  http_req_failed: ['rate<0.01'], // Error rate < 1%
  http_req_receiving: ['avg<100'], // Average receiving time < 100ms
  http_req_waiting: ['avg<400'], // Average waiting time < 400ms
  iteration_duration: ['p(95)<5000'], // 95% of iterations < 5s (includes user think time)
};

