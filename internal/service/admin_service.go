package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"task-manager-api/internal/models"

	"golang.org/x/crypto/bcrypt"
)

type AdminService struct {
	users     UserRepository
	companies CompanyRepository
	tasks     TaskRepository
}

func NewAdminService(users UserRepository, companies CompanyRepository, tasks TaskRepository) *AdminService {
	return &AdminService{users: users, companies: companies, tasks: tasks}
}

func validRole(role string) bool {
	return role == models.RoleAdmin || role == models.RoleManager || role == models.RoleEmployee
}

func (s *AdminService) CreateUser(ctx context.Context, companyID int, req models.CreateUserRequest) (models.UserResponse, error) {
	email, err := validateCredentials(req.Email, req.Password)
	if err != nil {
		return models.UserResponse{}, err
	}
	if !validRole(req.Role) {
		return models.UserResponse{}, models.ErrInvalidRole
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return models.UserResponse{}, fmt.Errorf("hash password: %w", err)
	}
	id, err := s.users.RegisterUser(ctx, email, string(hashed), companyID, req.Role)
	if err != nil {
		return models.UserResponse{}, err
	}
	return models.UserResponse{ID: id, Email: email, CompanyID: companyID, Role: req.Role}, nil
}

func (s *AdminService) UpdateRole(ctx context.Context, companyID, userID int, role string) error {
	if !validRole(role) {
		return models.ErrInvalidRole
	}
	current, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if current.CompanyID != companyID {
		return models.ErrUserNotFound
	}
	if current.Role == models.RoleAdmin && role != models.RoleAdmin {
		count, err := s.users.CountByRole(ctx, companyID, models.RoleAdmin)
		if err != nil {
			return err
		}
		if count <= 1 {
			return models.ErrLastAdmin
		}
	}
	return s.users.UpdateRole(ctx, companyID, userID, role)
}

func (s *AdminService) DeleteUser(ctx context.Context, companyID, actorID, userID int) error {
	if actorID == userID {
		return models.ErrCannotDeleteSelf
	}
	current, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if current.CompanyID != companyID {
		return models.ErrUserNotFound
	}
	if current.Role == models.RoleAdmin {
		count, err := s.users.CountByRole(ctx, companyID, models.RoleAdmin)
		if err != nil {
			return err
		}
		if count <= 1 {
			return models.ErrLastAdmin
		}
	}
	return s.users.DeleteByID(ctx, companyID, userID)
}

func (s *AdminService) Stats(ctx context.Context, companyID int) (models.AdminStats, error) {
	stats, err := s.users.Stats(ctx, companyID)
	if err != nil {
		return models.AdminStats{}, err
	}
	stats.Tasks, err = s.tasks.CountByCompany(ctx, companyID)
	return stats, err
}

func (s *AdminService) Bootstrap(ctx context.Context, companyName, email, password string) error {
	if strings.TrimSpace(email) == "" && password == "" {
		return nil
	}
	if _, err := validateCredentials(email, password); err != nil {
		return fmt.Errorf("invalid bootstrap admin credentials: %w", err)
	}
	if _, err := s.users.GetByEmail(ctx, strings.ToLower(strings.TrimSpace(email))); err == nil {
		return nil
	} else if !errors.Is(err, models.ErrUserNotFound) {
		return err
	}
	companyID, err := s.companies.FindOrCreate(ctx, strings.TrimSpace(companyName))
	if err != nil {
		return err
	}
	_, err = s.CreateUser(ctx, companyID, models.CreateUserRequest{
		Email: email, Password: password, Role: models.RoleAdmin,
	})
	return err
}
