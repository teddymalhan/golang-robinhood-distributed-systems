// Production-Like Test - Simulates realistic user behavior
// Industry standard: Real-world usage patterns with mixed operations
// Purpose: Test system under realistic production traffic patterns

import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate, Trend, Counter } from 'k6/metrics';
import { BASE_URL, getRandomUserId, getRandomSymbol, getRandomOrderType, getRandomQuantity, getRandomPrice, createOrderPayload, SYMBOLS } from './config.js';

// Custom metrics for production monitoring
const orderCreationRate = new Rate('order_creation_success');
const orderCreationDuration = new Trend('order_creation_duration');
const portfolioViewDuration = new Trend('portfolio_view_duration');
const priceCheckDuration = new Trend('price_check_duration');
const totalOrdersCreated = new Counter('total_orders_created');
const totalPortfolioViews = new Counter('total_portfolio_views');
const totalPriceChecks = new Counter('total_price_checks');

// User types distribution (simulating real user behavior)
const USER_TYPES = {
  CASUAL: 0.5,      // 50% - Browse, check prices, rarely trade
  ACTIVE: 0.3,     // 30% - Regular trading activity
  POWER: 0.2,      // 20% - Heavy trading, frequent checks
};

// Determine user type based on distribution
function getUserType() {
  const rand = Math.random();
  if (rand < USER_TYPES.CASUAL) return 'CASUAL';
  if (rand < USER_TYPES.CASUAL + USER_TYPES.ACTIVE) return 'ACTIVE';
  return 'POWER';
}

// Get think time based on user type (realistic human behavior)
function getThinkTime(userType) {
  switch (userType) {
    case 'CASUAL':
      return Math.random() * 10 + 5; // 5-15 seconds (browsing, reading)
    case 'ACTIVE':
      return Math.random() * 5 + 2; // 2-7 seconds (quick decisions)
    case 'POWER':
      return Math.random() * 2 + 1; // 1-3 seconds (fast decisions)
    default:
      return 3;
  }
}

// Simulate casual user behavior (browsing, price checking)
function casualUserBehavior(userId) {
  // Check portfolio (view orders)
  const portfolioStart = Date.now();
  const portfolioResponse = http.get(`${BASE_URL}/orders?user_id=${userId}`);
  const portfolioDuration = Date.now() - portfolioStart;
  
  check(portfolioResponse, {
    'portfolio view status is 200': (r) => r.status === 200,
  });
  
  portfolioViewDuration.add(portfolioDuration);
  totalPortfolioViews.add(1);
  
  // Think time (browsing)
  sleep(getThinkTime('CASUAL'));
  
  // Occasionally check prices (simulated by health check as proxy)
  if (Math.random() > 0.7) {
    const healthStart = Date.now();
    const healthResponse = http.get(`${BASE_URL}/health`);
    const healthDuration = Date.now() - healthStart;
    
    check(healthResponse, {
      'health check status is 200': (r) => r.status === 200,
    });
    
    priceCheckDuration.add(healthDuration);
    totalPriceChecks.add(1);
    
    sleep(2);
  }
  
  // Rarely place an order (10% chance)
  if (Math.random() > 0.9) {
    const symbol = getRandomSymbol();
    const orderType = getRandomOrderType();
    const quantity = Math.floor(Math.random() * 50) + 1; // Smaller orders for casual users
    const price = getRandomPrice();
    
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
    });
    
    orderCreationRate.add(createSuccess);
    orderCreationDuration.add(createDuration);
    
    if (createResponse.status === 201) {
      totalOrdersCreated.add(1);
    }
  }
}

// Simulate active user behavior (regular trading)
function activeUserBehavior(userId) {
  // Check portfolio first
  const portfolioStart = Date.now();
  const portfolioResponse = http.get(`${BASE_URL}/orders?user_id=${userId}`);
  const portfolioDuration = Date.now() - portfolioStart;
  
  check(portfolioResponse, {
    'portfolio view status is 200': (r) => r.status === 200,
  });
  
  portfolioViewDuration.add(portfolioDuration);
  totalPortfolioViews.add(1);
  
  sleep(getThinkTime('ACTIVE'));
  
  // Place an order (60% chance)
  if (Math.random() > 0.4) {
    const symbol = getRandomSymbol();
    const orderType = getRandomOrderType();
    const quantity = Math.floor(Math.random() * 100) + 10; // 10-110 shares
    const price = getRandomPrice();
    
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
    });
    
    orderCreationRate.add(createSuccess);
    orderCreationDuration.add(createDuration);
    
    if (createResponse.status === 201) {
      totalOrdersCreated.add(1);
      
      // Check order status after placement
      sleep(1);
      try {
        const orderBody = JSON.parse(createResponse.body);
        const orderId = orderBody.order_id;
        
        const statusResponse = http.get(`${BASE_URL}/orders?id=${orderId}`);
        check(statusResponse, {
          'order status check is 200': (r) => r.status === 200,
        });
      } catch (e) {
        // Silently handle parse errors
      }
    }
  }
  
  // Check portfolio again (30% chance)
  if (Math.random() > 0.7) {
    sleep(getThinkTime('ACTIVE'));
    const portfolioResponse = http.get(`${BASE_URL}/orders?user_id=${userId}`);
    check(portfolioResponse, {
      'portfolio view status is 200': (r) => r.status === 200,
    });
    totalPortfolioViews.add(1);
  }
}

// Simulate power user behavior (heavy trading, frequent checks)
function powerUserBehavior(userId) {
  // Quick portfolio check
  const portfolioStart = Date.now();
  const portfolioResponse = http.get(`${BASE_URL}/orders?user_id=${userId}`);
  const portfolioDuration = Date.now() - portfolioStart;
  
  check(portfolioResponse, {
    'portfolio view status is 200': (r) => r.status === 200,
  });
  
  portfolioViewDuration.add(portfolioDuration);
  totalPortfolioViews.add(1);
  
  sleep(getThinkTime('POWER'));
  
  // Place an order (80% chance)
  if (Math.random() > 0.2) {
    const symbol = getRandomSymbol();
    const orderType = getRandomOrderType();
    const quantity = Math.floor(Math.random() * 200) + 50; // 50-250 shares (larger orders)
    const price = getRandomPrice();
    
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
    });
    
    orderCreationRate.add(createSuccess);
    orderCreationDuration.add(createDuration);
    
    if (createResponse.status === 201) {
      totalOrdersCreated.add(1);
      
      // Immediately check order status
      sleep(0.5);
      try {
        const orderBody = JSON.parse(createResponse.body);
        const orderId = orderBody.order_id;
        
        const statusResponse = http.get(`${BASE_URL}/orders?id=${orderId}`);
        check(statusResponse, {
          'order status check is 200': (r) => r.status === 200,
        });
        
        // Check again after a short delay (simulating waiting for fill)
        sleep(2);
        const statusResponse2 = http.get(`${BASE_URL}/orders?id=${orderId}`);
        check(statusResponse2, {
          'order status check after delay is 200': (r) => r.status === 200,
        });
      } catch (e) {
        // Silently handle parse errors
      }
    }
  }
  
  // Additional portfolio check (50% chance)
  if (Math.random() > 0.5) {
    sleep(getThinkTime('POWER'));
    const portfolioResponse = http.get(`${BASE_URL}/orders?user_id=${userId}`);
    check(portfolioResponse, {
      'portfolio view status is 200': (r) => r.status === 200,
    });
    totalPortfolioViews.add(1);
  }
}

// Production-like load pattern: Simulates market hours
// Peak hours: 9:30 AM - 4:00 PM (market hours)
// Off-peak: Evening and early morning
export const options = {
  stages: [
    // Early morning (off-peak) - 6 AM - 9:30 AM
    { duration: '2m', target: 20 },   // Low activity
    
    // Market open (peak) - 9:30 AM
    { duration: '1m', target: 50 },   // Ramp up to market open
    { duration: '5m', target: 50 },    // Sustained peak activity
    
    // Mid-day (moderate) - 11 AM - 2 PM
    { duration: '3m', target: 35 },    // Moderate activity
    
    // Afternoon (peak) - 2 PM - 4 PM
    { duration: '1m', target: 60 },   // Peak trading hours
    { duration: '4m', target: 60 },    // Sustained peak
    
    // Market close (spike) - 4 PM
    { duration: '1m', target: 80 },   // Closing rush
    { duration: '2m', target: 80 },   // Sustained spike
    
    // After market (off-peak) - 4 PM - 6 PM
    { duration: '2m', target: 30 },   // Gradual decline
    { duration: '2m', target: 15 },   // Low activity
    
    // Evening (off-peak)
    { duration: '2m', target: 10 },   // Minimal activity
  ],
  thresholds: {
    http_req_duration: ['p(95)<1000', 'p(99)<2000'], // Allow higher latency during peaks
    http_req_failed: ['rate<0.02'], // < 2% error rate (more lenient for production)
    'order_creation_success': ['rate>0.95'], // 95% success rate
    'order_creation_duration': ['p(95)<1500'], // 95% under 1.5s
    'portfolio_view_duration': ['p(95)<500'], // Portfolio views should be fast
    'price_check_duration': ['p(95)<300'], // Price checks should be very fast
  },
};

// User session simulation (same user persists across iterations)
let userSessions = {};

export default function () {
  const vuId = __VU; // Virtual User ID (persists across iterations)
  
  // Maintain user session (realistic: same user does multiple actions)
  if (!userSessions[vuId]) {
    userSessions[vuId] = {
      userId: getRandomUserId(),
      userType: getUserType(),
      sessionStart: Date.now(),
    };
  }
  
  const session = userSessions[vuId];
  const userId = session.userId;
  const userType = session.userType;
  
  // Simulate user behavior based on type
  switch (userType) {
    case 'CASUAL':
      casualUserBehavior(userId);
      break;
    case 'ACTIVE':
      activeUserBehavior(userId);
      break;
    case 'POWER':
      powerUserBehavior(userId);
      break;
    default:
      casualUserBehavior(userId);
  }
  
  // Session duration simulation (users stay for different lengths)
  const sessionDuration = Date.now() - session.sessionStart;
  const maxSessionDuration = userType === 'POWER' ? 300000 : // 5 min for power users
                             userType === 'ACTIVE' ? 600000 : // 10 min for active users
                             180000; // 3 min for casual users
  
  // End session if duration exceeded (simulate user logging off)
  if (sessionDuration > maxSessionDuration) {
    delete userSessions[vuId];
    sleep(30); // Simulate user logging off for a while
  }
}

