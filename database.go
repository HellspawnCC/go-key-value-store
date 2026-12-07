package main

import (
	"sort"
	"time"
)

// Entry represents a stored key-value pair.
type Entry struct {
	Key       string
	Value     string
	ExpiresAt int64
}

// Database uses a custom slice-based index.
type Database struct {
	Entries []Entry
}

func NewDatabase() *Database {
	return &Database{
		Entries: make([]Entry, 0),
	}
}

// FindIndex searches for a key.
func (db *Database) FindIndex(key string) int {
	for i, entry := range db.Entries {
		if entry.Key == key {
			return i
		}
	}
	return -1
}

// Set inserts or overwrites a key.
func (db *Database) Set(key, value string) {
	index := db.FindIndex(key)

	if index >= 0 {
		db.Entries[index].Value = value
		db.Entries[index].ExpiresAt = 0
	} else {
		db.Entries = append(db.Entries, Entry{
			Key:   key,
			Value: value,
		})
	}
}

// Get retrieves a nonexpired value.
func (db *Database) Get(key string) (string, bool) {
	index := db.FindIndex(key)

	if index == -1 {
		return "", false
	}

	entry := db.Entries[index]

	if entry.ExpiresAt > 0 &&
		time.Now().UnixNano() >= entry.ExpiresAt {
		db.Delete(key)
		return "", false
	}

	return entry.Value, true
}

func (db *Database) Delete(key string) bool {
	index := db.FindIndex(key)

	if index == -1 {
		return false
	}

	db.Entries = append(
		db.Entries[:index],
		db.Entries[index+1:]...,
	)

	return true
}

func (db *Database) Exists(key string) bool {
	_, found := db.Get(key)
	return found
}

// ExpireAt assigns an absolute expiration timestamp.
func (db *Database) ExpireAt(key string, timestamp int64) bool {
	index := db.FindIndex(key)

	if index == -1 {
		return false
	}

	db.Entries[index].ExpiresAt = timestamp
	return true
}

// TTL returns the remaining lifetime in seconds.
func (db *Database) TTL(key string) int64 {
	if !db.Exists(key) {
		return -2
	}

	index := db.FindIndex(key)
	expiry := db.Entries[index].ExpiresAt

	if expiry == 0 {
		return -1
	}

	remaining := expiry - time.Now().UnixNano()

	if remaining <= 0 {
		db.Delete(key)
		return -2
	}

	return (remaining + int64(time.Second) - 1) /
		int64(time.Second)
}

// Range returns sorted live keys within inclusive bounds.
// An empty boundary represents an unbounded range.
func (db *Database) Range(start, end string) []string {
	keys := make([]string, 0)
	now := time.Now().UnixNano()

	for _, entry := range db.Entries {
		if entry.ExpiresAt != 0 && now >= entry.ExpiresAt {
			continue
		}

		if (start == "" || entry.Key >= start) &&
			(end == "" || entry.Key <= end) {
			keys = append(keys, entry.Key)
		}
	}

	sort.Strings(keys)
	return keys
}

// Flush removes all entries.
func (db *Database) Flush() {
	db.Entries = make([]Entry, 0)
}
