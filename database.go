package main

// Entry represents a stored key-value pair.
type Entry struct {
	Key   string
	Value string
}

// Database uses a custom slice-based index.
type Database struct {
	Entries []Entry
}

// NewDatabase creates an empty database.
func NewDatabase() *Database {
	return &Database{
		Entries: make([]Entry, 0),
	}
}

// FindIndex searches for a key in the database.
func (db *Database) FindIndex(key string) int {
	for i, entry := range db.Entries {
		if entry.Key == key {
			return i
		}
	}
	return -1
}

// Set inserts or updates a key-value pair.
func (db *Database) Set(key, value string) {
	index := db.FindIndex(key)

	if index >= 0 {
		db.Entries[index].Value = value
	} else {
		db.Entries = append(db.Entries, Entry{
			Key:   key,
			Value: value,
		})
	}
}

// Get retrieves a value and indicates whether it exists.
func (db *Database) Get(key string) (string, bool) {
	index := db.FindIndex(key)

	if index >= 0 {
		return db.Entries[index].Value, true
	}

	return "", false
}

// Delete removes a key from the index.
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

// Exists checks whether a key is present.
func (db *Database) Exists(key string) bool {
	return db.FindIndex(key) >= 0
}
