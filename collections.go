package main

import (
	"encoding/json"
	"sort"
	"strconv"
	"strings"
)

// HashField represents a field inside a hash.
type HashField struct {
	Key   string
	Value string
}

// ReadHash retrieves hash fields from the custom index.
func (db *Database) ReadHash(key string) []HashField {
	fields := []HashField{}

	value, found := db.Get(key)
	if found {
		if err := json.Unmarshal([]byte(value), &fields); err != nil {
			return []HashField{}
		}
	}

	return fields
}

// ReadList retrieves list elements from the custom index.
func (db *Database) ReadList(key string) []string {
	items := []string{}

	value, found := db.Get(key)
	if found {
		if err := json.Unmarshal([]byte(value), &items); err != nil {
			return []string{}
		}
	}

	return items
}

// SaveCollection serializes and persists a collection.
func SaveCollection(
	db *Database,
	tx *Transaction,
	key string,
	value any,
) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}

	if err := tx.Write("SET", key, string(data)); err != nil {
		return err
	}

	db.Set(key, string(data))
	return nil
}

// HandleCollection handles hash and list commands.
func HandleCollection(
	db *Database,
	tx *Transaction,
	command string,
	args []string,
) (string, bool) {

	switch command {

	case "HSET":
		if len(args) != 3 {
			return "ERROR", true
		}

		fields := db.ReadHash(args[0])
		updated := false

		for i := range fields {
			if fields[i].Key == args[1] {
				fields[i].Value = args[2]
				updated = true
				break
			}
		}

		if !updated {
			fields = append(fields, HashField{
				Key:   args[1],
				Value: args[2],
			})
		}

		if err := SaveCollection(
			db, tx, args[0], fields,
		); err != nil {
			return "ERROR", true
		}

		if updated {
			return "0", true
		}

		return "1", true

	case "HGET":
		if len(args) != 2 {
			return "ERROR", true
		}

		fields := db.ReadHash(args[0])

		for _, field := range fields {
			if field.Key == args[1] {
				return field.Value, true
			}
		}

		return "NULL", true

	case "HGETALL":
		if len(args) != 1 {
			return "ERROR", true
		}

		fields := db.ReadHash(args[0])

		sort.Slice(fields, func(i, j int) bool {
			return fields[i].Key < fields[j].Key
		})

		result := []string{}

		for _, field := range fields {
			result = append(
				result, field.Key, field.Value,
			)
		}

		return strings.Join(result, " "), true

	case "LPUSH", "RPUSH":
		if len(args) != 2 {
			return "ERROR", true
		}

		items := db.ReadList(args[0])

		if command == "LPUSH" {
			items = append([]string{args[1]}, items...)
		} else {
			items = append(items, args[1])
		}

		if err := SaveCollection(
			db, tx, args[0], items,
		); err != nil {
			return "ERROR", true
		}

		return strconv.Itoa(len(items)), true

	case "LPOP", "RPOP":
		if len(args) != 1 {
			return "ERROR", true
		}

		items := db.ReadList(args[0])

		if len(items) == 0 {
			return "nil", true
		}

		var value string

		if command == "LPOP" {
			value = items[0]
			items = items[1:]
		} else {
			value = items[len(items)-1]
			items = items[:len(items)-1]
		}

		if len(items) == 0 {
			if err := tx.Write("DEL", args[0]); err != nil {
				return "ERROR", true
			}
			db.Delete(args[0])
		} else {
			if err := SaveCollection(db, tx, args[0], items); err != nil {
				return "ERROR", true
			}
		}

		return value, true

	case "LRANGE":
		if len(args) != 3 {
			return "ERROR", true
		}

		start, err1 := strconv.Atoi(args[1])
		stop, err2 := strconv.Atoi(args[2])

		if err1 != nil || err2 != nil {
			return "ERROR", true
		}

		items := db.ReadList(args[0])
		length := len(items)

		if start < 0 {
			start += length
		}

		if stop < 0 {
			stop += length
		}

		if start < 0 {
			start = 0
		}

		if stop >= length {
			stop = length - 1
		}

		if start >= length || stop < start {
			return "", true
		}

		return strings.Join(
			items[start:stop+1], "\n",
		), true
	}

	return "", false
}
