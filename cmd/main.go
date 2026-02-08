package main

import (
	"fmt"
	"net/http"
	"wallet_system/internal/transport/router"
	"wallet_system/pkg/database"

	_ "github.com/lib/pq"
)

func main() {
	db := database.DB()
	defer db.Close()

	fmt.Println("listening localhost:2026")
	http.ListenAndServe("localhost:2026", router.AllRoutes())
}