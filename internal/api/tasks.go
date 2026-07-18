package api

import (
	"TODO-list/internal/db"
	"TODO-list/internal/model"
	"TODO-list/internal/validation"
	"log"
	"net/http"
)

const maxTasks = 30

func (h *Handler) TasksHandler(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")

	var tasks []*model.TaskDTO
	var err error

	if search != "" {
		date, err := validation.SearchDate(search)

		if err == nil {
			tasks, err = db.GetTasksByDate(h.db, date, maxTasks)
			if err != nil {
				log.Println(err)
				writeBadRequest(w, http.StatusInternalServerError, "Failed to retrieve tasks")
				return
			}
		} else {
			tasks, err = db.GetTasksByKeyword(h.db, search, maxTasks)
			if err != nil {
				log.Println(err)
				writeBadRequest(w, http.StatusInternalServerError, "Failed to retrieve tasks")
				return
			}
		}

	} else {
		tasks, err = db.GetTasks(h.db, maxTasks)
		if err != nil {
			log.Println(err)
			writeBadRequest(w, http.StatusInternalServerError, "Failed to retrieve tasks")
			return
		}
	}

	writeJSON(w, http.StatusOK, model.TasksResp{
		Tasks: tasks,
	})
}
