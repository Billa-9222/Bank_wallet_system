package service

import (
	"wallet_system/internal/storage"
	responses "wallet_system/pkg/errors"
)


func DeleteUser(userID string) (err error) {
	if userID == "" {
		return responses.ErrBadRequest
	}

	users, err := storage.GetUserByID(userID)
	if err != nil {
		return err
	}

	if users[0].DeletedAt.Valid {
		return responses.ErrUserAlreadyDeleted
	}

	return storage.DeleteUser(userID)
}