package handlers

import (
	"encoding/json"
	"math/rand"
	"net/http"
	"time"
	"url-shortener/internal/models"
	"url-shortener/internal/storage/postgres"
	"url-shortener/internal/storage/redis"
)

type URLHandler struct {
	postgres *postgres.PostgresStore
	redis    *redis.RedisStore
}

func NewURLHandler(pg *postgres.PostgresStore, redis *redis.RedisStore) *URLHandler {
	return &URLHandler{postgres: pg, redis: redis}
}

func (h *URLHandler) CreateShortURL(w http.ResponseWriter, r *http.Request) {
	var url models.URL
	if err := json.NewDecoder(r.Body).Decode(&url); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	url.ShortCode = generateShortCode(6)
	if err := h.postgres.CreateURL(&url); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Кэшируем в Redis на 24 часа
	h.redis.SetURL(url.ShortCode, url, 24*time.Hour)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(url)
}

func (h *URLHandler) RedirectURL(w http.ResponseWriter, r *http.Request) {
	shortCode := r.URL.Path[len("/redirect/"):]

	// Пытаемся получить из кэша
	cachedURL, err := h.redis.GetURLByShortCode(shortCode)
	if err == nil {
		var url models.URL
		json.Unmarshal([]byte(cachedURL), &url)
		h.redis.IncrementCounter(shortCode)
		http.Redirect(w, r, url.OriginalURL, http.StatusFound)
		return
	}

	// Если нет в кэше, ищем в БД
	url, err := h.postgres.GetURLByShortCode(shortCode)
	if err != nil {
		http.Error(w, "URL not found", http.StatusNotFound)
		return
	}

	// Сохраняем в кэш и редиректим
	h.redis.SetURL(shortCode, url, 24*time.Hour)
	h.redis.IncrementCounter(shortCode)
	http.Redirect(w, r, url.OriginalURL, http.StatusFound)
}

func generateShortCode(length int) string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	rand.Seed(time.Now().UnixNano())
	result := make([]byte, length)
	for i := range result {
		result[i] = chars[rand.Intn(len(chars))]
	}
	return string(result)
}
