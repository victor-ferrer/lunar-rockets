package sqllite

import (
	"database/sql"
	"log"
)

func ConnectAndInitDB() (*sql.DB, error) {

	db, err := sql.Open("sqlite3", "file:memdb1?mode=memory&cache=shared")
	if err != nil {
		log.Fatalf("opening the database connection: %v", err)
	}
	err = initSchema(db)
	if err != nil {
		log.Fatalf("creating the database schema: %v", err)
	}
	return db, nil

}

func initSchema(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS messages (
		id TEXT PRIMARY KEY,
		rocket_id TEXT not NULL,
		message_number INTEGER not null,
		message_type TEXT NOT NULL,
		payload TEXT NOT NULL,
		message_time TIMESTAMP NOT NULL,
		UNIQUE(rocket_id, message_number)
	);
	`
	_, err := db.Exec(schema)

	if err != nil {
		return err
	}

	schema = `
	CREATE TABLE IF NOT EXISTS snapshots (
		id TEXT PRIMARY KEY,
		rocket_id TEXT not NULL,
		seq_number INTEGER NOT NULL,
		type TEXT NOT NULL,
		speed INTEGER NOT NULL,
		mission TEXT NOT NULL,
		exploded_reason TEXT,
		UNIQUE(rocket_id, seq_number)
	);
	`
	_, err = db.Exec(schema)

	if err != nil {
		return err
	}

	return err
}
