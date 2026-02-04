package campaign

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

var (
	contacts = []Contact{
		*NewContact("John Doe", "john@example.com"),
		*NewContact("Jane Smith", "jane@example.com"),
	}

	campaign, _ = NewCampaign("New Product Launch", "Check out our new product!", contacts)
)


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
	assert.EqualError(err, "Subject must not be blank")
}

func Test_NewCampaign_EmptyContent_ReturnsError(t *testing.T) {
	assert := assert.New(t)

	_, err := NewCampaign("Subject", "", contacts)
	assert.NotNil(err, "expected error when content is empty")
	assert.EqualError(err, "Content must not be blank")
}

func Test_NewCampaign_EmptyContacts_ReturnsError(t *testing.T) {
	assert := assert.New(t)

	_, err := NewCampaign("Subject", "Content", []Contact{})
	assert.NotNil(err, "expected error when contacts list is empty")
	assert.EqualError(err, "At least one contact is required")
}