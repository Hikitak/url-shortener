package main

import (
	"fmt"
	"log"
	"net/http"
	"url-shortener/internal/handlers"
	"url-shortener/internal/storage/postgres"
	"url-shortener/internal/storage/redis"
)

func main() {
	pgStore, err := postgres.NewStorage("postgres://user:password@localhost/url_shortener?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	pgStore.Init()

	redisStore, err := redis.NewStorage("localhost:6379")
	if err != nil {
		log.Fatal(err)
	}

	// Инициализация обработчиков
	handler := handlers.NewURLHandler(pgStore, redisStore)

	// Роутинг
	http.HandleFunc("/create", handler.CreateShortURL)
	http.HandleFunc("/redirect/", handler.RedirectURL)

	fmt.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
