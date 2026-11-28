package repository

import (
	"context"
	"errors"
	"fmt"
	"task-manager-api/internal/models"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskRepository struct {
	conn *pgxpool.Pool
}

func NewTaskRepository(conn *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{
		conn: conn,
	}
}

func scanTask(row pgx.Row) (models.UserTasks, error) {
	var t models.UserTasks
	err := row.Scan(
		&t.ID, &t.CompanyID, &t.CreatedBy, &t.AssignedTo,
		&t.Title, &t.Description, &t.Status, &t.Priority,
		&t.Deadline, &t.CreatedAt, &t.UpdatedAt,
	)
	return t, err
}

const taskColumns = `
	id, company_id, created_by, assigned_to,
	title, description, status, priority,
	deadline, created_at, updated_at
`

func (r *TaskRepository) CreateTask(
	ctx context.Context,
	companyID, createdBy, assignedTo int,
	title, description, status, priority string,
	deadline *time.Time,
) (int, error) {
	var id int

	err := r.conn.QueryRow(
		ctx,
		`
		INSERT INTO tasks (company_id, created_by, assigned_to, title, description, status, priority, deadline)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id
		`,
		companyID, createdBy, assignedTo, title, description, status, priority, deadline,
	).Scan(&id)

	if err != nil {
		return 0, fmt.Errorf("create task: %w", err)
	}

	return id, nil
}

func (r *TaskRepository) GetAllByUser(ctx context.Context, userID int) ([]models.UserTasks, error) {
	rows, err := r.conn.Query(
		ctx,
		`
		SELECT `+taskColumns+` 
		FROM tasks 
		WHERE assigned_to = $1
		ORDER BY created_at DESC
		`, userID,
	)

	if err != nil {
		return nil, fmt.Errorf("list user tasks: %w", err)
	}

	defer rows.Close()

	var tasks []models.UserTasks

	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}

	return tasks, rows.Err()
}

func (r *TaskRepository) GetAllByCompany(ctx context.Context, companyID int) ([]models.UserTasks, error) {
	rows, err := r.conn.Query(
		ctx,
		`
		SELECT `+taskColumns+` 
		FROM tasks 
		WHERE company_id = $1 
		ORDER BY created_at DESC
		`, companyID,
	)

	if err != nil {
		return nil, fmt.Errorf("list company tasks: %w", err)
	}

	defer rows.Close()

	var tasks []models.UserTasks

	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}

	return tasks, rows.Err()
}

func (r *TaskRepository) GetByID(ctx context.Context, companyID, id int) (models.UserTasks, error) {
	row := r.conn.QueryRow(
		ctx,
		`
		SELECT `+taskColumns+` 
		FROM tasks 
		WHERE id = $1 AND company_id = $2
		`, id, companyID,
	)

	t, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.UserTasks{}, models.ErrTaskNotFound
		}
		return models.UserTasks{}, fmt.Errorf("get task: %w", err)
	}

	return t, nil
}

func (r *TaskRepository) DeleteByID(ctx context.Context, companyID, id int) error {
	tag, err := r.conn.Exec(
		ctx,
		`
		DELETE FROM tasks 
		WHERE id = $1 AND company_id = $2
		`, id, companyID,
	)

	if err != nil {
		return fmt.Errorf("delete task: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return models.ErrTaskNotFound
	}

	return nil
}

func (r *TaskRepository) UpdateByID(ctx context.Context, companyID, id int, task models.UserTasks) error {
	tag, err := r.conn.Exec(
		ctx,
		`
		UPDATE tasks
		SET title = $1, description = $2, status = $3, priority = $4,
		    assigned_to = $5, deadline = $6
		WHERE id = $7 AND company_id = $8
		`,
		task.Title, task.Description, task.Status, task.Priority,
		task.AssignedTo, task.Deadline,
		id, companyID,
	)

	if err != nil {
		return fmt.Errorf("update task: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return models.ErrTaskNotFound
	}

	return nil
}

func (r *TaskRepository) CountByCompany(ctx context.Context, companyID int) (int, error) {
	var count int
	if err := r.conn.QueryRow(ctx, `SELECT COUNT(*) FROM tasks WHERE company_id = $1`, companyID).Scan(&count); err != nil {
		return 0, fmt.Errorf("count tasks: %w", err)
	}
	return count, nil
}
