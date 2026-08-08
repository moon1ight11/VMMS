-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS
    outbox_messages (
        id VARCHAR(36) PRIMARY KEY,
        event_type VARCHAR(100) NOT NULL,
        aggregate_id VARCHAR(100) NOT NULL,
        payload JSON NOT NULL,
        status ENUM('pending', 'sent', 'failed') NOT NULL DEFAULT 'pending',
        created_at DATETIME NOT NULL,
        processed_at DATETIME,
        INDEX idx_status_created (status, created_at)
    ) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS outbox_messages;

-- +goose StatementEnd