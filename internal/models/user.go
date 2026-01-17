package models

import "time"

type User struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Email         string    `json:"email"`
	PasswordHash  string    `json:"-"` // Never send in JSON
	StreetAddress string    `json:"streetAddress"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

// UserRegistration is for incoming registration requests
type UserRegistration struct {
	Name          string `json:"name" binding:"required"`
	Email         string `json:"email" binding:"required,email"`
	Password      string `json:"password" binding:"required,min=8"`
	StreetAddress string `json:"streetAddress" binding:"required"`
}

// UserUpdate is for updating user information
type UserUpdate struct {
	Name          string `json:"name" binding:"required"`
	StreetAddress string `json:"streetAddress" binding:"required"`
}

// UserResponse includes HATEOAS links
type UserResponse struct {
	User
	Links map[string]Link `json:"_links"`
}

type Link struct {
	Href   string `json:"href"`
	Method string `json:"method,omitempty"`
}
