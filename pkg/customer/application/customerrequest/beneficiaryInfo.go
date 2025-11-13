package customerrequest

type BeneficiaryInfo struct {
	ID             string `json:"id"`
	Name           string `json:"name" `
	Address        string `json:"address"`
	IdentityTypeID string `json:"identity_type_id" `
	IdentityNumber string `json:"identity_number" `
	Relationship   string `json:"relationship" `
	Email          string `json:"email"`
	PhoneNumber    string `json:"phone_number"`
}
