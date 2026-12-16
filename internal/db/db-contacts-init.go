package db

import (
    "database/sql"
    _ "modernc.org/sqlite"
)

func CreateContactsDB() (*sql.DB, error) {
    db, err := sql.Open("sqlite", "localdb_contacts.db")
    if err != nil {
        return nil, err
    }

    _, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS contacts (
            chat_id TEXT PRIMARY KEY,
            username TEXT NOT NULL,
            ik_pinned BLOB,

            their_mailbox TEXT,
            their_send_id TEXT,

            my_recv_id TEXT,
            my_key_wrapped BLOB,

            direct_allowed INTEGER NOT NULL DEFAULT 0
        );
    `)

    if err != nil {
        db.Close()
        return nil, err
    }

    return db, nil
}