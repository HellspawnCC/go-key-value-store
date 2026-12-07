package main

import (
	"encoding/json"
	"io"
	"os"
	"strconv"
)

// LogRecord represents a persistent database operation.
type LogRecord struct {
	Command string
	Args    []string
}

// AppendLog saves an operation to disk immediately.
func AppendLog(command string, args ...string) error {
	file, err := os.OpenFile(
		"data.db",
		os.O_CREATE|os.O_WRONLY|os.O_APPEND,
		0644,
	)
	if err != nil {
		return err
	}
	defer file.Close()

	record := LogRecord{
		Command: command,
		Args:    args,
	}

	if err := json.NewEncoder(file).Encode(record); err != nil {
		return err
	}

	return file.Sync()
}

// LoadDatabase rebuilds the index from the append-only log.
func LoadDatabase(db *Database) error {
	file, err := os.OpenFile(
		"data.db",
		os.O_CREATE|os.O_RDONLY,
		0644,
	)
	if err != nil {
		return err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)

	for {
		var record LogRecord

		err := decoder.Decode(&record)

		if err == io.EOF {
			return nil
		}

		if err != nil {
			return err
		}

		switch record.Command {

		case "SET":
			db.Set(record.Args[0], record.Args[1])

		case "DEL":
			db.Delete(record.Args[0])

		case "MSET":
			for i := 0; i < len(record.Args); i += 2 {
				db.Set(record.Args[i], record.Args[i+1])
			}

		case "EXPIREAT":
			timestamp, err := strconv.ParseInt(
				record.Args[1], 10, 64,
			)
			if err != nil {
				return err
			}
			db.ExpireAt(record.Args[0], timestamp)

		case "FLUSHDB":
			db.Flush()
		}
	}
}
