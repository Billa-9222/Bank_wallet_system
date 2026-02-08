package entities

import (
	"time"

	"github.com/google/uuid"
)

type Transactions struct {
	ID uuid.UUID `json:"id"`
	FromAccountID *uuid.UUID `json:"from_account_id"`
	ToAccountID *uuid.UUID `json:"to_account_id"`
	Amount int64 `json:"amount"`
	Type string `json:"tupe"`
	CreatedAt time.Time `json:"created_at"`
}