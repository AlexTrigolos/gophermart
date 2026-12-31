CREATE TABLE users (
    id UUID PRIMARY KEY NOT NULL,
    login VARCHAR(255) NOT NULL CONSTRAINT users_login_uniq UNIQUE,
    password VARCHAR(255) NOT NULL,
    balance NUMERIC(18,2) NOT NULL DEFAULT 0 CHECK (balance >= 0),
    withdrawn NUMERIC(18,2) NOT NULL DEFAULT 0 CHECK (withdrawn >= 0)
);
