package service

import (
	"wallet_system/internal/entities"
	"wallet_system/internal/storage"
	responses "wallet_system/pkg/errors"
)


func CreateUser(user *entities.Users) (err error) {
	if user.Name == "" || user.Email == "" {
		err = responses.ErrBadRequest
		return 
	}


	err = storage.CreateUser(user)
	if err != nil {
		return err
	}
	return nil
}