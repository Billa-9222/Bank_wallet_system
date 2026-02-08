package router

import (
	"wallet_system/internal/transport/handler"
	"wallet_system/internal/transport/mw"

	"github.com/gorilla/mux"
)

func AllRoutes() *mux.Router {
	router := mux.NewRouter()

	router.Use(mw.CORS)

	router.HandleFunc("/users", handler.CreateUser).Methods("POST")
	router.HandleFunc("/users", handler.GetUser).Methods("GET")
	router.HandleFunc("/users", handler.UpdateUser).Methods("PUT")
	router.HandleFunc("/users", handler.DeleteUser).Methods("DELETE")
	return router
}