package db

import (
	"database/sql"
	"fmt"
	"strconv"
	"time"
)

// Task — структура для хранения задачи
type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

// Tasks возвращает список ближайших задач, отсортированных по дате
func Tasks(limit int) ([]*Task, error) {
	return TasksWithSearch(limit, "")
}

// TasksWithSearch возвращает список задач с опциональным поиском
// Если search пустой, возвращает все задачи
// Если search содержит дату в формате 02.01.2006, ищет по дате
// Иначе ищет подстроку в title и comment
func TasksWithSearch(limit int, search string) ([]*Task, error) {
	query := ""
	var args []interface{}

	if search == "" {
		// Простой запрос без поиска
		query = `SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date LIMIT ?`
		args = []interface{}{limit}
	} else {
		// Проверяем, является ли search датой в формате 02.01.2006
		if t, err := time.Parse("02.01.2006", search); err == nil {
			// Поиск по дате
			dateStr := t.Format("20060102")
			query = `SELECT id, date, title, comment, repeat FROM scheduler WHERE date = ? ORDER BY date LIMIT ?`
			args = []interface{}{dateStr, limit}
		} else {
			// Поиск по подстроке в title и comment
			searchPattern := "%" + search + "%"
			query = `SELECT id, date, title, comment, repeat FROM scheduler WHERE title LIKE ? OR comment LIKE ? ORDER BY date LIMIT ?`
			args = []interface{}{searchPattern, searchPattern, limit}
		}
	}

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*Task
	for rows.Next() {
		var task Task
		var id int64
		err := rows.Scan(&id, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, err
		}
		task.ID = strconv.FormatInt(id, 10)
		tasks = append(tasks, &task)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	// Возвращаем пустой слайс вместо nil, чтобы избежать {"tasks":null}
	if tasks == nil {
		tasks = []*Task{}
	}

	return tasks, nil
}

// GetTask возвращает задачу по её идентификатору
func GetTask(id string) (*Task, error) {
	idInt, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("incorrect id format")
	}

	var task Task
	var taskID int64
	err = db.QueryRow(
		`SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`,
		idInt,
	).Scan(&taskID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("Задача не найдена")
		}
		return nil, err
	}

	task.ID = strconv.FormatInt(taskID, 10)
	return &task, nil
}

// UpdateTask обновляет задачу в базе данных
func UpdateTask(task *Task) error {
	idInt, err := strconv.ParseInt(task.ID, 10, 64)
	if err != nil {
		return fmt.Errorf("incorrect id format")
	}

	query := `UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?`
	res, err := db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, idInt)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if count == 0 {
		return fmt.Errorf("Задача не найдена")
	}

	// Принудительно синхронизируем WAL для совместимости с другими драйверами
	_, _ = db.Exec("PRAGMA wal_checkpoint(TRUNCATE)")

	return nil
}

// DeleteTask удаляет задачу из базы данных по идентификатору
func DeleteTask(id string) error {
	idInt, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("incorrect id format")
	}

	query := `DELETE FROM scheduler WHERE id = ?`
	res, err := db.Exec(query, idInt)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if count == 0 {
		return fmt.Errorf("Задача не найдена")
	}

	// Принудительно синхронизируем WAL для совместимости с другими драйверами
	_, _ = db.Exec("PRAGMA wal_checkpoint(TRUNCATE)")

	return nil
}

// UpdateDate обновляет только дату задачи в базе данных
func UpdateDate(next string, id string) error {
	idInt, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("incorrect id format")
	}

	query := `UPDATE scheduler SET date = ? WHERE id = ?`
	res, err := db.Exec(query, next, idInt)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if count == 0 {
		return fmt.Errorf("Задача не найдена")
	}

	// Принудительно синхронизируем WAL для совместимости с другими драйверами
	_, _ = db.Exec("PRAGMA wal_checkpoint(TRUNCATE)")

	return nil
}
