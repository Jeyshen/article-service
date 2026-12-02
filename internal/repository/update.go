package repository

import (
	"context"
	"errors"

	"github.com/Jeyshen/article-service/internal/model"
	"github.com/jackc/pgx/v5"
)

// UpdateArticle mengubah title dan/atau body. Field nil tidak diubah. created_at tidak disentuh.
func (r *Repository) UpdateArticle(ctx context.Context, id string, title, body *string) (*model.Article, error) {
	var a model.Article
	err := r.pool.QueryRow(ctx,
		`UPDATE articles
		 SET title = COALESCE($2, title),
		     body = COALESCE($3, body),
		     updated_at = now()
		 WHERE id = $1
		 RETURNING id, author_id, title, body, created_at, updated_at`,
		id, title, body,
	).Scan(&a.ID, &a.AuthorID, &a.Title, &a.Body, &a.CreatedAt, &a.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, model.ErrArticleNotFound
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}
