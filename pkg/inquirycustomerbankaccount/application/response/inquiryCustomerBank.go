package v2inquirycustomerbankaccountapplicationresponse

type InquiryCustomerBankResponse struct {
	CIF             string            `json:"CIF"`
	BankAccountList []BankAccountList `json:"BankAccountList"`
}

type BankAccountList struct {
	AccountNo        string  `json:"AccountNo"`
	AccountName      string  `json:"AccountName"`
	AccountType      string  `json:"AccountType"`
	Currency         string  `json:"Currency"`
	AvailableBalance float64 `json:"AvailableBalance"`
	LedgerBalance    float64 `json:"LedgerBalance"`
	AccountDesc      string  `json:"AccountDesc"`
}
