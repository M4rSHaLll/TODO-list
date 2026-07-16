package api

import (
	"TODO-list/internal/db"
	"net/http"
)

func (h *Handler) DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeBadRequest(w, "Missing task ID")
		return
	}

	err := db.DeleteTask(h.db, id)
	if err != nil {
		writeBadRequest(w, "Failed to delete task")
		return
	}

	writeJSON(w, http.StatusOK, struct{}{})
}
