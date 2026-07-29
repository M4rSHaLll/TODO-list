package api

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
)

const dateFormat = "20060102"

type Handler struct {
	db *sql.DB
}

func NewHandler(db *sql.DB) *Handler {
	return &Handler{
		db: db,
	}
}

func decoderJSON(r *http.Request, data interface{}) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	return decoder.Decode(data)
}

func writeJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")

	body, err := json.Marshal(data)
	if err != nil {
		log.Println(err)
		writeBadRequest(w, http.StatusBadRequest, "Failed to encode response")
		return
	}

	w.WriteHeader(statusCode)
	w.Write(body)
}

func writeBadRequest(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	w.Write([]byte(`{"error": "` + message + `"}`))
}
