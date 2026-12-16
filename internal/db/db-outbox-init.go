package db

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

func CreateOutboxDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite", "localdb_outbox.db")
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS outbox (
            msg_id TEXT PRIMARY KEY,
            chat_id TEXT NOT NULL,
            envelope BLOB NOT NULL,
            attempts INTEGER NOT NULL DEFAULT 0,
            next_retry INTEGER NOT NULL
        );
    `)

	if err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}
