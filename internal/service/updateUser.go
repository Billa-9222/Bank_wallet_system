package service

import (
	"wallet_system/internal/entities"
	"wallet_system/internal/storage"
	responses "wallet_system/pkg/errors"
)


func UpdateUser(user *entities.Users) (err error) {

	users, err := storage.GetUserByID(user.ID)
	if err != nil {
		return responses.ErrUserNotFound
	}
	prev := users[0]

	if user.Name == "" {
		user.Name = prev.Name
	}

	if user.Email == ""{
		user.Email= prev.Email
	}

	if user.Name== prev.Name && user.Email == prev.Email {
		return responses.ErrBadRequest
	}

	if user.Email != prev.Email {
		exists, err := storage.CheckUserExists(user.Email)
		if err != nil {
			return err
		}
		if exists {
			return responses.ErrEmailAlreadyExists
		}
	}
	return storage.UpdateUser(user)
}