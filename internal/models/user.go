package models

import "time"

type User struct {
	ID           int
	Email        string
	PasswordHash string
	CompanyID    int
	Role         string
}

type Company struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type RegisterRequest struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	CompanyID int    `json:"company_id"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UserResponse struct {
	ID        int    `json:"id"`
	Email     string `json:"email"`
	CompanyID int    `json:"company_id"`
	Role      string `json:"role"`
}

type UserTasks struct {
	ID          int        `json:"id"`
	CompanyID   int        `json:"company_id"`
	CreatedBy   int        `json:"created_by"`
	AssignedTo  int        `json:"assigned_to"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	Priority    string     `json:"priority"`
	Deadline    *time.Time `json:"deadline,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}
