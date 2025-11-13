package customerrequest

type CorrespondenceInfo struct {
	ID            string `json:"id"`
	Primary       bool   `json:"primary" validate:"boolean"`
	AddressTypeID string `json:"address_type_id"`
	Address       string `json:"address"`
	CountryID     string `json:"country_id"`
	ProvinceID    string `json:"province_id"`
	PostalCode    string `json:"postal_code"`
	Phone         string `json:"phone"`
	MobilePhone1  string `json:"mobile_phone_1"`
	MobilePhone2  string `json:"mobile_phone_2"`
	FaxNumber     string `json:"fax_number"`
	Email         string `json:"email" `
	StatementType string `json:"statement_type"`
}
