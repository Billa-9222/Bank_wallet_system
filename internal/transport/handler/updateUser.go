package handler

import (
	"encoding/json"
	"net/http"
	"wallet_system/internal/entities"
	"wallet_system/internal/service"
	responses "wallet_system/pkg/errors"
	httpResponser "wallet_system/pkg/http"
)

func UpdateUser(w http.ResponseWriter, r *http.Request) {
	var resp httpResponser.Response
	defer resp.Converter(w)

	var user entities.Users

	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		resp.Message = responses.ErrBadRequest.Error()
		return 
	}

	err = service.UpdateUser(&user)
	if err != nil {
		resp.Message = err.Error()
		return 
	}

	resp.Message = responses.ErrSuccess.Error()
	resp.Payload = user
}