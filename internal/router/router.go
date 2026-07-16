package router

import (
	"TODO-list/internal/api"
	"database/sql"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func NewRouter(db *sql.DB) http.Handler {
	r := chi.NewRouter()

	h := api.NewHandler(db)
	fs := http.FileServer(http.Dir("./web"))
	r.Handle("/*", fs)
	r.Route("/api", func(r chi.Router) {
		r.Get("/nextdate", h.NextDateHandler)
		r.Post("/task", h.CreateTaskHandler)
		r.Get("/task", h.GetTaskHandler)
		r.Put("/task", h.UpdateTaskHandler)
		r.Get("/tasks", h.TasksHandler)
		r.Post("/task/done", h.DoneTaskHandler)
		r.Delete("/task", h.DeleteTaskHandler)
	})

	return r
}
