package db

import (
	"database/sql"
	"log"
	"path/filepath"

	 _ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

// SQL схема: таблица scheduler + индекс по date
const schema = `
CREATE TABLE IF NOT EXISTS scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT "",
    title VARCHAR(255) NOT NULL DEFAULT "",
    comment TEXT,
    repeat VARCHAR(128) DEFAULT ""
);

CREATE INDEX IF NOT EXISTS idx_scheduler_date ON scheduler(date);
`

// Init открывает базу данных и создаёт таблицу scheduler, если её нет
func Init(dbFile string) error {
    absPath, err := filepath.Abs(dbFile)
    if err != nil {
        return err
    }

    tmpDB, err := sql.Open("sqlite3", absPath+"?_busy_timeout=5000&_journal_mode=WAL")
    if err != nil {
        return err
    }

    // проверим соединение
    if err := tmpDB.Ping(); err != nil {
        return err
    }
    
    // настраиваем пул подключений
    tmpDB.SetMaxOpenConns(1)
    tmpDB.SetMaxIdleConns(1)

    _, err = tmpDB.Exec(schema)
    if err != nil {
        return err
    }

    db = tmpDB // присваиваем глобальной переменной только после успешного открытия и создания схемы

    log.Println("Database initialized:", absPath)
    return nil
}


// AddTask добавляет задачу в таблицу scheduler
func AddTask(task *Task) (int64, error) {
	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`
	res, err := db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	// Принудительно синхронизируем WAL для совместимости с другими драйверами
	_, _ = db.Exec("PRAGMA wal_checkpoint(TRUNCATE)")

	return id, nil
}

// Close закрывает соединение с базой
func Close() {
	if db != nil {
		db.Close()
	}
}

// GetDB возвращает глобальную переменную db для использования в других пакетах
func GetDB() *sql.DB {
	return db
}