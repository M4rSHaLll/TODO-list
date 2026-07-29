package db

import (
	"TODO-list/internal/model"
	"database/sql"
	"os"

	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE scheduler (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	date CHAR(8) NOT NULL DEFAULT "",
	title VARCHAR(255) NOT NULL DEFAULT "",
    comment TEXT NOT NULL DEFAULT "",
    repeat VARCHAR(128) NOT NULL DEFAULT ""
);

CREATE INDEX idx_scheduler_date ON scheduler(date);`

func Init(dbFile string) (*sql.DB, error) {
	_, err := os.Stat(dbFile)

	var install bool
	if err != nil {
		install = true
	}
	var db *sql.DB

	db, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return nil, err
	}
	if install {
		_, err = db.Exec(schema)
		if err != nil {
			return nil, err
		}
	}
	return db, nil
}

func AddTask(db *sql.DB, task *model.Task) (int64, error) {
	var id int64

	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`
	result, err := db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, err
	}

	id, err = result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return id, err
}

func GetTasks(db *sql.DB, quantity int64) ([]*model.TaskDTO, error) {
	tasks := []*model.TaskDTO{}
	query := `SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date LIMIT ?`
	rows, err := db.Query(query, quantity)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var task model.TaskDTO
		err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, &task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tasks, nil
}

func GetTasksByDate(db *sql.DB, date string, quantity int64) ([]*model.TaskDTO, error) {
	tasks := []*model.TaskDTO{}
	query := `SELECT id, date, title, comment, repeat FROM scheduler WHERE date = ? LIMIT ?`

	rows, err := db.Query(query, date, quantity)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var task model.TaskDTO
		err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, &task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tasks, nil
}

func GetTasksByKeyword(db *sql.DB, keyword string, quantity int64) ([]*model.TaskDTO, error) {
	tasks := []*model.TaskDTO{}
	query := `SELECT id, date, title, comment, repeat FROM scheduler 
		WHERE title LIKE ? OR comment LIKE ? ORDER BY date LIMIT ?`

	pattern := "%" + keyword + "%"
	rows, err := db.Query(query, pattern, pattern, quantity)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var task model.TaskDTO
		err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, &task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tasks, nil
}

func GetTaskByID(db *sql.DB, id string) (*model.TaskDTO, error) {
	var task model.TaskDTO
	query := `SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`

	err := db.QueryRow(query, id).Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)

	if err != nil {
		return nil, err
	}
	return &task, nil
}

func UpdateTask(db *sql.DB, task *model.Task) error {
	query := `UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?`

	res, err := db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, task.ID)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func DeleteTask(db *sql.DB, id string) error {
	query := `DELETE FROM scheduler WHERE id = ?`

	res, err := db.Exec(query, id)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}
