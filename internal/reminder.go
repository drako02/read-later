package internal

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"
)

type Reminder struct {
	Id       int64
	Link     string
	RemindAt time.Time
}

func AddReminder(db *sql.DB, link string, at time.Time, reloadChan chan struct{}) (Reminder, error) {
	if link == "" {
		return Reminder{}, errors.New("empty link")
	}

	if at.Before(time.Now()) {
		return Reminder{}, errors.New("time must be in the future")
	}

	// sql
	result, err := db.Exec("INSERT INTO reminders (link, remind_at) VALUES (?, ?);", link, at)
	if err != nil {
		return Reminder{}, fmt.Errorf("failed to add reminder: %v", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return Reminder{}, fmt.Errorf("something went wrong: %v", err)
	}

	reloadChan <- struct{}{}

	return Reminder{Id: id, Link: link, RemindAt: at}, nil
}

func getNextReminder(db *sql.DB) (*Reminder, error) {
	var next Reminder
	nextQuery := "SELECT id, link, remind_at FROM reminders WHERE remind_at > ? ORDER BY remind_at ASC LIMIT 1;"
	row := db.QueryRow(nextQuery, time.Now())
	err := row.Scan(&next.Id, &next.Link, &next.RemindAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get next reminder: %v", err)
	}

	return &next, nil
}

func WatchReminders(db *sql.DB, reloadChan <-chan struct{}) {
	for {
		next, err := getNextReminder(db)
		if err != nil {
			log.Printf("watch reminder: %v", err)
		}

		if next == nil {
			select {
			case <-time.After(time.Minute * 5):
				continue

			case <-reloadChan:
				continue
			}
		}

		remindAt := next.RemindAt

		select {
		case <-time.After(time.Until(remindAt)):
			// handle reminder
			// log.Printf("You have a link to open: %s", next.Link)
			notification := NewNativeNotification(next.Link)
			if err := sendReminder(notification); err != nil {
				log.Printf("failed to send reminder: %v", err)
			}
			continue

		case <-reloadChan:
			continue
		}

	}
}

func sendReminder(n Notification) error {
	return n.notify()
}
