package storage

import "wallet_system/pkg/database"

func CheckUserExists(userID string) (exists bool, err error) {
	db := database.DB()

	err = db.QueryRow("select exists (select 1 from users where id = $1)", userID).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}