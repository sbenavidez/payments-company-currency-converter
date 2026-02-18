-- Migration: Create conversions table
-- Description: Schema for currency converter service - logs all conversion requests and results

CREATE TABLE IF NOT EXISTS conversions (
    id VARCHAR(36) PRIMARY KEY,
    transaction_id VARCHAR(36) NOT NULL,
    original_amount DECIMAL(15,4) NOT NULL,
    original_currency VARCHAR(3) NOT NULL,
    converted_amount DECIMAL(15,4) NOT NULL DEFAULT 0,
    target_currency VARCHAR(3) NOT NULL DEFAULT 'USD',
    exchange_rate DECIMAL(15,8) NOT NULL DEFAULT 0,
    inverse_rate DECIMAL(15,8) NOT NULL DEFAULT 0,
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING',
    error_message VARCHAR(255),
    request_source VARCHAR(50),
    request_timestamp TIMESTAMP NOT NULL,
    completed_timestamp TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    INDEX idx_transaction_id (transaction_id),
    INDEX idx_original_currency (original_currency),
    INDEX idx_status (status),
    INDEX idx_created_at (created_at),
    INDEX idx_request_source (request_source)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Add comment for table documentation
ALTER TABLE conversions COMMENT = 'Stores currency conversion requests and results for payment transactions';
