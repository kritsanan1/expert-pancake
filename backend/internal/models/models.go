package models

import "time"

type Role string

const (
    RoleAdmin   Role = "admin"
    RoleUser    Role = "user"
    RoleCompany Role = "company"
)

type User struct {
    ID        int64     `json:"id"`
    Email     string    `json:"email"`
    Password  string    `json:"-"`
    Role      Role      `json:"role"`
    CompanyID *int64    `json:"company_id,omitempty"`
    CreatedAt time.Time `json:"created_at"`
}

type Vehicle struct {
    ID          int64     `json:"id"`
    OwnerUserID *int64    `json:"owner_user_id,omitempty"`
    CompanyID   *int64    `json:"company_id,omitempty"`
    Plate       string    `json:"plate"`
    Make        string    `json:"make"`
    Model       string    `json:"model"`
    Year        int       `json:"year"`
    CreatedAt   time.Time `json:"created_at"`
}

