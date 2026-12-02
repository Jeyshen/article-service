package handler

import "net/http"

func (h *Handler) updateArticle(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title *string `json:"title"`
		Body  *string `json:"body"`
	}
	if !decode(w, r, &req) {
		return
	}
	a, err := h.svc.UpdateArticle(r.Context(), r.PathValue("id"), req.Title, req.Body)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}
