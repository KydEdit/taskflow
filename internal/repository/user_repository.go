package repository

import (
	"context"
	"errors"
	"fmt"
	"task-manager-api/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	conn *pgxpool.Pool
}

func NewUserRepository(conn *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		conn: conn,
	}
}

func (r *UserRepository) RegisterUser(ctx context.Context, email, password string, companyID int, role string) (int, error) {
	var id int
	var pgErr *pgconn.PgError

	err := r.conn.QueryRow(
		ctx,
		`
		INSERT INTO users (email, password, company_id, role)
		VALUES ($1, $2, $3, $4)
		RETURNING id
		`,
		email,
		password,
		companyID,
		role,
	).Scan(&id)

	if err != nil {
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				return 0, models.ErrUserAlreadyExists
			}
		}

		return 0, err
	}

	return id, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (models.User, error) {
	var user models.User

	err := r.conn.QueryRow(
		ctx,
		`
		SELECT id, email, password, company_id, role
		FROM users
		WHERE email = $1
		`,
		email,
	).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.CompanyID,
		&user.Role,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.User{}, models.ErrUserNotFound
		}
		return models.User{}, fmt.Errorf("get user by email: %w", err)
	}

	return user, nil
}

func (r *UserRepository) GetByID(ctx context.Context, userID int) (models.User, error) {
	var user models.User

	err := r.conn.QueryRow(
		ctx,
		`
		SELECT id, email, password, company_id, role
		FROM users
		WHERE id = $1
		`,
		userID,
	).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.CompanyID,
		&user.Role,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.User{}, models.ErrUserNotFound
		}
		return models.User{}, fmt.Errorf("get user by id: %w", err)
	}

	return user, nil
}

func (r *UserRepository) ListByCompany(ctx context.Context, companyID int) ([]models.UserResponse, error) {
	rows, err := r.conn.Query(ctx, `
		SELECT id, email, company_id, role, created_at
		FROM users
		WHERE company_id = $1
		ORDER BY created_at ASC
	`, companyID)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	users := make([]models.UserResponse, 0)
	for rows.Next() {
		var user models.UserResponse
		if err := rows.Scan(&user.ID, &user.Email, &user.CompanyID, &user.Role, &user.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

func (r *UserRepository) UpdateRole(ctx context.Context, companyID, userID int, role string) error {
	tag, err := r.conn.Exec(ctx, `UPDATE users SET role = $1 WHERE id = $2 AND company_id = $3`, role, userID, companyID)
	if err != nil {
		return fmt.Errorf("update role: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrUserNotFound
	}
	return nil
}

func (r *UserRepository) DeleteByID(ctx context.Context, companyID, userID int) error {
	tag, err := r.conn.Exec(ctx, `DELETE FROM users WHERE id = $1 AND company_id = $2`, userID, companyID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return models.ErrUserHasTasks
		}
		return fmt.Errorf("delete user: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrUserNotFound
	}
	return nil
}

func (r *UserRepository) CountByRole(ctx context.Context, companyID int, role string) (int, error) {
	var count int
	if err := r.conn.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE company_id = $1 AND role = $2`, companyID, role).Scan(&count); err != nil {
		return 0, fmt.Errorf("count users by role: %w", err)
	}
	return count, nil
}

func (r *UserRepository) ExistsInCompany(ctx context.Context, companyID, userID int) (bool, error) {
	var exists bool
	if err := r.conn.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE company_id = $1 AND id = $2)`, companyID, userID).Scan(&exists); err != nil {
		return false, fmt.Errorf("check user company: %w", err)
	}
	return exists, nil
}

func (r *UserRepository) Stats(ctx context.Context, companyID int) (models.AdminStats, error) {
	var stats models.AdminStats
	err := r.conn.QueryRow(ctx, `
		SELECT COUNT(*),
		       COUNT(*) FILTER (WHERE role = 'admin'),
		       COUNT(*) FILTER (WHERE role = 'manager'),
		       COUNT(*) FILTER (WHERE role = 'employee')
		FROM users WHERE company_id = $1
	`, companyID).Scan(&stats.Users, &stats.Admins, &stats.Managers, &stats.Employees)
	if err != nil {
		return models.AdminStats{}, fmt.Errorf("user stats: %w", err)
	}
	return stats, nil
}
