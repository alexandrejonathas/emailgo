package campaign

import "github.com/alexandrejonathas/emailgo/internal/contracts"

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) CreateCampaign(request contracts.NewCampaignRequest) (*Campaign, error) {
	var contacts []Contact
	for _, contactReq := range request.Contacts {
		contact, err := NewContact(contactReq.Name, contactReq.Email)
		if err == nil {
			contacts = append(contacts, *contact)
		}
	}

	campaign, err := NewCampaign(request.Subject, request.Content, contacts)
	if err != nil {
		return nil, err
	}

	err = s.repository.Save(campaign)
	if err != nil {
		return nil, err
	}

	return campaign, nil
}