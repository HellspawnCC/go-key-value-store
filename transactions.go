package main

import (
	"encoding/json"
	"errors"
)

// Transaction tracks uncommitted database changes.
type Transaction struct {
	Active   bool
	Snapshot []Entry
	Records  []LogRecord
}

// Begin saves the current database state.
func (tx *Transaction) Begin(db *Database) error {
	if tx.Active {
		return errors.New("transaction already active")
	}

	tx.Snapshot = append([]Entry(nil), db.Entries...)
	tx.Records = nil
	tx.Active = true

	return nil
}

// Write buffers operations during a transaction.
// Otherwise, it persists them immediately.
func (tx *Transaction) Write(command string, args ...string) error {
	if tx.Active {
		tx.Records = append(tx.Records, LogRecord{
			Command: command,
			Args:    append([]string(nil), args...),
		})
		return nil
	}

	return AppendLog(command, args...)
}

// Commit persists the transaction as one log record.
func (tx *Transaction) Commit() error {
	if !tx.Active {
		return errors.New("no active transaction")
	}

	data, err := json.Marshal(tx.Records)
	if err != nil {
		return err
	}

	if err := AppendLog("TRANSACTION", string(data)); err != nil {
		return err
	}

	tx.Reset()
	return nil
}

// Abort restores the original database state.
func (tx *Transaction) Abort(db *Database) error {
	if !tx.Active {
		return errors.New("no active transaction")
	}

	db.Entries = tx.Snapshot
	tx.Reset()

	return nil
}

// Reset clears transaction information.
func (tx *Transaction) Reset() {
	tx.Active = false
	tx.Snapshot = nil
	tx.Records = nil
}
