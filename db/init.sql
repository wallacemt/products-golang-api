-- Schema inicial da Products API

CREATE TABLE IF NOT EXISTS users (
    id       UUID         PRIMARY KEY,
    name     VARCHAR(255) NOT NULL,
    email    VARCHAR(255) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS product (
    id           SERIAL        PRIMARY KEY,
    product_name VARCHAR(255)  NOT NULL,
    price        NUMERIC(10,2) NOT NULL CHECK (price >= 0)
);
