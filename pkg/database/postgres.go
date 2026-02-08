package database

import (
	"database/sql"
	"os"
)

var db *sql.DB

func DB() *sql.DB {
	if db != nil {
		return db
	}

	st := os.Getenv("DATABASE_URL")
	if st == "" {
		panic("DATABASE_URL is not set")
	}

	var err error 
	db, err = sql.Open("postgres", st)
	if err != nil {
		panic(err)
	}

	return db
}