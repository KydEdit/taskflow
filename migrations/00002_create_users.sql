-- +goose Up
CREATE TABLE users (
    id         INT          GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email      VARCHAR(255) NOT NULL UNIQUE,
    password   VARCHAR(255) NOT NULL,
    company_id INT          NOT NULL,
    role       VARCHAR(20)  NOT NULL DEFAULT 'employee',
    created_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_users_company
        FOREIGN KEY (company_id) REFERENCES companies(id)
        ON DELETE RESTRICT,
    CONSTRAINT chk_users_role
        CHECK (role IN ('admin', 'manager', 'employee'))
);

-- +goose Down
DROP TABLE IF EXISTS users;