package campaign

import "time"

type Contact struct {
	Name  string
	Email string
}

type Campaign struct {
	ID          string
	Subject     string
	Content     string
	Contacts 	[]Contact
	CreatedAt   time.Time
}