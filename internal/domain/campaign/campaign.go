package campaign

import (
	"time"

	"github.com/google/uuid"
)

type Contact struct {
	Name  string
	Email string
}

func NewContact(name, email string) *Contact {
	return &Contact{
		Name:  name,
		Email: email,
	}
}

type Campaign struct {
	ID          string
	Subject     string
	Content     string
	Contacts 	[]Contact
	CreatedAt   time.Time
}

func NewCampaign(subject, content string, contacts []Contact) *Campaign {
	return &Campaign{
		ID:        uuid.NewString(),
		Subject:   subject,
		Content:   content,
		Contacts:  contacts,
		CreatedAt: time.Now(),
	}
}