package models

import "errors"

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUserNotFound       = errors.New("user not found")
	ErrTaskNotFound       = errors.New("task not found or access denied")
	ErrInvalidPassword    = errors.New("invalid password")
	ErrInvalidEmail       = errors.New("invalid email")
	ErrInvalidCompanyID   = errors.New("invalid company")
	ErrUserAlreadyExists  = errors.New("user with this email already exists")
	ErrCompanyNotFound    = errors.New("company not found")

	ErrInvalidTitle       = errors.New("invalid title")
	ErrInvalidDescription = errors.New("invalid description")

	ErrInvalidRole      = errors.New("invalid role")
	ErrInvalidStatus    = errors.New("invalid status")
	ErrInvalidPriority  = errors.New("invalid priority")
	ErrInvalidAssignee  = errors.New("invalid assignee")
	ErrForbidden        = errors.New("forbidden")
	ErrInvalidDeadline  = errors.New("invalid deadline")
	ErrLastAdmin        = errors.New("company must have at least one administrator")
	ErrCannotDeleteSelf = errors.New("you cannot delete your own account")
	ErrUserHasTasks     = errors.New("reassign or delete the user's tasks first")
)
