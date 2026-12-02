package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/Jeyshen/article-service/internal/model"
	"github.com/google/uuid"
)

type Repository interface {
	CreateAuthor(ctx context.Context, a *model.Author) error
	CreateArticle(ctx context.Context, a *model.Article) error
	AuthorIDsByName(ctx context.Context, name string) ([]string, error)
	ListArticles(ctx context.Context, p model.ListParams, authorIDs []string) ([]model.Article, error)
	UpdateArticle(ctx context.Context, id string, title, body *string) (*model.Article, error)
}

type Service struct {
	repo Repository
}

func New(repo Repository) *Service {
	return &Service{repo: repo}
}

func newID() (string, error) {
	id, err := uuid.NewV7() // urut waktu, ramah untuk index
	if err != nil {
		return "", err
	}
	return id.String(), nil
}

func (s *Service) CreateAuthor(ctx context.Context, name string) (*model.Author, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("%w: name is required", model.ErrValidation)
	}
	id, err := newID()
	if err != nil {
		return nil, err
	}
	a := &model.Author{ID: id, Name: name}
	if err := s.repo.CreateAuthor(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) CreateArticle(ctx context.Context, authorID, title, body string) (*model.Article, error) {
	authorID = strings.TrimSpace(authorID)
	title = strings.TrimSpace(title)
	body = strings.TrimSpace(body)
	switch {
	case authorID == "":
		return nil, fmt.Errorf("%w: author_id is required", model.ErrValidation)
	case title == "":
		return nil, fmt.Errorf("%w: title is required", model.ErrValidation)
	case body == "":
		return nil, fmt.Errorf("%w: body is required", model.ErrValidation)
	}
	id, err := newID()
	if err != nil {
		return nil, err
	}
	a := &model.Article{ID: id, AuthorID: authorID, Title: title, Body: body}
	if err := s.repo.CreateArticle(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}
