package api

import (
	"TODO-list/internal/db"
	"TODO-list/internal/model"
	"TODO-list/internal/validation"
	"net/http"
	"strconv"
	"time"
)

func (h *Handler) UpdateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var taskDTO model.TaskDTO
	var err error

	if err = decoderJSON(r, &taskDTO); err != nil {
		writeBadRequest(w, "Invalid request body")
		return
	}

	if taskDTO.ID == "" {
		writeBadRequest(w, "Missing task ID")
		return
	}

	if err = validation.ValidationTitle(taskDTO.Title); err != nil {
		writeBadRequest(w, err.Error())
		return
	}

	if err = validation.ValidationComment(taskDTO.Comment); err != nil {
		writeBadRequest(w, err.Error())
		return
	}

	now := time.Now()

	if taskDTO.Date == "" {
		taskDTO.Date = now.Format(dateFormat)
	} else {
		taskDTO.Date, err = NearestDate(now, taskDTO.Date, taskDTO.Repeat)
		if err != nil {
			writeBadRequest(w, "Invalid date format")
			return
		}
	}

	id, err := strconv.ParseInt(taskDTO.ID, 10, 64)
	if err != nil {
		writeBadRequest(w, "Invalid id format")
		return
	}

	task := model.Task{
		ID:      id,
		Date:    taskDTO.Date,
		Title:   taskDTO.Title,
		Comment: taskDTO.Comment,
		Repeat:  taskDTO.Repeat,
	}

	err = db.UpdateTask(h.db, &task)
	if err != nil {
		writeBadRequest(w, "Failed to update task")
		return
	}

	writeJSON(w, http.StatusOK, struct{}{})
}
