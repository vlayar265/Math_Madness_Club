package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// Open connects to SQLite (creating the folder if needed) and applies the schema.
func Open(path string) (*sql.DB, error) {
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create db dir: %w", err)
		}
	}

	dsn := "file:" + path +
		"?_pragma=foreign_keys(1)" +
		"&_pragma=busy_timeout(5000)" +
		"&_pragma=journal_mode(WAL)"

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// WAL allows parallel readers; writers wait on busy_timeout.
	db.SetMaxOpenConns(4)

	if err := db.Ping(); err != nil {
		return nil, err
	}
	if err := migrate(db); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	log.Println("Database ready:", path)
	return db, nil
}

const schema = `
CREATE TABLE IF NOT EXISTS registrations (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS parents (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	registration_id INTEGER NOT NULL,
	first_name TEXT NOT NULL,
	last_name TEXT NOT NULL,
	email TEXT NOT NULL,
	phone TEXT NOT NULL,
	FOREIGN KEY (registration_id) REFERENCES registrations(id)
);

CREATE TABLE IF NOT EXISTS children (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	registration_id INTEGER NOT NULL,
	first_name TEXT NOT NULL,
	last_name TEXT NOT NULL,
	age INTEGER NOT NULL,
	school TEXT,
	grade TEXT,
	FOREIGN KEY (registration_id) REFERENCES registrations(id)
);

CREATE TABLE IF NOT EXISTS classes (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	title TEXT NOT NULL,
	direction TEXT NOT NULL DEFAULT 'math',
	age_group TEXT NOT NULL DEFAULT '',
	weekday INTEGER NOT NULL DEFAULT 6,
	start_time TEXT NOT NULL DEFAULT '10:00',
	end_time TEXT NOT NULL DEFAULT '11:30',
	format TEXT NOT NULL DEFAULT 'offline',
	location TEXT NOT NULL DEFAULT '',
	teacher TEXT NOT NULL DEFAULT '',
	description TEXT NOT NULL DEFAULT '',
	capacity INTEGER NOT NULL DEFAULT 0,
	active INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS child_classes (
	child_id INTEGER NOT NULL,
	class_id INTEGER NOT NULL,
	PRIMARY KEY (child_id, class_id),
	FOREIGN KEY (child_id) REFERENCES children(id),
	FOREIGN KEY (class_id) REFERENCES classes(id)
);

CREATE TABLE IF NOT EXISTS news (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	title TEXT NOT NULL,
	body TEXT NOT NULL DEFAULT '',
	published_at TEXT NOT NULL,
	published INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS events (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	title TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	starts_at TEXT NOT NULL,
	location TEXT NOT NULL DEFAULT '',
	link TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS teachers (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	role TEXT NOT NULL DEFAULT '',
	bio TEXT NOT NULL DEFAULT '',
	kind TEXT NOT NULL DEFAULT 'teacher',
	sort_order INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS achievements (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	title TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	year INTEGER NOT NULL DEFAULT 0,
	person TEXT NOT NULL DEFAULT ''
);
`

func migrate(db *sql.DB) error {
	if _, err := db.Exec(schema); err != nil {
		return err
	}
	// Columns added after the first version of the project.
	// (Safe to run on an old mathmadness.db: only adds what is missing.)
	adds := []struct{ table, column, def string }{
		{"registrations", "comment", "TEXT NOT NULL DEFAULT ''"},
		{"registrations", "consent", "INTEGER NOT NULL DEFAULT 0"},
		{"classes", "grade", "TEXT NOT NULL DEFAULT ''"},
	}
	for _, a := range adds {
		if err := addColumnIfMissing(db, a.table, a.column, a.def); err != nil {
			return err
		}
	}
	return nil
}

func addColumnIfMissing(db *sql.DB, table, column, def string) error {
	rows, err := db.Query("PRAGMA table_info(" + table + ")")
	if err != nil {
		return err
	}
	found := false
	for rows.Next() {
		var (
			cid        int
			name, typ  string
			notnull, pk int
			dflt       sql.NullString
		)
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
			rows.Close()
			return err
		}
		if name == column {
			found = true
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	if found {
		return nil
	}
	_, err = db.Exec("ALTER TABLE " + table + " ADD COLUMN " + column + " " + def)
	return err
}
