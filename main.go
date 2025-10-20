package main

import (
	"database/sql"
	"gc1/app/api"
	"log"
	"net/http"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dsn := os.Getenv("MYSQL_URL") // e.g. user:pass@tcp(host:3306)/dbname?parseTime=true
	if dsn == "" {
		log.Fatal("MYSQL_URL is empty")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("open db:", err)
	}
	if err := db.Ping(); err != nil {
		log.Fatal("ping db:", err)
	}
	log.Println("DB connected")

	router := api.NewRouter(db)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("server on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, router))
}
