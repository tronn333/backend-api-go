// Package models defines the domain entities and request/response DTOs shared
// across the application.
package models

// Claims holds the JWT claims
type Claims struct {
	UserID int    `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
}
