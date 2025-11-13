package sbninquiryinvestormodel

type SBNInquiryInvestorOutput struct {
	SID                   string
	Name                  string
	IDNumber              string
	BirthPlace            string
	BirthDate             string
	GenderCode            string
	Gender                *string
	OccupationCode        string
	Occupation            *string
	Address               string
	CityCode              string
	City                  *string
	ProvinceCode          string
	Province              *string
	Mobile                string
	Phone                 *string
	Email                 string
	IsAML                 bool
	InvestorBankAccounts  []InvestorBankAccount
	InvestorSubRegistries []InvestorSubRegistry
}

type InvestorBankAccount struct {
	BankCode    string
	Bank        string
	AccountNo   string
	AccountName string
}

type InvestorSubRegistry struct {
	SubRegAccountName string
	SubRegAccountNo   string
	SubRegCode        string
	SubReg            string
	ParticipantCode   string
	ParticipantName   string
}
