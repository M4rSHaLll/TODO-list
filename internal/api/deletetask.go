package api

import (
	"TODO-list/internal/db"
	"log"
	"net/http"
)

func (h *Handler) DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeBadRequest(w, http.StatusBadRequest, "Missing task ID")
		return
	}

	err := db.DeleteTask(h.db, id)
	if err != nil {
		log.Println(err)
		writeBadRequest(w, http.StatusInternalServerError, "Failed to delete task")
		return
	}

	writeJSON(w, http.StatusOK, struct{}{})
}
