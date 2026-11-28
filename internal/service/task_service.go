package service

import (
	"context"
	"strings"
	"task-manager-api/internal/models"
	"time"
)

type TaskUserService struct {
	repo  TaskRepository
	users UserRepository
}

func NewTaskUserService(repo TaskRepository, users UserRepository) *TaskUserService {
	return &TaskUserService{
		repo: repo, users: users,
	}
}

func validateTask(t *models.UserTasks) error {
	title := strings.TrimSpace(t.Title)
	if title == "" || len(title) > 255 {
		return models.ErrInvalidTitle
	}
	desc := strings.TrimSpace(t.Description)
	if desc == "" || len(desc) > 1000 {
		return models.ErrInvalidDescription
	}
	if !isValidStatus(t.Status) {
		return models.ErrInvalidStatus
	}
	if !isValidPriority(t.Priority) {
		return models.ErrInvalidPriority
	}
	if t.AssignedTo <= 0 {
		return models.ErrInvalidAssignee
	}
	t.Title = title
	t.Description = desc
	return nil
}

func isValidStatus(s string) bool {
	switch s {
	case models.StatusTodo, models.StatusInProgress, models.StatusDone, models.StatusCancelled:
		return true
	}
	return false
}

func isValidPriority(p string) bool {
	switch p {
	case models.PriorityLow, models.PriorityMedium, models.PriorityHigh, models.PriorityCritical:
		return true
	}
	return false
}

func (s *TaskUserService) Create(ctx context.Context, userID, companyID int, role string, task models.UserTasks) (models.UserTasks, error) {
	if role != models.RoleManager && role != models.RoleAdmin {
		return models.UserTasks{}, models.ErrForbidden
	}
	if task.Status == "" {
		task.Status = models.StatusTodo
	}
	if task.Priority == "" {
		task.Priority = models.PriorityMedium
	}
	if err := validateTask(&task); err != nil {
		return models.UserTasks{}, err
	}
	if task.Deadline != nil && task.Deadline.Before(time.Now()) {
		return models.UserTasks{}, models.ErrInvalidDeadline
	}
	exists, err := s.users.ExistsInCompany(ctx, companyID, task.AssignedTo)
	if err != nil {
		return models.UserTasks{}, err
	}
	if !exists {
		return models.UserTasks{}, models.ErrInvalidAssignee
	}

	task.CompanyID = companyID
	task.CreatedBy = userID

	id, err := s.repo.CreateTask(ctx,
		task.CompanyID, task.CreatedBy, task.AssignedTo,
		task.Title, task.Description, task.Status, task.Priority, task.Deadline,
	)
	if err != nil {
		return models.UserTasks{}, err
	}

	task.ID = id
	return task, nil
}

func (s *TaskUserService) Search(ctx context.Context, userID, companyID int, role string) ([]models.UserTasks, error) {
	if role == models.RoleEmployee {
		return s.repo.GetAllByUser(ctx, userID)
	}

	return s.repo.GetAllByCompany(ctx, companyID)
}

func (s *TaskUserService) SearchTask(ctx context.Context, userID, companyID int, role string, id int) (models.UserTasks, error) {
	task, err := s.repo.GetByID(ctx, companyID, id)
	if err != nil {
		return models.UserTasks{}, err
	}

	if role == models.RoleEmployee && task.AssignedTo != userID {
		return models.UserTasks{}, models.ErrTaskNotFound
	}

	return task, nil
}

func (s *TaskUserService) Delete(ctx context.Context, userID, companyID int, role string, id int) error {
	if role != models.RoleManager && role != models.RoleAdmin {
		return models.ErrForbidden
	}

	return s.repo.DeleteByID(ctx, companyID, id)

}

func (s *TaskUserService) Update(ctx context.Context, userID, companyID int, role string, id int, task models.UserTasks) error {
	existing, err := s.repo.GetByID(ctx, companyID, id)
	if err != nil {
		return err
	}

	if role == models.RoleEmployee {
		if existing.AssignedTo != userID {
			return models.ErrTaskNotFound
		}

		task.Title = existing.Title
		task.Description = existing.Description
		task.Priority = existing.Priority
		task.AssignedTo = existing.AssignedTo
		task.Deadline = existing.Deadline

		if !isValidStatus(task.Status) {
			return models.ErrInvalidStatus
		}
	} else {
		if err := validateTask(&task); err != nil {
			return err
		}
		exists, err := s.users.ExistsInCompany(ctx, companyID, task.AssignedTo)
		if err != nil {
			return err
		}
		if !exists {
			return models.ErrInvalidAssignee
		}
	}

	return s.repo.UpdateByID(ctx, companyID, id, task)
}
