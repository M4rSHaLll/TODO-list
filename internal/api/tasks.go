package api

import (
	"TODO-list/internal/db"
	"TODO-list/internal/model"
	"net/http"
)

const maxTasks = 30

func (h *Handler) TasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := db.GetTasks(h.db, maxTasks)
	if err != nil {
		writeBadRequest(w, "Failed to retrieve tasks")
		return
	}

	writeJSON(w, http.StatusOK, model.TasksResp{
		Tasks: tasks,
	})
}
