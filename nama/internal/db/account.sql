CREATE TABLE account (
    id               UUID      NOT NULL PRIMARY KEY,
    name             TEXT        NOT NULL,
    currency         TEXT        NOT NULL,
    balance          DECIMAL(15,2) NOT NULL,
    available_balance DECIMAL(15,2) NOT NULL,
    balance_date    BIGINT      NOT NULL
);

    -- {
    --   "org": {
    --     "domain": "beta-bridge.simplefin.org",
    --     "sfin-url": "https://beta-bridge.simplefin.org/simplefin",
    --     "name": "SimpleFIN Demo",
    --     "url": "https://beta-bridge.simplefin.org",
    --     "id": "simplefin.demoorg"
    --   },
    --   "id": "Demo Savings",
    --   "name": "SimpleFIN Savings",
    --   "currency": "USD",
    --   "balance": "113845.50",
    --   "available-balance": "113845.50",
    --   "balance-date": 1761588785,
    --   "holdings": [
    --     {
    --       "id": "25bc4910-4cb4-437b-9924-ee98003651c5",
    --       "created": 345427200,
    --       "cost_basis": "55.00",
    --       "currency": "USD",
    --       "description": "Shares of Apple",
    --       "market_value": "105884.8",
    --       "purchase_price": "0.10",
    --       "shares": "550.0",
    --       "symbol": "AAPL"
    --     }
    --   ]
    -- },
