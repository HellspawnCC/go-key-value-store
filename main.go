package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	db := NewDatabase()
	tx := &Transaction{}

	// Recover previously stored database operations.
	if err := LoadDatabase(db); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}

	// Read commands from standard input.
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" {
			continue
		}

		parts := strings.Fields(line)
		command := strings.ToUpper(parts[0])
		args := parts[1:]

		if response, handled := HandleCollection(db, tx, command, args); handled {
			fmt.Println(response)
			continue
		}

		switch command {

		// =========================
		// BASIC COMMANDS
		// =========================

		case "SET":
			if len(args) < 2 {
				fmt.Println("ERROR")
				continue
			}

			value := strings.Join(args[1:], " ")

			if err := tx.Write("SET", args[0], value); err != nil {
				fmt.Println("ERROR")
				continue
			}

			db.Set(args[0], value)
			fmt.Println("OK")

		case "GET":
			if len(args) != 1 {
				fmt.Println("ERROR")
				continue
			}

			value, found := db.Get(args[0])

			if found {
				fmt.Println(value)
			} else {
				fmt.Println("")
			}

		// =========================
		// DELETION AND EXISTENCE
		// =========================

		case "DEL":
			if len(args) != 1 {
				fmt.Println("ERROR")
				continue
			}

			exists := db.Exists(args[0])

			if err := tx.Write("DEL", args[0]); err != nil {
				fmt.Println("ERROR")
				continue
			}

			db.Delete(args[0])

			if exists {
				fmt.Println("1")
			} else {
				fmt.Println("0")
			}

		case "EXISTS":
			if len(args) != 1 {
				fmt.Println("ERROR")
				continue
			}

			if db.Exists(args[0]) {
				fmt.Println("1")
			} else {
				fmt.Println("0")
			}

		// =========================
		// MULTI-KEY OPERATIONS
		// =========================

		case "MSET":
			if len(args) == 0 || len(args)%2 != 0 {
				fmt.Println("ERROR")
				continue
			}

			if err := tx.Write("MSET", args...); err != nil {
				fmt.Println("ERROR")
				continue
			}

			for i := 0; i < len(args); i += 2 {
				db.Set(args[i], args[i+1])
			}

			fmt.Println("OK")

		case "MGET":
			if len(args) == 0 {
				fmt.Println("ERROR")
				continue
			}

			values := make([]string, 0)

			for _, key := range args {
				value, found := db.Get(key)

				if !found {
					value = "nil"
				}

				values = append(values, value)
			}

			fmt.Println(strings.Join(values, "\n"))

		// =========================
		// EXPIRATION COMMANDS
		// =========================

		case "EXPIRE":
			if len(args) != 2 {
				fmt.Println("ERROR")
				continue
			}

			seconds, err := strconv.ParseInt(args[1], 10, 64)

			now := time.Now().UnixNano()
			maxSeconds := (int64(9223372036854775807) - now) /
				int64(time.Second)

			if err != nil || seconds < 0 || seconds > maxSeconds {
				fmt.Println("ERROR")
				continue
			}

			if !db.Exists(args[0]) {
				fmt.Println("0")
				continue
			}

			timestamp := now + seconds*int64(time.Second)

			if err := tx.Write(
				"EXPIREAT",
				args[0],
				strconv.FormatInt(timestamp, 10),
			); err != nil {
				fmt.Println("ERROR")
				continue
			}

			db.ExpireAt(args[0], timestamp)
			fmt.Println("1")

		case "TTL":
			if len(args) != 1 {
				fmt.Println("ERROR")
				continue
			}

			fmt.Println(db.TTL(args[0]))

		// =========================
		// RANGE QUERIES
		// =========================

		case "RANGE":
			if len(args) != 2 {
				fmt.Println("ERROR")
				continue
			}

			keys := db.Range(strings.Trim(args[0], `"`), strings.Trim(args[1], `"`))
			for _, key := range keys {
				fmt.Println(key)
			}
			fmt.Println("END")

		// =========================
		// NUMERIC COUNTERS
		// =========================

		case "INCR", "DECR":
			if len(args) != 1 {
				fmt.Println("ERROR")
				continue
			}

			value, found := db.Get(args[0])
			var number int64

			if found {
				parsed, err := strconv.ParseInt(value, 10, 64)

				if err != nil {
					fmt.Println("ERROR")
					continue
				}

				number = parsed
			}

			if command == "INCR" {
				if number == 9223372036854775807 {
					fmt.Println("ERROR")
					continue
				}

				number++
			} else {
				if number == -9223372036854775808 {
					fmt.Println("ERROR")
					continue
				}

				number--
			}

			newValue := strconv.FormatInt(number, 10)

			if err := tx.Write(
				"SET", args[0], newValue,
			); err != nil {
				fmt.Println("ERROR")
				continue
			}

			db.Set(args[0], newValue)
			fmt.Println(number)

		// =========================
		// TRANSACTION COMMANDS
		// =========================

		case "BEGIN":
			if len(args) != 0 || tx.Begin(db) != nil {
				fmt.Println("ERROR")
			} else {
				fmt.Println("OK")
			}

		case "COMMIT":
			if len(args) != 0 || tx.Commit() != nil {
				fmt.Println("ERROR")
			} else {
				fmt.Println("OK")
			}

		case "ABORT":
			if len(args) != 0 || tx.Abort(db) != nil {
				fmt.Println("ERROR")
			} else {
				fmt.Println("OK")
			}

		// =========================
		// DATABASE MANAGEMENT
		// =========================

		case "FLUSHDB":
			if len(args) != 0 {
				fmt.Println("ERROR")
				continue
			}

			if err := tx.Write("FLUSHDB"); err != nil {
				fmt.Println("ERROR")
				continue
			}

			db.Flush()
			fmt.Println("OK")

		case "EXIT":
			if tx.Active {
				if err := tx.Abort(db); err != nil {
					fmt.Fprintln(os.Stderr, err)
				}
			}
			return

		default:
			fmt.Println("ERROR")
		}
	}

	// Report input errors without interfering with STDOUT.
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}
