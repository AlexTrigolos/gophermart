CREATE TABLE users (
    id UUID PRIMARY KEY NOT NULL,
    login TEXT NOT NULL CONSTRAINT users_login_uniq UNIQUE,
    password TEXT NOT NULL CHECK (length(password) >= 60),
    balance NUMERIC(18,2) NOT NULL DEFAULT 0 CHECK (balance >= 0),
    withdrawn NUMERIC(18,2) NOT NULL DEFAULT 0 CHECK (withdrawn >= 0)
);
