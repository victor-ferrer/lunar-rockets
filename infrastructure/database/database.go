package database

import (
	"database/sql"
	"fmt"
	"log"
	"lunar_rockets/internal/api/config"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	_ "github.com/mattn/go-sqlite3"
)

func ConnectAndInitDB(config *config.Config) (*sqlx.DB, error) {

	var db *sqlx.DB
	var err error
	if config.Environment == "TEST" {
		db, err = sqlx.Connect("sqlite3", "file:memdb1?mode=memory&cache=shared")
		if err != nil {
			log.Fatalf("opening the sqllite database connection: %v", err)
		}
	} else {
		postgresDSN := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
			config.PostgresConfig.Host,
			config.PostgresConfig.Port,
			config.PostgresConfig.User,
			config.PostgresConfig.Password,
			config.PostgresConfig.DBName,
			config.PostgresConfig.SSLMode)
		db, err = sqlx.Connect("postgres", postgresDSN)

		if err != nil {
			log.Fatalf("opening the postgres database connection: %v", err)
		}
	}

	err = db.Ping()
	if err != nil {
		log.Fatal("cannot connect to database:", err)
	}

	err = initSchema(db)
	if err != nil {
		log.Fatalf("creating the database schema: %v", err)
	}
	return db, nil

}

func initSchema(db *sqlx.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS messages (
		id BIGSERIAL PRIMARY KEY,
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
		id BIGSERIAL PRIMARY KEY,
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

func ExecRebound(db *sqlx.DB, query string, args ...interface{}) (sql.Result, error) {
	return db.Exec(db.Rebind(query), args...)
}

func QueryRebound(db *sqlx.DB, query string, args ...interface{}) (*sql.Rows, error) {
	return db.Query(db.Rebind(query), args...)
}
