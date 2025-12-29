package main

import (
	"bufio"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	// "os"

	"github.com/drako02/read-later/internal"
	_ "github.com/mattn/go-sqlite3"
)

func Migrate(db *sql.DB) {
	reminders := `
		CREATE TABLE IF NOT EXISTS reminders (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			link TEXT NOT NULL,
			remind_at DATETIME
		);
	`

	_, err := db.Exec(reminders)
	if err != nil {
		log.Fatalf("Failed to create reminders table:  %v", err)
	}

	// log.Println("Database migration completed successfully")

}

func main() {
	// DB setup
	db, err := sql.Open("sqlite3", "./myreminders.db")
	if err != nil {
		panic(err)
	}

	Migrate(db)

	defer db.Close()

	var reloadChan = make(chan struct{})

	go internal.WatchReminders(db, reloadChan)

	linkFlag := flag.String("link", "", "URL to remind")
	atFlag := flag.String("at", "", "when to remind (e.g., '2025-12-30 15:04:05')")
	interactiveFlag := flag.Bool("i", false, "Run in interactive mode")

	flag.Parse()

	if *interactiveFlag {
		reader := bufio.NewReader(os.Stdin)
		for {
			fmt.Print("Enter Link: ")
			linkInput, err := reader.ReadString('\n')
			if err != nil {
				fmt.Fprintln(os.Stderr, "Error: ", err)
				break
			}
			linkInput = strings.TrimSpace(linkInput)

			fmt.Print("Enter time (e.g., '2025-12-30 15:04:05'): ")
			timeInput, err := reader.ReadString('\n')
			if err != nil {
				fmt.Fprintln(os.Stderr, "Error: ", err)
				break
			}
			timeInput = strings.TrimSpace(timeInput)

			remindAt, err := time.Parse("2006-01-02 15:04:05", timeInput)
			if err != nil {
				fmt.Fprintln(os.Stderr, "Invalid time format: ", err)
				continue
			}

			reminder, err := internal.AddReminder(db, linkInput, remindAt, reloadChan)
			if err != nil {
				// log.Fatalf("Failed to add reminder: %v", err)
				fmt.Fprintln(os.Stderr, "Failed to add reminder: ", err)
				continue
			}

			fmt.Printf("Reminder saved! ID: %d\n", reminder.Id)

		}
	}

	// TODO might have to look into parsing for valid urls

	remindAt, err := time.Parse("2006-01-02 15:04:05", *atFlag)
	if err != nil {
		log.Fatalf("Invalid time format: %v", err)
	}

	reminder, err := internal.AddReminder(db, *linkFlag, remindAt, reloadChan)
	if err != nil {
		log.Fatalf("Failed to add reminder: %v", err)
	}

	fmt.Printf("Reminder saved! ID: %d\n", reminder.Id)
	select {}
}
