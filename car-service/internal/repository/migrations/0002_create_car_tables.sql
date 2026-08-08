-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS
    cars (
        id VARCHAR(36) PRIMARY KEY,
        user_id VARCHAR(36),
        brand VARCHAR(100),
        model VARCHAR(100),
        year INTEGER,
        mileage INTEGER,
        last_oil_change_mileage INTEGER,
        created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
        updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
        INDEX idx_user_id (user_id),
        INDEX idx_created_at (created_at)
    ) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS cars;

-- +goose StatementEnd