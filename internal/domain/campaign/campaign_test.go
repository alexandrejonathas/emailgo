package campaign

import (
	"testing"
	"time"

	"github.com/jaswdr/faker"
	"github.com/stretchr/testify/assert"
)

var (

	contact1, _	= NewContact("John Doe", "john@example.com")
	contact2, _ = NewContact("Jane Smith", "jane@example.com")

	contacts = []Contact{
		*contact1,
		*contact2,
	}

	campaign, _ = NewCampaign("New Product Launch", "Check out our new product!", contacts)

	fakerData = faker.New()
)

func Test_NewContact_CreateContact(t *testing.T) {
	assert := assert.New(t)

	contact, _ := NewContact("John Doe", "john@example.com")

	assert.Equal("John Doe", contact.Name, "expected contact name to match")
	assert.Equal("john@example.com", contact.Email, "expected contact email to match")
}

func Test_NewContact_EmptyName_ReturnsError(t *testing.T) {
	assert := assert.New(t)

	_, err := NewContact("", "john@example.com")
	assert.NotNil(err, "expected error when name is empty")
	assert.EqualError(err, "Name is required")
}

func Test_NewContact_EmptyEmail_ReturnsError(t *testing.T) {
	assert := assert.New(t)

	_, err := NewContact("John Doe", "")
	assert.NotNil(err, "expected error when email is empty")
	assert.EqualError(err, "Email is required")
}

func Test_NewCampaign_CreateCampaign(t *testing.T) {
	assert := assert.New(t)

	assert.Equal("New Product Launch", campaign.Subject, "expected subject to match")
	assert.Equal("Check out our new product!", campaign.Content, "expected content to match")
	assert.Equal(2, len(campaign.Contacts), "expected number of contacts to match")
}


func Test_NewCampaign_ID_IsNotNil(t *testing.T) {
	assert := assert.New(t)

	assert.NotNil(campaign.ID, "expected campaign ID to not be nil")
	assert.NotEmpty(campaign.ID, "expected campaign ID to be set")
}

func Test_NewCampaign_CreatedAt_MustBeNow(t *testing.T) {
	assert := assert.New(t)

	assert.NotEqual(time.Time{}, campaign.CreatedAt, "expected CreatedAt to be set to a non-zero date")
	assert.WithinDuration(campaign.CreatedAt, time.Now(), time.Second, "expected CreatedAt to be recent")
}

func Test_NewCampaign_EmptySubject_ReturnsError(t *testing.T) {
	assert := assert.New(t)

	_, err := NewCampaign("", "Content", contacts)
	assert.NotNil(err, "expected error when subject is empty")
	assert.EqualError(err, "Subject is required")
}

func Test_NewCampaign_EmptyContent_ReturnsError(t *testing.T) {
	assert := assert.New(t)

	_, err := NewCampaign("Subject", "", contacts)
	assert.NotNil(err, "expected error when content is empty")
	assert.EqualError(err, "Content is required")
}

func Test_NewCampaign_Content_Greater1024(t *testing.T) {
	assert := assert.New(t)

	_, err := NewCampaign("Subject", fakerData.Lorem().Text(1035), contacts)

	assert.EqualError(err, "Content exceeds the maximum length of 1024")
}


func Test_NewCampaign_EmptyContacts_ReturnsError(t *testing.T) {
	assert := assert.New(t)

	_, err := NewCampaign("Subject", "Content", []Contact{})
	assert.NotNil(err, "expected error when contacts list is empty")
	assert.EqualError(err, "Contacts the minimum length is 1")
}