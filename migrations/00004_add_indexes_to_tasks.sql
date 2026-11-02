-- +goose Up
CREATE INDEX idx_tasks_assigned_to_active
    ON tasks(assigned_to)
    WHERE status != 'cancelled';

CREATE INDEX idx_tasks_company_id
    ON tasks(company_id);

-- +goose Down
DROP INDEX IF EXISTS idx_tasks_company_id;
DROP INDEX IF EXISTS idx_tasks_assigned_to_active;