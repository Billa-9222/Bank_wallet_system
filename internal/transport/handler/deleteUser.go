package handler

import (
	"net/http"
	"wallet_system/internal/service"
	responses "wallet_system/pkg/errors"
	httpResponser "wallet_system/pkg/http"
)

func DeleteUser(w http.ResponseWriter, r *http.Request) {
	var resp httpResponser.Response
	defer resp.Converter(w)

	id := r.URL.Query().Get("id")
	if id == "" {
		resp.Message = responses.ErrBadRequest.Error()
		return 
	}

	err := service.DeleteUser(id)
	if err != nil {
		resp.Message = err.Error()
		return 
	}

	resp.Message = responses.ErrSuccess.Error()
}