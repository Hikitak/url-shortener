package postgres

import (
	"database/sql"
	"url-shortener/internal/models"
)

type PostgresStore struct {
	db *sql.DB
}

func NewStorage(connStr string) (*PostgresStore, error) {
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}
	return &PostgresStore{db: db}, nil
}

func (s *PostgresStore) Init() error {
	query := `
	CREATE TABLE IF NOT EXISTS urls (
		id SERIAL PRIMARY KEY,
		original_url TEXT NOT NULL,
		short_code VARCHAR(10) UNIQUE NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		click_count INT DEFAULT 0
	)`
	_, err := s.db.Exec(query)
	return err
}

func (s *PostgresStore) CreateURL(url *models.URL) error {
	query := `
	INSERT INTO urls (original_url, short_code)
	VALUES ($1, $2) RETURNING id, created_at`
	return s.db.QueryRow(query, url.OriginalURL, url.ShortCode).Scan(&url.ID, &url.CreatedAt)
}

func (s *PostgresStore) GetURLByShortCode(shortCode string) (*models.URL, error) {
	query := `SELECT id, original_url, short_code, created_at, click_count FROM urls WHERE short_code = $1`
	url := &models.URL{}
	err := s.db.QueryRow(query, shortCode).Scan(
		&url.ID,
		&url.OriginalURL,
		&url.ShortCode,
		&url.CreatedAt,
		&url.ClickCount,
	)
	return url, err
}

func (s *PostgresStore) IncrementClickCount(id int) error {
	query := `UPDATE urls SET click_count = click_count + 1 WHERE id = $1`
	_, err := s.db.Exec(query, id)
	return err
}
