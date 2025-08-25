package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"News/pkg/api"
	"News/pkg/rss"
	"News/pkg/storage"
)

type config struct {
	URLS   []string `json:"rss"`
	Period int      `json:"request_period"`
}

func main() {
	db, err := storage.New()
	if err != nil {
		log.Fatal(err)
	}
	api := api.New(db)

	b, err := os.ReadFile("./config.json")
	if err != nil {
		log.Fatal(err)
	}
	var config config
	err = json.Unmarshal(b, &config)
	if err != nil {
		log.Fatal(err)
	}

	chPosts := make(chan []storage.Post)
	chErrs := make(chan error)
	for _, url := range config.URLS {
		go parseURL(url, chPosts, chErrs, config.Period)
	}

	go func() {
		for posts := range chPosts {
			db.StoreNews(posts)
		}
	}()

	go func() {
		for err := range chErrs {
			log.Println("ошибка:", err)
		}
	}()

	// Запуск на другом порту
	err = http.ListenAndServe(":8081", api.Router())
	if err != nil {
		log.Fatal(err)
	}
}

func parseURL(url string, posts chan<- []storage.Post, errs chan<- error, period int) {
	for {
		news, err := rss.Parse(url)
		if err != nil {
			errs <- err
			continue
		}
		posts <- news
		time.Sleep(time.Minute * time.Duration(period))
	}
}
