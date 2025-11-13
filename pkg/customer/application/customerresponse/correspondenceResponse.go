package customerresponse

type CorrespondenceResponse struct {
	Index           int    `json:"index"`
	ID              string `json:"id,omitempty"`
	Primary         bool   `json:"primary"`
	AddressTypeID   string `json:"address_type_id"`
	AddressTypeName string `json:"address_type_name,omitempty"`
	Address         string `json:"address"`
	CountryID       string `json:"country_id"`
	CountryName     string `json:"country_name,omitempty"`
	ProvinceID      string `json:"province_id"`
	ProvinceName    string `json:"province_name,omitempty"`
	PostalCode      string `json:"postal_code"`
	Phone           string `json:"phone"`
	MobilePhone1    string `json:"mobile_phone_1"`
	MobilePhone2    string `json:"mobile_phone_2"`
	FaxNumber       string `json:"fax_number"`
	Email           string `json:"email"`
	StatementType   string `json:"statement_type"`
}
