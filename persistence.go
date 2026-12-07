package main

import (
	"encoding/json"
	"fmt"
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
	defer func() {
		if err := file.Close(); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}()

	record := LogRecord{
		Command: command,
		Args:    args,
	}

	if err := json.NewEncoder(file).Encode(record); err != nil {
		return err
	}

	return file.Sync()
}

// ApplyRecord replays a stored database operation.
func ApplyRecord(db *Database, record LogRecord) error {
	switch record.Command {

	case "SET":
		if len(record.Args) != 2 {
			return fmt.Errorf("invalid SET record")
		}
		db.Set(record.Args[0], record.Args[1])

	case "DEL":
		if len(record.Args) != 1 {
			return fmt.Errorf("invalid DEL record")
		}
		db.Delete(record.Args[0])

	case "MSET":
		if len(record.Args)%2 != 0 {
			return fmt.Errorf("invalid MSET record")
		}
		for i := 0; i < len(record.Args); i += 2 {
			db.Set(record.Args[i], record.Args[i+1])
		}

	case "EXPIREAT":
		if len(record.Args) != 2 {
			return fmt.Errorf("invalid EXPIREAT record")
		}

		timestamp, err := strconv.ParseInt(
			record.Args[1], 10, 64,
		)
		if err != nil {
			return err
		}

		db.ExpireAt(record.Args[0], timestamp)

	case "FLUSHDB":
		db.Flush()

	case "TRANSACTION":
		if len(record.Args) != 1 {
			return fmt.Errorf("invalid transaction record")
		}

		var records []LogRecord

		if err := json.Unmarshal(
			[]byte(record.Args[0]), &records,
		); err != nil {
			return err
		}

		for _, operation := range records {
			if err := ApplyRecord(db, operation); err != nil {
				return err
			}
		}

	default:
		return fmt.Errorf("unknown log command: %s", record.Command)
	}

	return nil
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
	defer func() {
		if err := file.Close(); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}()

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

		if err := ApplyRecord(db, record); err != nil {
			return err
		}
	}
}
