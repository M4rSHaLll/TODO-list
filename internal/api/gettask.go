package api

import (
	"TODO-list/internal/db"
	"log"
	"net/http"
)

func (h *Handler) GetTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeBadRequest(w, http.StatusBadRequest, "Missing task ID")
		return
	}

	task, err := db.GetTaskByID(h.db, id)
	if err != nil {
		log.Println(err)
		writeBadRequest(w, http.StatusInternalServerError, "Failed to retrieve task")
		return
	}

	writeJSON(w, http.StatusOK, task)
}
