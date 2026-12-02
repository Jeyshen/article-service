package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/Jeyshen/article-service/internal/model"
	"github.com/Jeyshen/article-service/internal/service"
)

type Handler struct {
	svc *service.Service
}

func New(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /authors", h.createAuthor)
	mux.HandleFunc("POST /articles", h.createArticle)
	mux.HandleFunc("GET /articles", h.listArticles)
	mux.HandleFunc("PATCH /articles/{id}", h.updateArticle)
	return mux
}

func (h *Handler) createAuthor(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if !decode(w, r, &req) {
		return
	}
	a, err := h.svc.CreateAuthor(r.Context(), req.Name)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, a)
}

func (h *Handler) createArticle(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AuthorID string `json:"author_id"`
		Title    string `json:"title"`
		Body     string `json:"body"`
	}
	if !decode(w, r, &req) {
		return
	}
	a, err := h.svc.CreateArticle(r.Context(), req.AuthorID, req.Title, req.Body)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, a)
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, model.ErrValidation):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	case errors.Is(err, model.ErrAuthorNotFound):
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "author not found"})
	case errors.Is(err, model.ErrArticleNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "article not found"})
	default:
		log.Printf("internal error: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
	}
}
