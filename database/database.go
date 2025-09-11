package database

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite", "./tasks.db") // file created if missing
	if err != nil {
		log.Fatal(err)
	}

	// Create tasks table if not exists
	createTable := `
    CREATE TABLE IF NOT EXISTS tasks (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        description TEXT NOT NULL,
        status TEXT NOT NULL,
        priority TEXT,
        completed BOOLEAN DEFAULT 0,
        created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
        due_date DATETIME
    );`
	_, err = DB.Exec(createTable)
	if err != nil {
		log.Fatal(err)
	}
}
