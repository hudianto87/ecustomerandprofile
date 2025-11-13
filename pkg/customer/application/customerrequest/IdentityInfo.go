package customerrequest

type IdentityInfo struct {
	ID               string `json:"id"`
	IdentityTypeID   string `json:"identity_type_id"`
	IdentityTypeName string `json:"identity_type_name"`
	IdentityNo       string `json:"identity_no"`
	EffectiveDate    string `json:"effective_date"`
	ExpiredDate      string `json:"expired_date"`
	IsLifeTime       bool   `json:"is_life_time"`
	Status           string `json:"status"`
}
