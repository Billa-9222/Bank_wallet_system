package handler

import (
	"net/http"
	"strconv"
	"wallet_system/internal/entities"
	"wallet_system/internal/service"
	responses "wallet_system/pkg/errors"
	httpResponser "wallet_system/pkg/http"
)

func GetUser(w http.ResponseWriter, r *http.Request) {
	var resp  httpResponser.Response 
	defer resp.Converter(w)

	var user entities.Users
	var err error

	user.ID = r.URL.Query().Get("id")
	user.Name = r.URL.Query().Get("name")
	user.Email = r.URL.Query().Get("email")

	limit := 10
	offset := 0

	l := r.URL.Query().Get("limit")
	if l != "" {
		limit, err = strconv.Atoi(l)
		if err != nil {
			resp.Message = responses.ErrBadRequest.Error()
			return
		}
	}

	o := r.URL.Query().Get("offset")
	if o != "" {
		offset, err = strconv.Atoi(o)
		if err != nil {
			resp.Message = responses.ErrBadRequest.Error()
			return 
		}
	}

	users, err := service.GetUsers(user, limit, offset)
	if err != nil {
		resp.Message = err.Error()
		return
	}

	resp.Message = responses.ErrSuccess.Error()
	resp.Payload = users

}