package handler

import (
	"encoding/json"
	"net/http"
	"wallet_system/internal/entities"
	"wallet_system/internal/service"
	responses "wallet_system/pkg/errors"
	httpResponser "wallet_system/pkg/http"
)

func CreateUser(w http.ResponseWriter, r *http.Request) {
	var resp httpResponser.Response
	defer resp.Converter(w)
	
	var user entities.Users

	jsonBody := json.NewDecoder(r.Body)
	err := jsonBody.Decode(&user)
	if err != nil {
		resp.Message = responses.ErrBadRequest.Error()
		return 
	}

	err = service.CreateUser(&user)
	if err != nil {
		resp.Message = err.Error()
		return 
	}
	
	resp.Message = responses.ErrSuccess.Error()
	resp.Payload = user
}