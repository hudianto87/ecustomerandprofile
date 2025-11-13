package sbninquiryinvestorresponse

type Sbninquiryinvestorrespons struct {
	SID               string `json:"sid"`
	Name              string `json:"name"`
	IDNumber          string `json:"id_number"`
	BirthPlace        string `json:"birth_place"`
	BirthDate         string `json:"birth_date"`
	GenderCode        string `json:"gender_code"`
	Gender            string `json:"gender,omitempty"`
	OccupationCode    string `json:"occupation_code"`
	Occupation        string `json:"occupation,omitempty"`
	Address           string `json:"address"`
	CityCode          string `json:"city_code"`
	City              string `json:"city,omitempty"`
	ProvinceCode      string `json:"province_code"`
	Province          string `json:"province,omitempty"`
	Mobile            string `json:"mobile"`
	Phone             string `json:"phone,omitempty"`
	Email             string `json:"email"`
	BankCode          string `json:"bank_code"`
	Bank              string `json:"bank"`
	AccountNo         string `json:"account_no"`
	AccountName       string `json:"account_name"`
	SubRegAccountName string `json:"sub_reg_account_name"`
	SubRegAccountNo   string `json:"sub_reg_account_no"`
	SubRegCode        string `json:"sub_reg_code"`
	SubReg            string `json:"sub_reg"`
	ParticipantCode   string `json:"participant_code"`
	ParticipantName   string `json:"participant_name"`
}
