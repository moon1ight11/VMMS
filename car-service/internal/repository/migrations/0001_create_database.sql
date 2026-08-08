-- +goose Up
-- +goose StatementBegin
CREATE DATABASE IF NOT EXISTS vmms_carservice CHARACTER
SET
    utf8mb4 COLLATE utf8mb4_unicode_ci;

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP DATABASE IF EXISTS vmms_carservice;

-- +goose StatementEnd