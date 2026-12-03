package database

import (
	"database/sql"
	"log"
	_ "modernc.org/sqlite"
	"os"
	"path/filepath"
	"time"
)

type Database struct {
	DB *sql.DB
}

func NewDB() *sql.DB {
	dir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}

	dir = filepath.Join(dir, "todo")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Fatal(err)
	}

	db, err := sql.Open("sqlite", filepath.Join(dir, "todo.db"))
	if err != nil {
		log.Fatal(err)
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS lists (id INTEGER PRIMARY KEY, task TEXT, date TEXT, completed INTEGER)`)
	if err != nil {
		log.Fatal(err)
	}

	return db
}

func (d *Database) AddTodo(title string) {
	stmt, err := d.DB.Prepare("INSERT INTO lists (task, date, completed) VALUES( ?, ?, ?)")
	if err != nil {
		log.Panic(err)
	}

	defer stmt.Close()
	t := time.Now()
	_, err = stmt.Exec(title, t.Format("2006-01-02 15:04:05"), 0)
	if err != nil {
		log.Panic(err)
	}
}

func (d *Database) ListTodo() *sql.Rows {
	rows, err := d.DB.Query("SELECT * FROM lists")
	if err != nil {
		log.Panic(err)
	}
	return rows
}

func (d *Database) DeleteTodo(id int) {
	stmt, err := d.DB.Prepare("DELETE FROM lists WHERE id= ?")
	if err != nil {
		log.Panic(err)
	}

	defer stmt.Close()

	stmt.Exec(id)
}

func (d *Database) CompleteTodo(id int) {
	stmt, err := d.DB.Prepare("UPDATE lists SET completed=1 WHERE id = ?")
	if err != nil {
		log.Panic(err)
	}

	defer stmt.Close()

	stmt.Exec(id)
}
