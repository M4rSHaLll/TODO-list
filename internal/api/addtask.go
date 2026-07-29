package api

import (
	"TODO-list/internal/db"
	"TODO-list/internal/model"
	"TODO-list/internal/validation"
	"log"
	"net/http"
	"time"
)

func (h *Handler) CreateTaskHandler(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var task model.Task
	var err error

	if err = decoderJSON(r, &task); err != nil {
		log.Println(err)
		writeBadRequest(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err = validation.Title(task.Title); err != nil {
		log.Println(err)
		writeBadRequest(w, http.StatusBadRequest, "Invalid title")
		return
	}

	if err = validation.Comment(task.Comment); err != nil {
		log.Println(err)
		writeBadRequest(w, http.StatusBadRequest, "Invalid comment")
		return
	}

	now := time.Now()

	if task.Date == "" {
		task.Date = now.Format(dateFormat)
	} else {
		task.Date, err = NearestDate(now, task.Date, task.Repeat)
		if err != nil {
			log.Println(err)
			writeBadRequest(w, http.StatusBadRequest, "Invalid date format")
			return
		}
	}

	id, err := db.AddTask(h.db, &task)
	if err != nil {
		log.Println(err)
		writeBadRequest(w, http.StatusInternalServerError, "Failed to create task")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"id": id,
	})
}
