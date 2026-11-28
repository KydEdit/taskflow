package handler

import (
	"context"
	"task-manager-api/internal/models"
)

type UserService interface {
	Login(ctx context.Context, email, password string) (models.UserResponse, error)
	Me(ctx context.Context, userID int) (models.UserResponse, error)
	Register(ctx context.Context, req models.RegisterRequest) (models.UserResponse, error)
	List(ctx context.Context, companyID int) ([]models.UserResponse, error)
}

type AdminService interface {
	CreateUser(ctx context.Context, companyID int, req models.CreateUserRequest) (models.UserResponse, error)
	UpdateRole(ctx context.Context, companyID, userID int, role string) error
	DeleteUser(ctx context.Context, companyID, actorID, userID int) error
	Stats(ctx context.Context, companyID int) (models.AdminStats, error)
}

type AuthService interface {
	GenerateToken(userID, companyID int, role string) (string, error)
	ParseToken(tokenString string) (int, int, string, error)
}

type TaskService interface {
	Create(ctx context.Context, userID, companyID int, role string, task models.UserTasks) (models.UserTasks, error)
	Delete(ctx context.Context, userID, companyID int, role string, id int) error
	Search(ctx context.Context, userID, companyID int, role string) ([]models.UserTasks, error)
	SearchTask(ctx context.Context, userID, companyID int, role string, id int) (models.UserTasks, error)
	Update(ctx context.Context, userID, companyID int, role string, id int, task models.UserTasks) error
}
