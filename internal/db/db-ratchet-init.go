package db

import (
    "database/sql"
    _ "modernc.org/sqlite"
)

func CreateRatchetDB() (*sql.DB, error) {
    db, err := sql.Open("sqlite", "localdb_ratchet.db")
    if err != nil {
        return nil, err
    }

    _, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS ratchet (
            chat_id TEXT PRIMARY KEY,
            state_wrapped BLOB NOT NULL,
            skipped_keys_wrapped BLOB
        );
    `)

    if err != nil {
        db.Close()
        return nil, err
    }

    return db, nil
}