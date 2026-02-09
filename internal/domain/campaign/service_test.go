package campaign

import (
	"testing"

	"github.com/alexandrejonathas/emailgo/internal/contracts"
	"github.com/stretchr/testify/mock"
)

type MockRepository struct{
	mock.Mock
}

func (m *MockRepository) Save(campaign *Campaign) error {
	args := m.Called(campaign)
	return args.Error(0)
}


func Test_Create_Save_Campaign(t *testing.T) {
	request := contracts.NewCampaignRequest{
		Subject: "New Campaign",
		Content: "This is the content of the campaign.",
		Contacts: []contracts.NewContactRequest{
			{Name: "John Doe", Email: "john@example.com"},
		},
	}

	RepositoryMock := new(MockRepository)
	//RepositoryMock.On("Save", mock.AnythingOfType("*campaign.Campaign")).Return(nil)
	RepositoryMock.On("Save", mock.MatchedBy(func (campaign *Campaign) bool {
		if campaign.Subject != request.Subject {
			return false
		}

		if campaign.Content != request.Content {
			return false
		}

		if len(campaign.Contacts) != len(request.Contacts) {
			return false
		}
		
		return true
	})).Return(nil)

	service := Service{repository: RepositoryMock}

	service.CreateCampaign(request)

	RepositoryMock.AssertExpectations(t)
}