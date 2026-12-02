package main

import (
	"bufio"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"golang.org/x/term"
)

type contact struct {
	name  string
	phone string
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	if err := login(scanner); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	contacts := make(map[string]contact)

	fmt.Println("Contact book")
	fmt.Println("Commands: add, find, list, delete, quit")

	for {
		command, ok := prompt(scanner, "> ")
		if !ok {
			if err := scanner.Err(); err != nil {
				fmt.Fprintln(os.Stderr, "Could not read input:", err)
				os.Exit(1)
			}
			return
		}

		switch strings.ToLower(command) {
		case "add":
			name, ok := prompt(scanner, "Name: ")
			if !ok {
				continue
			}
			if name == "" {
				fmt.Println("Enter a name.")
				continue
			}
			phone, ok := prompt(scanner, "Phone: ")
			if !ok {
				continue
			}
			if phone == "" {
				fmt.Println("Enter a phone number.")
				continue
			}

			contacts[strings.ToLower(name)] = contact{name: name, phone: phone}
			fmt.Println("Saved", name)

		case "find", "delete":
			name, ok := prompt(scanner, "Name: ")
			if !ok {
				continue
			}

			key := strings.ToLower(name)
			entry, exists := contacts[key]
			if !exists {
				fmt.Println("Contact not found.")
				continue
			}

			if strings.EqualFold(command, "delete") {
				delete(contacts, key)
				fmt.Println("Deleted", entry.name)
			} else {
				fmt.Printf("%s: %s\n", entry.name, entry.phone)
			}

		case "list":
			if len(contacts) == 0 {
				fmt.Println("No contacts yet.")
				continue
			}

			keys := make([]string, 0, len(contacts))
			for key := range contacts {
				keys = append(keys, key)
			}
			sort.Strings(keys)

			for _, key := range keys {
				entry := contacts[key]
				fmt.Printf("%s: %s\n", entry.name, entry.phone)
			}

		case "quit":
			return
		case "":
			continue
		default:
			fmt.Println("Commands: add, find, list, delete, quit")
		}
	}
}

func login(scanner *bufio.Scanner) error {
	expectedUsername := strings.TrimSpace(os.Getenv("CONTACT_BOOK_USERNAME"))
	expectedPassword := os.Getenv("CONTACT_BOOK_PASSWORD")
	if expectedUsername == "" || expectedPassword == "" {
		return errors.New("set CONTACT_BOOK_USERNAME and CONTACT_BOOK_PASSWORD before running the contact book")
	}

	username, ok := prompt(scanner, "Username: ")
	if !ok {
		return loginInputError(scanner)
	}

	password, err := readPassword(scanner)
	if err != nil {
		return err
	}

	expectedHash := sha256.Sum256([]byte(expectedPassword))
	passwordHash := sha256.Sum256(password)
	passwordMatches := subtle.ConstantTimeCompare(passwordHash[:], expectedHash[:]) == 1
	if username != expectedUsername || !passwordMatches {
		return errors.New("invalid username or password")
	}
	return nil
}

func readPassword(scanner *bufio.Scanner) ([]byte, error) {
	fd := int(os.Stdin.Fd())
	if term.IsTerminal(fd) {
		return readTerminalPassword(fd)
	}

	fmt.Print("Password: ")
	if !scanner.Scan() {
		return nil, loginInputError(scanner)
	}
	return scanner.Bytes(), nil
}

func readTerminalPassword(fd int) ([]byte, error) {
	state, err := term.MakeRaw(fd)
	if err != nil {
		return nil, fmt.Errorf("could not configure password input: %w", err)
	}

	terminal := term.NewTerminal(struct {
		io.Reader
		io.Writer
	}{os.Stdin, os.Stdout}, "")
	password, readErr := terminal.ReadPassword("Password: ")
	if restoreErr := term.Restore(fd, state); restoreErr != nil {
		return nil, fmt.Errorf("could not restore terminal: %w", restoreErr)
	}
	if readErr != nil {
		return nil, fmt.Errorf("could not read password: %w", readErr)
	}
	return []byte(password), nil
}

func loginInputError(scanner *bufio.Scanner) error {
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("could not read login: %w", err)
	}
	return fmt.Errorf("could not read login: %w", io.EOF)
}

func prompt(scanner *bufio.Scanner, label string) (string, bool) {
	fmt.Print(label)
	if !scanner.Scan() {
		return "", false
	}
	return strings.TrimSpace(scanner.Text()), true
}
