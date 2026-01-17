package api

import (
	"final/pkg/db"
	"net/http"
)

// TasksResp — структура для ответа со списком задач
type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

// tasksHandler обрабатывает GET-запрос /api/tasks
func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJson(w, map[string]string{"error": "only GET allowed"})
		return
	}

	limit := 50
	search := r.URL.Query().Get("search")

	var tasks []*db.Task
	var err error

	if search != "" {
		tasks, err = db.TasksWithSearch(limit, search)
	} else {
		tasks, err = db.Tasks(limit)
	}

	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	// Убеждаемся, что tasks не nil, чтобы избежать {"tasks":null}
	if tasks == nil {
		tasks = []*db.Task{}
	}

	writeJson(w, TasksResp{
		Tasks: tasks,
	})
}