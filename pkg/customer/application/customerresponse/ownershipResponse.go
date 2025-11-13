package customerresponse

type Ownership struct {
	Index          int     `json:"index"`
	ID             string  `json:"id"`
	Name           string  `json:"name"`
	Position       string  `json:"position"`
	IdentityTypeID string  `json:"identity_type_id"`
	IdentityNumber string  `json:"identity_number"`
	BirthDate      string  `json:"birth_date"`
	NumberOfShares int     `json:"number_of_shares"`
	Percentage     float64 `json:"percentage"`
}
