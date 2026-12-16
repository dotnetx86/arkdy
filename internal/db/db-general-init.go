package db

import (
    "database/sql"
    _ "modernc.org/sqlite"
)

func CreateGeneralDB() (*sql.DB, error) {
    db, err := sql.Open("sqlite", "localdb_general.db")
    if err != nil {
        return nil, err
    }

    _, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS general (
            id INTEGER PRIMARY KEY CHECK(id = 1),
            username TEXT NOT NULL,
            ik_wrapped BLOB NOT NULL,
            storage_pub BLOB NOT NULL,
            storage_key_wrapped BLOB NOT NULL,
            my_mailbox TEXT,
            intro_queue_keys BLOB
        );
    `)

    if err != nil {
        db.Close()
        return nil, err
    }

    return db, nil
}