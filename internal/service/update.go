package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/Jeyshen/article-service/internal/model"
)

func (s *Service) UpdateArticle(ctx context.Context, id string, title, body *string) (*model.Article, error) {
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", model.ErrValidation)
	}
	if title == nil && body == nil {
		return nil, fmt.Errorf("%w: provide title and/or body", model.ErrValidation)
	}
	if title != nil {
		t := strings.TrimSpace(*title)
		if t == "" {
			return nil, fmt.Errorf("%w: title must not be empty", model.ErrValidation)
		}
		title = &t
	}
	if body != nil {
		b := strings.TrimSpace(*body)
		if b == "" {
			return nil, fmt.Errorf("%w: body must not be empty", model.ErrValidation)
		}
		body = &b
	}
	return s.repo.UpdateArticle(ctx, id, title, body)
}
