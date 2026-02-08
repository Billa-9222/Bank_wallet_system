package storage

import (
	"wallet_system/internal/entities"
	"wallet_system/pkg/database"
	responses "wallet_system/pkg/errors"

	"github.com/lib/pq"
)

func CreateUser(user *entities.Users) (err error) {
	 db := database.DB()
	 
	 query := `insert into users(name, email) values($1, $2) returning id, created_at`
	 
	 err = db.QueryRow(query, user.Name, user.Email).Scan(&user.ID, &user.CreatedAt)
	 
	 if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" {
				return responses.ErrEmailAlreadyExists
			}
		}
		return err
	 }

	 return nil

}