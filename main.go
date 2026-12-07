package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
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

		case "EXIT":
			return

		default:
			fmt.Println("ERROR")
		}
	}
}
