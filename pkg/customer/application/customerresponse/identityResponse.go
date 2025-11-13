package customerresponse

type IdentityResponse struct {
	Index            int    `json:"index"`
	ID               string `json:"id,omitempty"`
	IdentityTypeID   string `json:"identity_type_id"`
	IdentityTypeName string `json:"identity_type_name,omitempty"`
	IdentityNo       string `json:"identity_no"`
	EffectiveDate    string `json:"effective_date"`
	ExpiredDate      string `json:"expired_date"`
	IsLifeTime       bool   `json:"is_life_time"`
	Status           string `json:"status"`
}
