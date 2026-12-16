
package db

import (
	"database/sql"
	"errors"
)

type Message struct {
	MsgID  string
	ChatID string
	Seq    int64
	Status string
	Sealed []byte
	Direction string
}

type General struct {
	Username          string
	IKWrapped         []byte
	StoragePub        []byte
	StorageKeyWrapped []byte
	MyMailbox         string
	IntroQueueKeys    []byte
}

type Contact struct {
	ChatID        string
	Username      string
	IKPinned      []byte
	TheirMailbox  string
	TheirSendID   string
	MyRecvID      string
	MyKeyWrapped  []byte
	DirectAllowed bool
}

type RatchetState struct {
	ChatID             string
	StateWrapped       []byte
	SkippedKeysWrapped []byte
}

type Prekey struct {
	KeyID       int64
	Type        string
	PrivWrapped []byte
}

type OutboxMessage struct {
	MsgID     string
	ChatID    string
	Envelope  []byte
	Attempts  int
	NextRetry int64
}

func AddMessage(db *sql.DB, msg Message) error {
	_, err := db.Exec(`
		INSERT INTO msgs
		(msg_id, chat_id, seq, status, direction, sealed)
		VALUES (?, ?, ?, ?, ?, ?)
	`,
		msg.MsgID,
		msg.ChatID,
		msg.Seq,
		msg.Status,
		msg.Direction,
		msg.Sealed,
	)

	return err
}

func GetMessage(db *sql.DB, chatID, msgID string) (*Message, error) {
	var msg Message

	err := db.QueryRow(`
		SELECT msg_id, chat_id, seq, status, sealed
		FROM msgs
		WHERE chat_id = ? AND msg_id = ?
	`, chatID, msgID).Scan(
		&msg.MsgID,
		&msg.ChatID,
		&msg.Seq,
		&msg.Status,
		&msg.Sealed,
	)

	if err != nil {
		return nil, err
	}

	return &msg, nil
}

func GetChatMessages(
	db *sql.DB,
	chatID string,
	beforeSeq int64,
	limit int,
) ([]Message, error) {
	if limit <= 0 {
		limit = 50
	}

	var rows *sql.Rows
	var err error

	if beforeSeq > 0 {
		rows, err = db.Query(`
			SELECT msg_id, chat_id, seq, status, sealed
			FROM msgs
			WHERE chat_id = ? AND seq < ?
			ORDER BY seq DESC
			LIMIT ?
		`, chatID, beforeSeq, limit)
	} else {
		rows, err = db.Query(`
			SELECT msg_id, chat_id, seq, status, sealed
			FROM msgs
			WHERE chat_id = ?
			ORDER BY seq DESC
			LIMIT ?
		`, chatID, limit)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	messages := make([]Message, 0)

	for rows.Next() {
		var msg Message

		if err := rows.Scan(
			&msg.MsgID,
			&msg.ChatID,
			&msg.Seq,
			&msg.Status,
			&msg.Sealed,
		); err != nil {
			return nil, err
		}

		messages = append(messages, msg)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return messages, nil
}

func UpdateMessageStatus(
	db *sql.DB,
	chatID, msgID, status string,
) error {
	result, err := db.Exec(`
		UPDATE msgs
		SET status = ?
		WHERE chat_id = ? AND msg_id = ?
	`, status, chatID, msgID)

	if err != nil {
		return err
	}

	return checkAffected(result)
}

func UpdateMessageSealed(
	db *sql.DB,
	chatID, msgID string,
	sealed []byte,
) error {
	result, err := db.Exec(`
		UPDATE msgs
		SET sealed = ?
		WHERE chat_id = ? AND msg_id = ?
	`, sealed, chatID, msgID)

	if err != nil {
		return err
	}

	return checkAffected(result)
}

func DeleteMessage(db *sql.DB, chatID, msgID string) error {
	result, err := db.Exec(`
		DELETE FROM msgs
		WHERE chat_id = ? AND msg_id = ?
	`, chatID, msgID)

	if err != nil {
		return err
	}

	return checkAffected(result)
}

func SaveGeneral(db *sql.DB, data General) error {
	_, err := db.Exec(`
		INSERT INTO general (
			id, username, ik_wrapped, storage_pub,
			storage_key_wrapped, my_mailbox, intro_queue_keys
		)
		VALUES (1, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			username = excluded.username,
			ik_wrapped = excluded.ik_wrapped,
			storage_pub = excluded.storage_pub,
			storage_key_wrapped = excluded.storage_key_wrapped,
			my_mailbox = excluded.my_mailbox,
			intro_queue_keys = excluded.intro_queue_keys
	`,
		data.Username,
		data.IKWrapped,
		data.StoragePub,
		data.StorageKeyWrapped,
		data.MyMailbox,
		data.IntroQueueKeys,
	)

	return err
}

func GetGeneral(db *sql.DB) (*General, error) {
	var data General

	err := db.QueryRow(`
		SELECT username, ik_wrapped, storage_pub,
			   storage_key_wrapped, my_mailbox, intro_queue_keys
		FROM general
		WHERE id = 1
	`).Scan(
		&data.Username,
		&data.IKWrapped,
		&data.StoragePub,
		&data.StorageKeyWrapped,
		&data.MyMailbox,
		&data.IntroQueueKeys,
	)

	if err != nil {
		return nil, err
	}

	return &data, nil
}

func AddContact(db *sql.DB, contact Contact) error {
	_, err := db.Exec(`
		INSERT INTO contacts (
			chat_id, username, ik_pinned,
			their_mailbox, their_send_id,
			my_recv_id, my_key_wrapped, direct_allowed
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`,
		contact.ChatID,
		contact.Username,
		contact.IKPinned,
		contact.TheirMailbox,
		contact.TheirSendID,
		contact.MyRecvID,
		contact.MyKeyWrapped,
		contact.DirectAllowed,
	)

	return err
}

func GetContact(db *sql.DB, chatID string) (*Contact, error) {
	var contact Contact

	err := db.QueryRow(`
		SELECT chat_id, username, ik_pinned,
			   their_mailbox, their_send_id,
			   my_recv_id, my_key_wrapped, direct_allowed
		FROM contacts
		WHERE chat_id = ?
	`, chatID).Scan(
		&contact.ChatID,
		&contact.Username,
		&contact.IKPinned,
		&contact.TheirMailbox,
		&contact.TheirSendID,
		&contact.MyRecvID,
		&contact.MyKeyWrapped,
		&contact.DirectAllowed,
	)

	if err != nil {
		return nil, err
	}

	return &contact, nil
}

func GetAllContacts(db *sql.DB) ([]Contact, error) {
	rows, err := db.Query(`
		SELECT chat_id, username, ik_pinned,
			   their_mailbox, their_send_id,
			   my_recv_id, my_key_wrapped, direct_allowed
		FROM contacts
		ORDER BY username
	`)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	contacts := make([]Contact, 0)

	for rows.Next() {
		var c Contact

		if err := rows.Scan(
			&c.ChatID,
			&c.Username,
			&c.IKPinned,
			&c.TheirMailbox,
			&c.TheirSendID,
			&c.MyRecvID,
			&c.MyKeyWrapped,
			&c.DirectAllowed,
		); err != nil {
			return nil, err
		}

		contacts = append(contacts, c)
	}

	return contacts, rows.Err()
}

func UpdateContact(db *sql.DB, contact Contact) error {
	result, err := db.Exec(`
		UPDATE contacts SET
			username = ?,
			ik_pinned = ?,
			their_mailbox = ?,
			their_send_id = ?,
			my_recv_id = ?,
			my_key_wrapped = ?,
			direct_allowed = ?
		WHERE chat_id = ?
	`,
		contact.Username,
		contact.IKPinned,
		contact.TheirMailbox,
		contact.TheirSendID,
		contact.MyRecvID,
		contact.MyKeyWrapped,
		contact.DirectAllowed,
		contact.ChatID,
	)

	if err != nil {
		return err
	}

	return checkAffected(result)
}

func DeleteContact(db *sql.DB, chatID string) error {
	result, err := db.Exec(`
		DELETE FROM contacts WHERE chat_id = ?
	`, chatID)

	if err != nil {
		return err
	}

	return checkAffected(result)
}

func SaveRatchet(db *sql.DB, state RatchetState) error {
	_, err := db.Exec(`
		INSERT INTO ratchet (
			chat_id, state_wrapped, skipped_keys_wrapped
		)
		VALUES (?, ?, ?)
		ON CONFLICT(chat_id) DO UPDATE SET
			state_wrapped = excluded.state_wrapped,
			skipped_keys_wrapped = excluded.skipped_keys_wrapped
	`,
		state.ChatID,
		state.StateWrapped,
		state.SkippedKeysWrapped,
	)

	return err
}

func GetRatchet(db *sql.DB, chatID string) (*RatchetState, error) {
	var state RatchetState

	err := db.QueryRow(`
		SELECT chat_id, state_wrapped, skipped_keys_wrapped
		FROM ratchet
		WHERE chat_id = ?
	`, chatID).Scan(
		&state.ChatID,
		&state.StateWrapped,
		&state.SkippedKeysWrapped,
	)

	if err != nil {
		return nil, err
	}

	return &state, nil
}

func DeleteRatchet(db *sql.DB, chatID string) error {
	result, err := db.Exec(`
		DELETE FROM ratchet WHERE chat_id = ?
	`, chatID)

	if err != nil {
		return err
	}

	return checkAffected(result)
}

func AddPrekey(db *sql.DB, key Prekey) error {
	if key.Type != "SPK" && key.Type != "OPK" {
		return errors.New("invalid prekey type")
	}

	_, err := db.Exec(`
		INSERT INTO prekeys (key_id, type, priv_wrapped)
		VALUES (?, ?, ?)
	`,
		key.KeyID,
		key.Type,
		key.PrivWrapped,
	)

	return err
}

func GetPrekey(db *sql.DB, keyID int64) (*Prekey, error) {
	var key Prekey

	err := db.QueryRow(`
		SELECT key_id, type, priv_wrapped
		FROM prekeys
		WHERE key_id = ?
	`, keyID).Scan(
		&key.KeyID,
		&key.Type,
		&key.PrivWrapped,
	)

	if err != nil {
		return nil, err
	}

	return &key, nil
}

func GetPrekeysByType(db *sql.DB, keyType string) ([]Prekey, error) {
	rows, err := db.Query(`
		SELECT key_id, type, priv_wrapped
		FROM prekeys
		WHERE type = ?
		ORDER BY key_id
	`, keyType)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	keys := make([]Prekey, 0)

	for rows.Next() {
		var key Prekey

		if err := rows.Scan(
			&key.KeyID,
			&key.Type,
			&key.PrivWrapped,
		); err != nil {
			return nil, err
		}

		keys = append(keys, key)
	}

	return keys, rows.Err()
}

func DeletePrekey(db *sql.DB, keyID int64) error {
	result, err := db.Exec(`
		DELETE FROM prekeys WHERE key_id = ?
	`, keyID)

	if err != nil {
		return err
	}

	return checkAffected(result)
}

func AddOutboxMessage(db *sql.DB, msg OutboxMessage) error {
	_, err := db.Exec(`
		INSERT INTO outbox (
			msg_id, chat_id, envelope, attempts, next_retry
		)
		VALUES (?, ?, ?, ?, ?)
	`,
		msg.MsgID,
		msg.ChatID,
		msg.Envelope,
		msg.Attempts,
		msg.NextRetry,
	)

	return err
}

func GetOutboxMessage(db *sql.DB, msgID string) (*OutboxMessage, error) {
	var msg OutboxMessage

	err := db.QueryRow(`
		SELECT msg_id, chat_id, envelope, attempts, next_retry
		FROM outbox
		WHERE msg_id = ?
	`, msgID).Scan(
		&msg.MsgID,
		&msg.ChatID,
		&msg.Envelope,
		&msg.Attempts,
		&msg.NextRetry,
	)

	if err != nil {
		return nil, err
	}

	return &msg, nil
}

func GetPendingOutbox(db *sql.DB, currentTime int64) ([]OutboxMessage, error) {
	rows, err := db.Query(`
		SELECT msg_id, chat_id, envelope, attempts, next_retry
		FROM outbox
		WHERE next_retry <= ?
		ORDER BY next_retry ASC
	`, currentTime)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	messages := make([]OutboxMessage, 0)

	for rows.Next() {
		var msg OutboxMessage

		if err := rows.Scan(
			&msg.MsgID,
			&msg.ChatID,
			&msg.Envelope,
			&msg.Attempts,
			&msg.NextRetry,
		); err != nil {
			return nil, err
		}

		messages = append(messages, msg)
	}

	return messages, rows.Err()
}

func UpdateOutboxRetry(
	db *sql.DB,
	msgID string,
	attempts int,
	nextRetry int64,
) error {
	result, err := db.Exec(`
		UPDATE outbox
		SET attempts = ?, next_retry = ?
		WHERE msg_id = ?
	`, attempts, nextRetry, msgID)

	if err != nil {
		return err
	}

	return checkAffected(result)
}

func DeleteOutboxMessage(db *sql.DB, msgID string) error {
	result, err := db.Exec(`
		DELETE FROM outbox WHERE msg_id = ?
	`, msgID)

	if err != nil {
		return err
	}

	return checkAffected(result)
}

func checkAffected(result sql.Result) error {
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func GetNextSeq(db *sql.DB, chatID string) (int64, error) {
    var seq int64

    err := db.QueryRow(`
        SELECT COALESCE(MAX(seq), 0) + 1
        FROM msgs
        WHERE chat_id = ?
    `, chatID).Scan(&seq)

    return seq, err
}