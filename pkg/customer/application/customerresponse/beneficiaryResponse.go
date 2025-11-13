package customerresponse

type BeneficiaryResponse struct {
	Index            int    `json:"index"`
	ID               string `json:"id"`
	Name             string `json:"name"`
	Address          string `json:"address"`
	IdentityTypeID   string `json:"identity_type_id"`
	IdentityTypeName string `json:"identity_type_name,omitempty"`
	IdentityNumber   string `json:"identity_number"`
	Relationship     string `json:"relationship"`
	Email            string `json:"email"`
	PhoneNumber      string `json:"phone_number"`
}
