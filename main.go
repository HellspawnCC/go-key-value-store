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

	if err := LoadDatabase(db); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}

	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" {
			continue
		}

		parts := strings.Fields(line)
		command := strings.ToUpper(parts[0])
		args := parts[1:]

		switch command {

		case "SET":
			if len(args) < 2 {
				fmt.Println("ERROR")
				continue
			}

			value := strings.Join(args[1:], " ")

			if err := AppendLog("SET", args[0], value); err != nil {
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
				fmt.Println("NULL")
			}

		case "DEL":
			if len(args) != 1 {
				fmt.Println("ERROR")
				continue
			}

			if err := AppendLog("DEL", args[0]); err != nil {
				fmt.Println("ERROR")
				continue
			}

			if db.Delete(args[0]) {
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

		case "MSET":
			if len(args) == 0 || len(args)%2 != 0 {
				fmt.Println("ERROR")
				continue
			}

			if err := AppendLog("MSET", args...); err != nil {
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
					value = "NULL"
				}

				values = append(values, value)
			}

			fmt.Println(strings.Join(values, " "))
		case "EXPIRE":
			if len(args) != 2 {
				fmt.Println("ERROR")
				continue
			}

			seconds, err := strconv.ParseInt(args[1], 10, 64)

			if err != nil || seconds < 0 ||
				seconds > 9223372036 {
				fmt.Println("ERROR")
				continue
			}

			if !db.Exists(args[0]) {
				fmt.Println("0")
				continue
			}

			timestamp := time.Now().Add(
				time.Duration(seconds) * time.Second,
			).UnixNano()

			if err := AppendLog(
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

		case "RANGE":
			if len(args) != 2 {
				fmt.Println("ERROR")
				continue
			}

			keys := db.Range(args[0], args[1])
			fmt.Println(strings.Join(keys, " "))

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

			if err := AppendLog(
				"SET", args[0], newValue,
			); err != nil {
				fmt.Println("ERROR")
				continue
			}

			db.Set(args[0], newValue)
			fmt.Println(number)

		case "FLUSHDB":
			if len(args) != 0 {
				fmt.Println("ERROR")
				continue
			}

			if err := AppendLog("FLUSHDB"); err != nil {
				fmt.Println("ERROR")
				continue
			}

			db.Flush()
			fmt.Println("OK")
		case "EXIT":
			return

		default:
			fmt.Println("ERROR")
		}
	}
}
