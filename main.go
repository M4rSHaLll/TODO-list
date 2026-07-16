package main

import (
	"TODO-list/internal/db"
	"TODO-list/internal/router"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

const basicDbPath = "scheduler.db"

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found")
	}

	dbPath := os.Getenv("TODO_DBFILE")
	if dbPath == "" {
		dbPath = basicDbPath
	}

	database, err := db.Init(dbPath)
	if err != nil {
		log.Fatal(err)
	}

	r := router.NewRouter(database)

	host := os.Getenv("TODO_HOST")
	port := os.Getenv("TODO_PORT")

	addr := host + ":" + port

	log.Println("Server started at", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}
