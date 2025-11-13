package customerresponse

type ContactPersonResponse struct {
	Index               int    `json:"index"`
	ID                  string `json:"id"`
	FirstName           string `json:"first_name"`
	MiddleName          string `json:"middle_name"`
	LastName            string `json:"last_name"`
	FullName            string `json:"full_name"`
	PlaceOfBirth        string `json:"place_of_birth"`
	DateOfBirth         string `json:"date_of_birth"`
	Gender              string `json:"gender"`
	MaritalStatusID     string `json:"marital_status_id"`
	MotherName          string `json:"mother_name"`
	Education           string `json:"education"`
	TaxNumber           string `json:"tax_number"`
	TaxRegistrationDate string `json:"tax_registration_date"`
	IdentityTypeID      string `json:"identity_type_id"`
	IdentityNo          string `json:"identity_no"`
	RegistrationDate    string `json:"registration_date"`
	ExpiredDate         string `json:"expired_date"`
	ReligionID          string `json:"religion_id"`
	NationalityID       string `json:"nationality_id"`
	PhoneNumber         string `json:"phone_number"`
	MobilePhoneNumber   string `json:"mobile_phone_number"`
	Email               string `json:"email"`
	FaxNumber           string `json:"fax_number"`
	Address             string `json:"address"`
	CityID              string `json:"city_id"`
	ProvinceID          string `json:"province_id"`
	PostalCode          string `json:"postal_code"`
	IsContact           bool   `json:"is_contact"`
	CountryID           string `json:"country_id"`
	AuthorizationType   string `json:"authorization_type"`
	Position            string `json:"position"`
	OfficeNumber        string `json:"office_number"`
	SeqNo               int64  `json:"seq_no"`
}
