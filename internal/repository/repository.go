package repository

import (
	"context"
	"errors"

	"github.com/Jeyshen/article-service/internal/model"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) CreateAuthor(ctx context.Context, a *model.Author) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO authors (id, name) VALUES ($1, $2)`, a.ID, a.Name)
	return err
}

func (r *Repository) CreateArticle(ctx context.Context, a *model.Article) error {
	err := r.pool.QueryRow(ctx,
		`INSERT INTO articles (id, author_id, title, body)
		 VALUES ($1, $2, $3, $4)
		 RETURNING created_at, updated_at`,
		a.ID, a.AuthorID, a.Title, a.Body,
	).Scan(&a.CreatedAt, &a.UpdatedAt)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" { // foreign key violation
		return model.ErrAuthorNotFound
	}
	return err
}
