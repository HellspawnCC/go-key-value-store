package main

import (
	"reflect"
	"testing"
	"time"
)

func TestSetGet(t *testing.T) {
	db := NewDatabase()
	db.Set("name", "Aliyan")

	value, found := db.Get("name")

	if !found || value != "Aliyan" {
		t.Fatal("SET or GET failed")
	}
}

func TestOverwrite(t *testing.T) {
	db := NewDatabase()
	db.Set("key", "old")
	db.Set("key", "new")

	value, found := db.Get("key")

	if !found || value != "new" {
		t.Fatal("Overwrite failed")
	}

	if len(db.Entries) != 1 {
		t.Fatal("Duplicate key created")
	}
}

func TestMissingKey(t *testing.T) {
	db := NewDatabase()

	_, found := db.Get("missing")

	if found {
		t.Fatal("Missing key should not exist")
	}
}

func TestDeleteExists(t *testing.T) {
	db := NewDatabase()
	db.Set("key", "value")

	if !db.Exists("key") {
		t.Fatal("EXISTS failed")
	}

	if !db.Delete("key") {
		t.Fatal("DELETE failed")
	}

	if db.Exists("key") {
		t.Fatal("Deleted key still exists")
	}
}

func TestExpiration(t *testing.T) {
	db := NewDatabase()
	db.Set("temporary", "value")

	db.ExpireAt(
		"temporary",
		time.Now().Add(-time.Second).UnixNano(),
	)

	if db.Exists("temporary") {
		t.Fatal("Expired key still exists")
	}

	if db.TTL("temporary") != -2 {
		t.Fatal("Incorrect TTL for expired key")
	}
}

func TestTTL(t *testing.T) {
	db := NewDatabase()
	db.Set("key", "value")

	if db.TTL("key") != -1 {
		t.Fatal("Incorrect TTL for permanent key")
	}

	db.ExpireAt(
		"key",
		time.Now().Add(60*time.Second).UnixNano(),
	)

	ttl := db.TTL("key")

	if ttl < 59 || ttl > 60 {
		t.Fatal("Incorrect remaining TTL")
	}
}

func TestRange(t *testing.T) {
	db := NewDatabase()

	db.Set("cherry", "red")
	db.Set("apple", "red")
	db.Set("banana", "yellow")
	db.Set("orange", "orange")

	expected := []string{
		"apple", "banana", "cherry",
	}

	result := db.Range("apple", "cherry")

	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("Expected %v, got %v", expected, result)
	}
}

func TestFlush(t *testing.T) {
	db := NewDatabase()

	db.Set("a", "1")
	db.Set("b", "2")
	db.Flush()

	if len(db.Entries) != 0 {
		t.Fatal("FLUSHDB failed")
	}
}

func TestTransactionAbort(t *testing.T) {
	db := NewDatabase()
	tx := &Transaction{}

	db.Set("balance", "100")

	if err := tx.Begin(db); err != nil {
		t.Fatal(err)
	}

	db.Set("balance", "200")

	if err := tx.Abort(db); err != nil {
		t.Fatal(err)
	}

	value, _ := db.Get("balance")

	if value != "100" {
		t.Fatal("Transaction rollback failed")
	}
}

func TestHashCommands(t *testing.T) {
	db := NewDatabase()
	tx := &Transaction{}

	if err := tx.Begin(db); err != nil {
		t.Fatal(err)
	}

	result, _ := HandleCollection(
		db, tx, "HSET",
		[]string{"user", "name", "Aliyan"},
	)

	if result != "1" {
		t.Fatal("HSET failed")
	}

	result, _ = HandleCollection(
		db, tx, "HGET",
		[]string{"user", "name"},
	)

	if result != "Aliyan" {
		t.Fatal("HGET failed")
	}
}

func TestListCommands(t *testing.T) {
	db := NewDatabase()
	tx := &Transaction{}

	if err := tx.Begin(db); err != nil {
		t.Fatal(err)
	}

	HandleCollection(
		db, tx, "RPUSH",
		[]string{"fruits", "apple"},
	)

	HandleCollection(
		db, tx, "LPUSH",
		[]string{"fruits", "orange"},
	)

	result, _ := HandleCollection(
		db, tx, "LRANGE",
		[]string{"fruits", "0", "-1"},
	)

	if result != "orange\napple" {
		t.Fatal("List commands failed")
	}
}

func TestReplay(t *testing.T) {
	db := NewDatabase()

	record := LogRecord{
		Command: "SET",
		Args:    []string{"key", "value"},
	}

	if err := ApplyRecord(db, record); err != nil {
		t.Fatal(err)
	}

	value, found := db.Get("key")

	if !found || value != "value" {
		t.Fatal("Log replay failed")
	}
}

func TestUnboundedRange(t *testing.T) {
	db := NewDatabase()

	db.Set("a", "1")
	db.Set("b", "2")
	db.Set("c", "3")

	expected := []string{"b", "c"}

	if result := db.Range("b", ""); !reflect.DeepEqual(result, expected) {
		t.Fatalf("Expected %v, got %v", expected, result)
	}

	expected = []string{"a", "b"}

	if result := db.Range("", "b"); !reflect.DeepEqual(result, expected) {
		t.Fatalf("Expected %v, got %v", expected, result)
	}
}

func TestNestedTransaction(t *testing.T) {
	db := NewDatabase()
	tx := &Transaction{}

	if err := tx.Begin(db); err != nil {
		t.Fatal(err)
	}

	if err := tx.Begin(db); err == nil {
		t.Fatal("Nested transaction should be rejected")
	}
}

func TestInactiveTransaction(t *testing.T) {
	db := NewDatabase()
	tx := &Transaction{}

	if err := tx.Commit(); err == nil {
		t.Fatal("Commit without transaction should fail")
	}

	if err := tx.Abort(db); err == nil {
		t.Fatal("Abort without transaction should fail")
	}
}

func TestListPop(t *testing.T) {
	db := NewDatabase()
	tx := &Transaction{}

	if err := tx.Begin(db); err != nil {
		t.Fatal(err)
	}

	HandleCollection(db, tx, "RPUSH", []string{"list", "a"})
	HandleCollection(db, tx, "RPUSH", []string{"list", "b"})
	HandleCollection(db, tx, "RPUSH", []string{"list", "c"})

	result, _ := HandleCollection(db, tx, "LPOP", []string{"list"})

	if result != "a" {
		t.Fatalf("Expected a, got %s", result)
	}

	result, _ = HandleCollection(db, tx, "RPOP", []string{"list"})

	if result != "c" {
		t.Fatalf("Expected c, got %s", result)
	}

	result, _ = HandleCollection(
		db, tx, "LRANGE", []string{"list", "0", "-1"},
	)

	if result != "b" {
		t.Fatalf("Expected b, got %s", result)
	}
}

func TestHashOverwrite(t *testing.T) {
	db := NewDatabase()
	tx := &Transaction{}

	if err := tx.Begin(db); err != nil {
		t.Fatal(err)
	}

	HandleCollection(
		db, tx, "HSET", []string{"user", "name", "old"},
	)

	result, _ := HandleCollection(
		db, tx, "HSET", []string{"user", "name", "new"},
	)

	if result != "0" {
		t.Fatal("Existing hash field should be overwritten")
	}

	result, _ = HandleCollection(
		db, tx, "HGET", []string{"user", "name"},
	)

	if result != "new" {
		t.Fatalf("Expected new, got %s", result)
	}
}
