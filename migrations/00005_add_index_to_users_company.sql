-- +goose Up
CREATE INDEX idx_users_company_id ON users(company_id);

-- +goose Down
DROP INDEX IF EXISTS idx_users_company_id;