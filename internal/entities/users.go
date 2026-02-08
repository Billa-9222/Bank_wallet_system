package entities

import (
	"database/sql"
	"time"
)

type Users struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	DeletedAt sql.NullTime `json:"deleted_at"`
}