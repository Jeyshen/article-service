package model

import (
	"errors"
	"time"
)

var (
	ErrValidation      = errors.New("validation error")
	ErrAuthorNotFound  = errors.New("author not found")
	ErrArticleNotFound = errors.New("article not found")
)

type Author struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Article struct {
	ID        string    `json:"id"`
	AuthorID  string    `json:"author_id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
