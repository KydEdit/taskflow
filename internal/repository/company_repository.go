package repository

import (
	"context"
	"errors"
	"fmt"
	"task-manager-api/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CompanyRepository struct {
	conn *pgxpool.Pool
}

func NewCompanyRepository(conn *pgxpool.Pool) *CompanyRepository {
	return &CompanyRepository{
		conn: conn,
	}
}

func (r *CompanyRepository) EnsureExists(ctx context.Context, companyID int) error {
	var dummy int

	err := r.conn.QueryRow(
		ctx,
		`
		SELECT id
		FROM companies
		WHERE id = $1
		`,
		companyID,
	).Scan(&dummy)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.ErrCompanyNotFound
		}
		return fmt.Errorf("ensure company exists: %w", err)
	}

	return nil
}

func (r *CompanyRepository) FindOrCreate(ctx context.Context, name string) (int, error) {
	var id int
	err := r.conn.QueryRow(ctx, `
		WITH existing AS (
			SELECT id FROM companies WHERE name = $1 LIMIT 1
		), inserted AS (
			INSERT INTO companies (name)
			SELECT $1 WHERE NOT EXISTS (SELECT 1 FROM existing)
			RETURNING id
		)
		SELECT id FROM inserted UNION ALL SELECT id FROM existing LIMIT 1
	`, name).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("find or create company: %w", err)
	}
	return id, nil
}
