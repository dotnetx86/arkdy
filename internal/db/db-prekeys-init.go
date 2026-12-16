package db

import (
    "database/sql"
    _ "modernc.org/sqlite"
)

func CreatePrekeysDB() (*sql.DB, error) {
    db, err := sql.Open("sqlite", "localdb_prekeys.db")
    if err != nil {
        return nil, err
    }

    _, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS prekeys (
            key_id INTEGER PRIMARY KEY,
            type TEXT NOT NULL,
            priv_wrapped BLOB NOT NULL
        );
    `)

    if err != nil {
        db.Close()
        return nil, err
    }

    return db, nil
}