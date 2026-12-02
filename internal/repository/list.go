package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/Jeyshen/article-service/internal/model"
)

func (r *Repository) AuthorIDsByName(ctx context.Context, name string) ([]string, error) {
	rows, err := r.pool.Query(ctx, `SELECT id FROM authors WHERE name = $1`, name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// ListArticles mengambil limit+1 baris agar service tahu apakah masih ada halaman berikutnya.
func (r *Repository) ListArticles(ctx context.Context, p model.ListParams, authorIDs []string) ([]model.Article, error) {
	var args []any
	add := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}

	var conds []string
	if p.Query != "" {
		q := add(p.Query)
		conds = append(conds, fmt.Sprintf(
			`search_vec @@ (websearch_to_tsquery('simple', %[1]s::text) || websearch_to_tsquery('indonesian', %[1]s::text) || websearch_to_tsquery('english', %[1]s::text))`, q))
	}
	if p.Cursor != nil {
		t := add(p.Cursor.CreatedAt)
		i := add(p.Cursor.ID)
		conds = append(conds, fmt.Sprintf("(created_at, id) < (%s, %s)", t, i))
	}
	limit := add(p.Limit + 1)

	var sql string
	if p.Author != "" {
		// Satu subquery LATERAL per author id: setiap id hanya membaca limit+1 entri index,
		// jadi author raksasa tidak membuat query lambat.
		ids := add(authorIDs)
		conds = append([]string{"author_id = u.uid"}, conds...)
		sql = fmt.Sprintf(`SELECT a.id, a.author_id, a.title, a.body, a.created_at, a.updated_at
FROM unnest(%s::text[]) AS u(uid)
CROSS JOIN LATERAL (
  SELECT id, author_id, title, body, created_at, updated_at
  FROM articles
  WHERE %s
  ORDER BY created_at DESC, id DESC
  LIMIT %s
) a
ORDER BY a.created_at DESC, a.id DESC
LIMIT %s`, ids, strings.Join(conds, " AND "), limit, limit)
	} else {
		where := ""
		if len(conds) > 0 {
			where = "WHERE " + strings.Join(conds, " AND ")
		}
		sql = fmt.Sprintf(`SELECT id, author_id, title, body, created_at, updated_at
FROM articles
%s
ORDER BY created_at DESC, id DESC
LIMIT %s`, where, limit)
	}

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.Article, 0, p.Limit+1)
	for rows.Next() {
		var a model.Article
		if err := rows.Scan(&a.ID, &a.AuthorID, &a.Title, &a.Body, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, a)
	}
	return items, rows.Err()
}
