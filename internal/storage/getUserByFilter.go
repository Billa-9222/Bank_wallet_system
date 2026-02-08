package storage

import (
	"strconv"
	"wallet_system/internal/entities"
	"wallet_system/pkg/database"
	responses "wallet_system/pkg/errors"
)

func GetUserByFilters(name, email string, limit, offset int) (users []entities.Users, err error) {
	db := database.DB()

	query := "select id, name, email, created_at from users where 1=1 and deleted_at is null"
	var userInfo []interface{}
	i := 1

	if name != "" {
		query += " and name ILIKE $" + strconv.Itoa(i)
		userInfo = append(userInfo, name)
		i++
	}

	if email != "" {
		query += " and email ILIKE $" + strconv.Itoa(i)
		userInfo = append(userInfo, email)
		i++
	}

	query += " limit $" + strconv.Itoa(i) + " offset $" + strconv.Itoa(i+1)
	userInfo = append(userInfo, limit, offset)

	rows, err := db.Query(query, userInfo...)
	if err != nil {
		return nil, err
	}

	for rows.Next(){
		var user entities.Users
		rows.Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt)
		users = append(users, user)
	}

	if len(users) == 0 {
		return nil, responses.ErrUserNotFound
	}

	return users, nil

}
