package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"task-manager-api/internal/models"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo        UserRepository
	companyRepo CompanyRepository
}

func NewUserService(repo UserRepository, companyRepo CompanyRepository) *UserService {
	return &UserService{
		repo:        repo,
		companyRepo: companyRepo,
	}
}

func (s *UserService) Register(ctx context.Context, req models.RegisterRequest) (models.UserResponse, error) {
	email := strings.TrimSpace(req.Email)

	if len(email) == 0 || len(email) > 255 {
		return models.UserResponse{}, models.ErrInvalidEmail
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return models.UserResponse{}, models.ErrInvalidEmail
	}
	if len(req.Password) < 8 || len(req.Password) > 72 {
		return models.UserResponse{}, models.ErrInvalidPassword
	}
	if req.CompanyID <= 0 {
		return models.UserResponse{}, models.ErrInvalidCompanyID
	}
	if err := s.companyRepo.EnsureExists(ctx, req.CompanyID); err != nil {
		return models.UserResponse{}, fmt.Errorf("validate company: %w", err)
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return models.UserResponse{}, err
	}

	role := models.RoleEmployee

	id, err := s.repo.RegisterUser(ctx, email, string(hashed), req.CompanyID, role)
	if err != nil {
		return models.UserResponse{}, err
	}

	return models.UserResponse{
		ID:        id,
		Email:     email,
		CompanyID: req.CompanyID,
		Role:      role,
	}, nil
}

func (s *UserService) Login(ctx context.Context, email, password string) (models.UserResponse, error) {
	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, models.ErrUserNotFound) {
			return models.UserResponse{}, models.ErrInvalidCredentials
		}
		return models.UserResponse{}, fmt.Errorf("get user: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return models.UserResponse{}, models.ErrInvalidCredentials
	}

	return models.UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		CompanyID: user.CompanyID,
		Role:      user.Role,
	}, nil
}

func (s *UserService) Me(ctx context.Context, userID int) (models.UserResponse, error) {
	user, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, models.ErrUserNotFound) {
			return models.UserResponse{}, models.ErrUserNotFound
		}
		return models.UserResponse{}, fmt.Errorf("get user: %w", err)
	}

	return models.UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		CompanyID: user.CompanyID,
		Role:      user.Role,
	}, nil
}
