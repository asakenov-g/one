package pgsql

import (
	"database/sql"
	"log"
)

// DSN можно передавать через env (os.Getenv) или config пакет
func Connect(dsn string) *sql.DB {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("Not to connect to database pgsql:", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal("Failed ping pgsql:", err)
	}

	return db
}
