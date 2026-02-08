package service

import (
	"wallet_system/internal/entities"
	"wallet_system/internal/storage"
)

func GetUsers(user entities.Users, limit, offset int) (users []entities.Users, err error){
	if user.ID != ""{
		return storage.GetUserByID(user.ID)
	}

	if user.Name != "" || user.Email != "" {
		return storage.GetUserByFilters(user.Name, user.Email,limit, offset)
	}

	return storage.GetAllUsers(limit, offset)

}