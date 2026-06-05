CREATE TABLE IF NOT EXISTS wallets (
    id      UUID PRIMARY KEY,
    balance BIGINT NOT NULL DEFAULT 0,
    CONSTRAINT wallets_balance_nonnegative CHECK (balance >= 0)
);
