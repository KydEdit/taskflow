package service

import (
	"context"
	"task-manager-api/internal/models"
	"time"
)

type UserRepository interface {
	RegisterUser(ctx context.Context, email, password string, companyID int, role string) (int, error)
	GetByEmail(ctx context.Context, email string) (models.User, error)
	GetByID(ctx context.Context, userID int) (models.User, error)
	ListByCompany(ctx context.Context, companyID int) ([]models.UserResponse, error)
	UpdateRole(ctx context.Context, companyID, userID int, role string) error
	DeleteByID(ctx context.Context, companyID, userID int) error
	CountByRole(ctx context.Context, companyID int, role string) (int, error)
	ExistsInCompany(ctx context.Context, companyID, userID int) (bool, error)
	Stats(ctx context.Context, companyID int) (models.AdminStats, error)
}

type CompanyRepository interface {
	EnsureExists(ctx context.Context, companyID int) error
	FindOrCreate(ctx context.Context, name string) (int, error)
}

type TaskRepository interface {
	CreateTask(ctx context.Context, companyID, createdBy, assignedTo int, title, description, status, priority string, deadline *time.Time) (int, error)
	GetAllByUser(ctx context.Context, userID int) ([]models.UserTasks, error)
	GetAllByCompany(ctx context.Context, companyID int) ([]models.UserTasks, error)
	GetByID(ctx context.Context, companyID, id int) (models.UserTasks, error)
	DeleteByID(ctx context.Context, companyID, id int) error
	UpdateByID(ctx context.Context, companyID, id int, task models.UserTasks) error
	CountByCompany(ctx context.Context, companyID int) (int, error)
}
