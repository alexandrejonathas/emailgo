package campaign

import (
	"errors"
	"testing"

	"github.com/alexandrejonathas/emailgo/internal/contracts"
	"github.com/stretchr/testify/assert"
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

func Test_Create_Save_Campaign_With_Error(t *testing.T) {
	request := contracts.NewCampaignRequest{
		Subject: "",
		Content: "This is the content of the campaign.",
		Contacts: []contracts.NewContactRequest{
			{Name: "John Doe", Email: "john@example.com"},
		},
	}

	service := Service{}

	_, err := service.CreateCampaign(request)

	if err == nil {
		t.Error("Expected error when creating campaign with empty subject, got nil")
	}

}

func Test_Create_Save_Campaign_With_Database_Error(t *testing.T) {

	request := contracts.NewCampaignRequest{
		Subject: "New Campaign",
		Content: "This is the content of the campaign.",
		Contacts: []contracts.NewContactRequest{
			{Name: "John Doe", Email: "john@example.com"},
		},
	}

	RepositoryMock := new(MockRepository)
	RepositoryMock.On("Save", mock.Anything).Return(errors.New("error to save database"))

	service := Service{ repository: RepositoryMock }

	_, err := service.CreateCampaign(request)

	if err == nil {
		t.Error("Expected error when creating campaign with empty subject, got nil")
	}

	assert := assert.New(t)
	assert.EqualError(err, "error to save database")
}