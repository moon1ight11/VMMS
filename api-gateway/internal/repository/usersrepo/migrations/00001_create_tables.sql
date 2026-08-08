-- +goose Up
-- +goose StatementBegin
CREATE DATABASE IF NOT EXISTS vmms_gateway;

-- +goose StatementEnd
-- +goose StatementBegin
USE vmms_gateway;

-- +goose StatementEnd
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS
    users (
        id VARCHAR(36) PRIMARY KEY,
        email VARCHAR(255) NOT NULL UNIQUE,
        password VARCHAR(255) NOT NULL,
        name VARCHAR(100) NOT NULL,
        created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
        updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
        INDEX idx_email (email),
        INDEX idx_created_at (created_at)
    ) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS users;

DROP DATABASE IF EXISTS vmms_gateway;

-- +goose StatementEnd