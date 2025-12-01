-- LedgerMind Database Schema
-- Version: 1.0.0
-- Description: Core financial ledger schema with double-entry bookkeeping

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ============================================
-- Core Tables
-- ============================================

-- Accounts Table: 账户表 (资金容器)
-- 支持多币种、多类型账户
CREATE TABLE accounts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    currency VARCHAR(10) NOT NULL, -- USD, BTC, ETH, etc.
    type VARCHAR(20) NOT NULL CHECK (type IN ('ASSET', 'LIABILITY', 'EQUITY', 'REVENUE', 'EXPENSE')),

    -- 余额字段 (BIGINT，单位：分/Satoshi/Wei)
    -- 冗余字段，用于高频查询，必须与entries表保持一致
    balance BIGINT NOT NULL DEFAULT 0,

    -- 乐观锁版本号 - 核心防护机制
    version BIGINT NOT NULL DEFAULT 0,

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    -- 唯一约束：防止同一用户创建重复的账户类型
    UNIQUE(user_id, currency, type)
);

CREATE INDEX idx_accounts_user_id ON accounts(user_id);
CREATE INDEX idx_accounts_type ON accounts(type);

-- Transactions Table: 交易头表
-- 记录业务层面的交易动作（充值、转账、消费等）
CREATE TABLE transactions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),

    -- 幂等性键 (Idempotency Key) - 防止重复提交的核心机制
    reference_id VARCHAR(255) UNIQUE NOT NULL,

    description TEXT,
    status VARCHAR(20) DEFAULT 'COMMITTED' CHECK (status IN ('PENDING', 'COMMITTED', 'FAILED', 'CANCELLED')),
    metadata JSONB, -- 存储额外的业务信息

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_transactions_reference_id ON transactions(reference_id);
CREATE INDEX idx_transactions_created_at ON transactions(created_at);

-- Entries Table: 分录表 (不可变日志)
-- 这是系统的"账本"，记录所有资金流向
-- 遵循复式记账法：每笔交易至少产生一借一贷两条分录
CREATE TABLE entries (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    transaction_id UUID NOT NULL REFERENCES transactions(id) ON DELETE CASCADE,
    account_id UUID NOT NULL REFERENCES accounts(id),

    -- 方向：DEBIT(借方) 或 CREDIT(贷方)
    direction VARCHAR(10) NOT NULL CHECK (direction IN ('DEBIT', 'CREDIT')),

    -- 金额 (必须为正数，方向由direction字段决定)
    amount BIGINT NOT NULL CHECK (amount > 0),

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_entries_transaction_id ON entries(transaction_id);
CREATE INDEX idx_entries_account_id ON entries(account_id);
CREATE INDEX idx_entries_account_time ON entries(account_id, created_at);

-- ============================================
-- Web3 相关表
-- ============================================

-- Deposits Table: 充值订单表
-- 记录链上充值的状态流转
CREATE TABLE deposits (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tx_hash VARCHAR(66) UNIQUE NOT NULL, -- 区块链交易哈希

    from_address VARCHAR(42) NOT NULL,
    to_address VARCHAR(42) NOT NULL,

    amount BIGINT NOT NULL,
    currency VARCHAR(10) NOT NULL, -- ETH, USDT, etc.

    block_number BIGINT NOT NULL,
    confirmations INT DEFAULT 0,

    -- 状态流转：DETECTED -> CONFIRMED -> PROCESSED
    status VARCHAR(20) DEFAULT 'DETECTED' CHECK (status IN ('DETECTED', 'CONFIRMED', 'PROCESSED', 'FAILED')),

    user_id UUID,
    transaction_id UUID REFERENCES transactions(id),

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_deposits_tx_hash ON deposits(tx_hash);
CREATE INDEX idx_deposits_status ON deposits(status);
CREATE INDEX idx_deposits_user_id ON deposits(user_id);

-- Block Scanner State: 区块扫描器状态表
-- 记录已扫描到的区块高度
CREATE TABLE scanner_state (
    id SERIAL PRIMARY KEY,
    chain VARCHAR(20) UNIQUE NOT NULL, -- ethereum, bitcoin, etc.
    last_scanned_block BIGINT NOT NULL DEFAULT 0,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO scanner_state (chain, last_scanned_block) VALUES ('ethereum', 0);

-- ============================================
-- Users Table (简化版)
-- ============================================

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    username VARCHAR(100) UNIQUE NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_users_email ON users(email);

-- ============================================
-- Security: 创建只读用户 (用于AI服务)
-- ============================================

-- 创建只读角色
CREATE USER ledgermind_readonly WITH PASSWORD 'readonly_secret';

-- 授予连接权限
GRANT CONNECT ON DATABASE ledgermind TO ledgermind_readonly;

-- 授予USAGE权限到public schema
GRANT USAGE ON SCHEMA public TO ledgermind_readonly;

-- 授予所有表的SELECT权限
GRANT SELECT ON ALL TABLES IN SCHEMA public TO ledgermind_readonly;

-- 为未来创建的表自动授权
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT ON TABLES TO ledgermind_readonly;

-- ============================================
-- Trigger: 自动更新 updated_at
-- ============================================

CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_accounts_updated_at BEFORE UPDATE ON accounts
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_transactions_updated_at BEFORE UPDATE ON transactions
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_deposits_updated_at BEFORE UPDATE ON deposits
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- ============================================
-- 初始数据 (用于测试)
-- ============================================

-- 创建测试用户
INSERT INTO users (id, username, email, password_hash) VALUES
    ('00000000-0000-0000-0000-000000000001', 'alice', 'alice@example.com', '$2a$10$EixZaYVK1fsbw1ZfbX3OXePaWxn96p36WQoeG6Lruj3vjPGga31lW'),
    ('00000000-0000-0000-0000-000000000002', 'bob', 'bob@example.com', '$2a$10$EixZaYVK1fsbw1ZfbX3OXePaWxn96p36WQoeG6Lruj3vjPGga31lW');

-- 创建系统账户
INSERT INTO accounts (id, user_id, name, currency, type, balance) VALUES
    -- 系统资产账户 (用于接收充值)
    ('10000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000001', 'Hot Wallet', 'ETH', 'ASSET', 0),
    -- Alice的负债账户 (用户余额)
    ('20000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000001', 'Alice ETH Balance', 'ETH', 'LIABILITY', 0),
    -- Bob的负债账户
    ('20000000-0000-0000-0000-000000000002', '00000000-0000-0000-0000-000000000002', 'Bob ETH Balance', 'ETH', 'LIABILITY', 0);

-- ============================================
-- Views: 便捷查询视图
-- ============================================

-- 账户余额视图 (用于对账)
CREATE VIEW account_balances AS
SELECT
    a.id AS account_id,
    a.name,
    a.type,
    a.currency,
    a.balance AS cached_balance,
    COALESCE(SUM(CASE WHEN e.direction = 'DEBIT' THEN e.amount ELSE -e.amount END), 0) AS calculated_balance
FROM accounts a
LEFT JOIN entries e ON a.id = e.account_id
GROUP BY a.id, a.name, a.type, a.currency, a.balance;

-- Schema initialization completed
-- Database is ready for LedgerMind services
