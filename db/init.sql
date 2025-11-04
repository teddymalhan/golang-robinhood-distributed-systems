-- Initialize databases for Robinhood Distributed Systems
-- This script creates the necessary databases and tables

-- Create Orders database (sharded on USERID)
CREATE DATABASE IF NOT EXISTS orders_db;
USE orders_db;

CREATE TABLE IF NOT EXISTS orders (
    order_id VARCHAR(255) PRIMARY KEY,
    user_id VARCHAR(255) NOT NULL,
    symbol VARCHAR(50) NOT NULL,
    order_type VARCHAR(50) NOT NULL,
    quantity INT NOT NULL,
    price DECIMAL(20, 2),
    status VARCHAR(50) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_user_id (user_id),
    INDEX idx_order_id (order_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Create Order Mapping database (sharded on EXCHANGE_ORDER_ID)
CREATE DATABASE IF NOT EXISTS order_mapping_db;
USE order_mapping_db;

CREATE TABLE IF NOT EXISTS order_mappings (
    exchange_order_id VARCHAR(255) PRIMARY KEY,
    order_id VARCHAR(255) NOT NULL,
    exchange_name VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_order_id (order_id),
    INDEX idx_exchange_order_id (exchange_order_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Create Positions database (sharded on USERID)
CREATE DATABASE IF NOT EXISTS positions_db;
USE positions_db;

CREATE TABLE IF NOT EXISTS positions (
    position_id VARCHAR(255) PRIMARY KEY,
    user_id VARCHAR(255) NOT NULL,
    symbol VARCHAR(50) NOT NULL,
    quantity INT NOT NULL,
    average_price DECIMAL(20, 2) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY unique_user_symbol (user_id, symbol),
    INDEX idx_user_id (user_id),
    INDEX idx_symbol (symbol)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Grant permissions to robinhood user
GRANT ALL PRIVILEGES ON orders_db.* TO 'robinhood'@'%';
GRANT ALL PRIVILEGES ON order_mapping_db.* TO 'robinhood'@'%';
GRANT ALL PRIVILEGES ON positions_db.* TO 'robinhood'@'%';
FLUSH PRIVILEGES;

