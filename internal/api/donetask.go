package api

import (
	"TODO-list/internal/db"
	"TODO-list/internal/model"
	"net/http"
	"strconv"
	"time"
)

func (h *Handler) DoneTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeBadRequest(w, "Missing task ID")
		return
	}

	taskDTO, err := db.GetTaskByID(h.db, id)
	if err != nil {
		writeBadRequest(w, "Failed to retrieve task")
		return
	}

	switch taskDTO.Repeat {
	case "":
		err = db.DeleteTask(h.db, id)
		if err != nil {
			writeBadRequest(w, "Failed to delete task")
			return
		}
	default:
		now := time.Now()
		nextDate, err := NextDate(now, taskDTO.Date, taskDTO.Repeat)
		if err != nil {
			writeBadRequest(w, "Invalid date format")
			return
		}

		idInt, err := strconv.ParseInt(taskDTO.ID, 10, 64)
		if err != nil {
			writeBadRequest(w, "Invalid id format")
			return
		}
		task := model.Task{
			ID:      idInt,
			Date:    nextDate,
			Title:   taskDTO.Title,
			Comment: taskDTO.Comment,
			Repeat:  taskDTO.Repeat,
		}

		err = db.UpdateTask(h.db, &task)
		if err != nil {
			writeBadRequest(w, "Failed to update task")
			return
		}
	}

	writeJSON(w, http.StatusOK, struct{}{})
}
