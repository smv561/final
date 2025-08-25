package main

import (
	"log"
	"net/http"

	"comments/pkg/api"
	"comments/pkg/storage"
)

func main() {
	db, err := storage.New()
	if err != nil {
		log.Fatal(err)
	}

	api := api.New(db)

	log.Println("Comments service запущен на :8082")
	http.ListenAndServe(":8082", api.Router())
}
