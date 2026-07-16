package api

import (
	"TODO-list/internal/db"
	"TODO-list/internal/model"
	"TODO-list/internal/validation"
	"net/http"
	"time"
)

func (h *Handler) CreateTaskHandler(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var task model.Task
	var err error

	if err = decoderJSON(r, &task); err != nil {
		writeBadRequest(w, "Invalid request body")
		return
	}

	if err = validation.ValidationTitle(task.Title); err != nil {
		writeBadRequest(w, err.Error())
		return
	}

	if err = validation.ValidationComment(task.Comment); err != nil {
		writeBadRequest(w, err.Error())
		return
	}

	now := time.Now()

	if task.Date == "" {
		task.Date = now.Format(dateFormat)
	} else {
		task.Date, err = NearestDate(now, task.Date, task.Repeat)
		if err != nil {
			writeBadRequest(w, "Invalid date format")
			return
		}
	}

	id, err := db.AddTask(h.db, &task)
	if err != nil {
		writeBadRequest(w, "Failed to create task")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"id": id,
	})
}
