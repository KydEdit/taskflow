package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"task-manager-api/internal/models"
)

type taskRepoStub struct {
	created bool
	task    models.UserTasks
}

func (r *taskRepoStub) CreateTask(_ context.Context, companyID, createdBy, assignedTo int, title, description, status, priority string, deadline *time.Time) (int, error) {
	r.created = true
	return 9, nil
}
func (r *taskRepoStub) GetAllByUser(context.Context, int) ([]models.UserTasks, error) {
	return nil, nil
}
func (r *taskRepoStub) GetAllByCompany(context.Context, int) ([]models.UserTasks, error) {
	return nil, nil
}
func (r *taskRepoStub) GetByID(context.Context, int, int) (models.UserTasks, error) {
	return r.task, nil
}
func (r *taskRepoStub) DeleteByID(context.Context, int, int) error                   { return nil }
func (r *taskRepoStub) UpdateByID(context.Context, int, int, models.UserTasks) error { return nil }
func (r *taskRepoStub) CountByCompany(context.Context, int) (int, error)             { return 0, nil }

type userRepoStub struct{ exists bool }

func (r *userRepoStub) RegisterUser(context.Context, string, string, int, string) (int, error) {
	return 0, nil
}
func (r *userRepoStub) GetByEmail(context.Context, string) (models.User, error) {
	return models.User{}, nil
}
func (r *userRepoStub) GetByID(context.Context, int) (models.User, error) { return models.User{}, nil }
func (r *userRepoStub) ListByCompany(context.Context, int) ([]models.UserResponse, error) {
	return nil, nil
}
func (r *userRepoStub) UpdateRole(context.Context, int, int, string) error      { return nil }
func (r *userRepoStub) DeleteByID(context.Context, int, int) error              { return nil }
func (r *userRepoStub) CountByRole(context.Context, int, string) (int, error)   { return 0, nil }
func (r *userRepoStub) ExistsInCompany(context.Context, int, int) (bool, error) { return r.exists, nil }
func (r *userRepoStub) Stats(context.Context, int) (models.AdminStats, error) {
	return models.AdminStats{}, nil
}

func TestTaskCreateHonorsRolesAndCompanyAssignee(t *testing.T) {
	repo := &taskRepoStub{}
	users := &userRepoStub{exists: true}
	svc := NewTaskUserService(repo, users)
	task := models.UserTasks{Title: "  Release  ", Description: "  Ship it  ", AssignedTo: 4}
	created, err := svc.Create(context.Background(), 2, 7, models.RoleManager, task)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if !repo.created || created.ID != 9 || created.Status != models.StatusTodo || created.Priority != models.PriorityMedium {
		t.Fatalf("unexpected created task: %+v", created)
	}
	if _, err := svc.Create(context.Background(), 2, 7, models.RoleEmployee, task); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("employee create error = %v", err)
	}
	users.exists = false
	if _, err := svc.Create(context.Background(), 2, 7, models.RoleAdmin, task); !errors.Is(err, models.ErrInvalidAssignee) {
		t.Fatalf("cross-company assignee error = %v", err)
	}
}

func TestEmployeeCanOnlyChangeOwnTaskStatus(t *testing.T) {
	repo := &taskRepoStub{task: models.UserTasks{ID: 3, CompanyID: 7, AssignedTo: 2, Title: "Task", Description: "Description", Status: models.StatusTodo, Priority: models.PriorityMedium}}
	svc := NewTaskUserService(repo, &userRepoStub{exists: true})
	if err := svc.Update(context.Background(), 2, 7, models.RoleEmployee, 3, models.UserTasks{Status: models.StatusDone}); err != nil {
		t.Fatalf("Update own task: %v", err)
	}
	if err := svc.Update(context.Background(), 8, 7, models.RoleEmployee, 3, models.UserTasks{Status: models.StatusDone}); !errors.Is(err, models.ErrTaskNotFound) {
		t.Fatalf("Update чужой task error = %v", err)
	}
}
