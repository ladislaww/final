package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"final/pkg/db"
	"final/pkg/scheduler"
)

// writeJson — вспомогательная функция для ответа JSON
func writeJson(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	json.NewEncoder(w).Encode(data)
}

// addTaskHandler обрабатывает POST-запрос /api/task
func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJson(w, map[string]string{"error": "only POST allowed"})
		return
	}

	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJson(w, map[string]string{"error": "invalid JSON"})
		return
	}

	// проверяем заголовок
	if task.Title == "" {
		writeJson(w, map[string]string{"error": "Не указан заголовок задачи"})
		return
	}

	now := time.Now()
	// если дата не указана — берём сегодня
	if task.Date == "" {
		task.Date = now.Format("20060102")
	}

	// проверка формата даты
	t, err := time.Parse("20060102", task.Date)
	if err != nil {
		writeJson(w, map[string]string{"error": "неверный формат даты"})
		return
	}

	// если есть правило repeat — вычисляем следующую дату
	if task.Repeat != "" {
		next, err := scheduler.NextDate(now, task.Date, task.Repeat)
		if err != nil {
			writeJson(w, map[string]string{"error": err.Error()})
			return
		}

		// если дата меньше сегодня — берём next
		if !scheduler.AfterNow(t, now) {
			task.Date = next
		}
	}

	// добавляем в базу
	id, err := db.AddTask(&task)
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	writeJson(w, map[string]string{"id": fmt.Sprintf("%d", id)})
}

// getTaskHandler обрабатывает GET-запрос /api/task?id=<id>
func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJson(w, map[string]string{"error": "only GET allowed"})
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeJson(w, map[string]string{"error": "Не указан идентификатор"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	writeJson(w, task)
}

// updateTaskHandler обрабатывает PUT-запрос /api/task
func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		writeJson(w, map[string]string{"error": "only PUT allowed"})
		return
	}

	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJson(w, map[string]string{"error": "invalid JSON"})
		return
	}

	// проверяем наличие ID
	if task.ID == "" {
		writeJson(w, map[string]string{"error": "Не указан идентификатор"})
		return
	}

	// проверяем заголовок
	if task.Title == "" {
		writeJson(w, map[string]string{"error": "Не указан заголовок задачи"})
		return
	}

	now := time.Now()
	// если дата не указана — берём сегодня
	if task.Date == "" {
		task.Date = now.Format("20060102")
	}

	// проверка формата даты
	t, err := time.Parse("20060102", task.Date)
	if err != nil {
		writeJson(w, map[string]string{"error": "неверный формат даты"})
		return
	}

	// если есть правило repeat — вычисляем следующую дату
	if task.Repeat != "" {
		// для обновления задачи: сравниваем только даты, без времени
		// нормализуем даты до начала дня для корректного сравнения
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		taskDate := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())

		// если дата меньше сегодня (не равна) — вычисляем следующую дату
		// если дата сегодняшняя, оставляем её без изменений
		if taskDate.Before(today) {
			next, err := scheduler.NextDate(now, task.Date, task.Repeat)
			if err != nil {
				writeJson(w, map[string]string{"error": err.Error()})
				return
			}
			task.Date = next
		}
	}

	// обновляем в базе
	err = db.UpdateTask(&task)
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	writeJson(w, map[string]interface{}{})
}

// doneTaskHandler обрабатывает POST-запрос /api/task/done?id=<id>
func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJson(w, map[string]string{"error": "only POST allowed"})
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeJson(w, map[string]string{"error": "Не указан идентификатор"})
		return
	}

	// получаем задачу по id
	task, err := db.GetTask(id)
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	// если правило для повторения отсутствует — удаляем задачу
	if task.Repeat == "" {
		err = db.DeleteTask(id)
		if err != nil {
			writeJson(w, map[string]string{"error": err.Error()})
			return
		}
		writeJson(w, map[string]interface{}{})
		return
	}

	// если задача периодическая — вычисляем следующую дату и обновляем
	now := time.Now()
	next, err := scheduler.NextDate(now, task.Date, task.Repeat)
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	err = db.UpdateDate(next, id)
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	writeJson(w, map[string]interface{}{})
}

// deleteTaskHandler обрабатывает DELETE-запрос /api/task?id=<id>
func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		writeJson(w, map[string]string{"error": "only DELETE allowed"})
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeJson(w, map[string]string{"error": "Не указан идентификатор"})
		return
	}

	err := db.DeleteTask(id)
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	writeJson(w, map[string]interface{}{})
}