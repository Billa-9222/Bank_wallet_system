package storage

import (
	"wallet_system/internal/entities"
	"wallet_system/pkg/database"
	responses "wallet_system/pkg/errors"
)

func GetUserByID(id string) (users []entities.Users, err error) {
	db := database.DB()
	rows, err := db.Query("select id, name, email, created_at from users where id = $1 and deleted_at is null", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var user entities.Users
		err = rows.Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	if len(users) == 0 {
		return nil, responses.ErrUserNotFound
	}

	return users, nil
}