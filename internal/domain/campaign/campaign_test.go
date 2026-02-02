package campaign

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)


func TestNewCampaign(t *testing.T) {
	assert := assert.New(t)

	contacts := []Contact{
		*NewContact("John Doe", "john@example.com"),
		*NewContact("Jane Smith", "jane@example.com"),
	}

	campaign := NewCampaign("New Product Launch", "Check out our new product!", contacts)

	assert.NotEmpty(campaign.ID, "expected campaign ID to be set")
	assert.Equal("New Product Launch", campaign.Subject, "expected subject to match")
	assert.Equal("Check out our new product!", campaign.Content, "expected content to match")
	assert.Equal(2, len(campaign.Contacts), "expected number of contacts to match")
	assert.WithinDuration(campaign.CreatedAt, time.Now(), time.Second, "expected CreatedAt to be recent")
}