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

func NewContact(name, email string) (*Contact, error) {

	if name == "" {
		return nil, errors.New("Name must not be blank")
	}

	if email == "" {
		return nil, errors.New("Email must not be blank")
	}

	return &Contact{
		Name:  name,
		Email: email,
	}, nil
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