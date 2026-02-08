package storage

import (
	"database/sql"
	"wallet_system/internal/entities"
	"wallet_system/pkg/database"
	responses "wallet_system/pkg/errors"
)

func UpdateUser(user *entities.Users) (err error)  {
	db := database.DB()

	err = db.QueryRow("update users set name=$1, email=$2 where id=$3 and deleted_at is null returning id, name, email, created_at, deleted_at",user.Name, user.Email, user.ID).Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt)
	if err == sql.ErrNoRows{
		return responses.ErrUserNotFound
	}

	return err 
	
}