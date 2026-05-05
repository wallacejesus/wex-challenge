CREATE TABLE IF NOT EXISTS purchases (
  id TEXT NOT NULL,
  description TEXT NOT NULL,
  transaction_date DATE NOT NULL,
  amount_usd_cents BIGINT NOT NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id)
);

CREATE INDEX IF NOT EXISTS idx_purchases_transaction_date
ON purchases (transaction_date);
