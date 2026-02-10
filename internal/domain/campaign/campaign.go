package campaign

import (
	"time"

	internalvalidators "github.com/alexandrejonathas/emailgo/internal/internal-validators"
	"github.com/google/uuid"
)

type Contact struct {
	Name  string `validate:"required"`
	Email string `validate:"required,email"`
}

func NewContact(name, email string) (*Contact, error) {

	contact := &Contact{
		Name:  name,
		Email: email,
	}

	err := internalvalidators.ValidateStruct(contact)
	if err != nil {
		return nil, err
	}

	return contact, nil
}

type Campaign struct {
	ID          string `validate:"required,uuid4"`
	Subject     string `validate:"required,min=5,max=100"`
	Content     string `validate:"required,min=5,max=1024"`
	Contacts 	[]Contact `validate:"required,min=1,dive"`
	CreatedAt   time.Time `validate:"required"`
}

func NewCampaign(subject, content string, contacts []Contact) (*Campaign, error) {

	campaign := &Campaign{
		ID:        uuid.NewString(),
		Subject:   subject,
		Content:   content,
		Contacts:  contacts,
		CreatedAt: time.Now(),
	}

	err := internalvalidators.ValidateStruct(campaign)
	if err != nil {
		return nil, err
	}

	return campaign, nil
}