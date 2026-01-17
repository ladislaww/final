package main

import (
	"log"
	"net/http"
	"os"

	"final/pkg/db"
	"final/pkg/api" 
)

func main() {

	dbFile := "../scheduler.db" 
	if env := os.Getenv("TODO_DBFILE"); env != "" {
		dbFile = env
	}

	
	if err := db.Init(dbFile); err != nil {
		log.Fatal("Failed to initialize DB:", err)
	}
	defer db.Close()

	api.Init()


	port := "7540"
	if env := os.Getenv("TODO_PORT"); env != "" {
		port = env
	}

	webDir := "./web"
	http.Handle("/", http.FileServer(http.Dir(webDir)))

	log.Println("Server started on port", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}