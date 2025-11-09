CREATE TABLE transaction (
    id               UUID      NOT NULL PRIMARY KEY,
    posted           BIGINT      NOT NULL,
    amount           DECIMAL(10,2) NOT NULL,
    description      TEXT        NOT NULL,
    payee            TEXT        NOT NULL,
    memo             TEXT,
    transacted_at    BIGINT      NOT NULL
);
