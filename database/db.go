package database

import (
	"database/sql"
	"log"
)

var DB *sql.DB // глобальная переменная для использования в других файлах

func InitDB() {
	connStr := "user=admin password=secret dbname=reg sslmode=disable"
	var err error
	DB, err = sql.Open("postgres", connStr)
	if err != nil {log.Fatal(err)}

	err = DB.Ping()
	if err != nil {log.Fatal(err)}
	log.Println("Connected to PostgreSQL")
}
