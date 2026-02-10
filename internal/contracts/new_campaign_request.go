package contracts

type NewContactRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type NewCampaignRequest struct {
	Subject  string              `json:"subject"`
	Content  string              `json:"content"`
	Contacts []NewContactRequest `json:"contacts"`
}