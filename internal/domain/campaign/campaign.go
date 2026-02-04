package campaign

import (
	"errors"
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

func NewCampaign(subject, content string, contacts []Contact) (*Campaign, error) {
	
	if subject == "" {
		return nil, errors.New("Subject must not be blank")
	}

	if content == "" {
		return nil, errors.New("Content must not be blank")
	}

	if len(contacts) == 0 {
		return nil, errors.New("At least one contact is required")
	}
	
	return &Campaign{
		ID:        uuid.NewString(),
		Subject:   subject,
		Content:   content,
		Contacts:  contacts,
		CreatedAt: time.Now(),
	}, nil
}