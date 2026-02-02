package campaign

import "testing"


func TestNewCampaign(t *testing.T) {
	contacts := []Contact{
		*NewContact("John Doe", "john@example.com"),
		*NewContact("Jane Smith", "jane@example.com"),
	}

	campaign := NewCampaign("New Product Launch", "Check out our new product!", contacts)

	if campaign.Subject != "New Product Launch" {
		t.Errorf("expected subject to be 'New Product Launch', got '%s'", campaign.Subject)
	}

	if campaign.Content != "Check out our new product!" {
		t.Errorf("expected content to be 'Check out our new product!', got '%s'", campaign.Content)
	}

	if len(campaign.Contacts) != 2 {
		t.Errorf("expected 2 contacts, got %d", len(campaign.Contacts))
	}

	if campaign.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set, but it is zero", )
	}
}