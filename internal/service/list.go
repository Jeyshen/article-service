package service

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"github.com/Jeyshen/article-service/internal/model"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

func encodeCursor(t time.Time, id string) string {
	raw := t.UTC().Format(time.RFC3339Nano) + "|" + id
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func decodeCursor(s string) (*model.Cursor, error) {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid cursor", model.ErrValidation)
	}
	parts := strings.SplitN(string(b), "|", 2)
	if len(parts) != 2 || parts[1] == "" {
		return nil, fmt.Errorf("%w: invalid cursor", model.ErrValidation)
	}
	t, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return nil, fmt.Errorf("%w: invalid cursor", model.ErrValidation)
	}
	return &model.Cursor{CreatedAt: t, ID: parts[1]}, nil
}

func (s *Service) ListArticles(ctx context.Context, query, author string, limit int, cursor string) (*model.ListResult, error) {
	p := model.ListParams{
		Query:  strings.TrimSpace(query),
		Author: strings.TrimSpace(author),
		Limit:  limit,
	}
	if p.Limit <= 0 {
		p.Limit = defaultLimit
	}
	if p.Limit > maxLimit {
		p.Limit = maxLimit
	}
	if len(p.Query) > 200 {
		return nil, fmt.Errorf("%w: query too long (max 200 chars)", model.ErrValidation)
	}
	if cursor != "" {
		c, err := decodeCursor(cursor)
		if err != nil {
			return nil, err
		}
		p.Cursor = c
	}

	var authorIDs []string
	if p.Author != "" {
		ids, err := s.repo.AuthorIDsByName(ctx, p.Author)
		if err != nil {
			return nil, err
		}
		if len(ids) == 0 {
			return &model.ListResult{Items: []model.Article{}}, nil
		}
		authorIDs = ids
	}

	items, err := s.repo.ListArticles(ctx, p, authorIDs)
	if err != nil {
		return nil, err
	}
	res := &model.ListResult{Items: items}
	if len(items) > p.Limit {
		res.Items = items[:p.Limit]
		last := res.Items[p.Limit-1]
		res.NextCursor = encodeCursor(last.CreatedAt, last.ID)
	}
	return res, nil
}
