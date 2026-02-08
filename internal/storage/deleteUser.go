package storage

import "wallet_system/pkg/database"

func DeleteUser(userID string) (err error) {
	db := database.DB()

	_, err = db.Exec("update users set deleted_at = now() where id = $1 and deleted_at is null", userID)
	return err
}