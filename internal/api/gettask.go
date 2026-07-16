package api

import (
	"TODO-list/internal/db"
	"net/http"
)

func (h *Handler) GetTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeBadRequest(w, "Missing task ID")
		return
	}

	task, err := db.GetTaskByID(h.db, id)
	if err != nil {
		writeBadRequest(w, "Failed to retrieve task")
		return
	}

	writeJSON(w, http.StatusOK, task)
}
