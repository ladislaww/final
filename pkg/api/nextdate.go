package api

import (
	"net/http"
	"time"

	"final/pkg/scheduler"
)

// nextDateHandler обрабатывает GET-запрос /api/nextdate
func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJson(w, map[string]string{"error": "only GET allowed"})
		return
	}

	nowStr := r.URL.Query().Get("now")
	date := r.URL.Query().Get("date")
	repeat := r.URL.Query().Get("repeat")

	// если now не указан, используем текущее время
	var now time.Time
	var err error
	if nowStr != "" {
		now, err = time.Parse("20060102", nowStr)
		if err != nil {
			writeJson(w, map[string]string{"error": "неверный формат параметра now"})
			return
		}
	} else {
		now = time.Now()
	}

	// вычисляем следующую дату
	next, err := scheduler.NextDate(now, date, repeat)
	if err != nil {
		// возвращаем пустую строку при ошибке (тест ожидает простой текст, не JSON)
		w.Header().Set("Content-Type", "text/plain; charset=UTF-8")
		w.Write([]byte(""))
		return
	}

	// возвращаем простую строку, не JSON (как ожидает тест)
	w.Header().Set("Content-Type", "text/plain; charset=UTF-8")
	w.Write([]byte(next))
}
