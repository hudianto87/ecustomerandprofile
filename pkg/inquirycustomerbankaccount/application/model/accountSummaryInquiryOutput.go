package v2inquirycustomerbankaccountapplicationmodel

type AccountSummaryInquiryOutput struct {
	Cif                    string                      `json:"cif"`
	FullName               string                      `json:"full_name"`
	Status                 string                      `json:"status"`
	Country                string                      `json:"country"`
	SegmentID              string                      `json:"segment_id"`
	BankAccounts           []BankAccountSummaryInquiry `json:"bank_accounts"`
	CustomerAddress        []Address                   `json:"customer_address"`
	IDNumber               string                      `json:"id_number"`
	IDTypeID               string                      `json:"id_type_id"`
	IDExpDate              string                      `json:"id_exp_date"`
	NPWP                   string                      `json:"npwp"`
	NPWPRegDate            string                      `json:"npwp_reg_date"`
	TDPNumber              *string                     `json:"tdp_number"`
	SKD                    *string                     `json:"skd"`
	SIUP                   *string                     `json:"siup"`
	KMILNNumber            *string                     `json:"kmiln_number"`
	KMILNNationality       *string                     `json:"kmiln_nationality"`
	FrontNameKMILN         *string                     `json:"front_name_kmiln"`
	LastNameKMILN          *string                     `json:"last_name_kmiln"`
	AMLWatchlist           *string                     `json:"aml_watchlist"`
	TitleBeforeNameID      string                      `json:"title_before_name_id"`
	DateOfBirth            string                      `json:"date_of_birth"`
	Gender                 string                      `json:"gender"`
	MaritalStatusID        string                      `json:"marital_status_id"`
	NationalityID          *string                     `json:"nationality_id"`
	ReligionID             string                      `json:"religion_id"`
	LastEducation          *string                     `json:"last_education"`
	Occupation             string                      `json:"occupation"` // TODO: change later
	Position               string                      `json:"position"`
	NumberOfDependent      int                         `json:"number_of_dependent"`
	Division               string                      `json:"division"`
	PlaceOfBirth           string                      `json:"place_of_birth"`
	TitleAfterName         string                      `json:"title_after_name"`
	NickName               string                      `json:"nick_name"`
	MainIncomePerYear      string                      `json:"main_income_per_year"`
	DeedOfEstablishment    string                      `json:"deed_of_establishment"`
	DateOfEstablishment    string                      `json:"date_of_establishment"`
	CharacteristicID       *string                     `json:"characteristic_id"`
	DomicileID             string                      `json:"domicile_id"`
	PlaceOfEstablishmentID string                      `json:"place_of_establishment_id"`
	TypeOfBusinessID       string                      `json:"type_of_business_id"`
	LineOfBusiness         string                      `json:"line_of_business"`
	FileName               *string                     `json:"file_name"`
}

type BankAccountSummaryInquiry struct {
	IDCustBankAccount *string `json:"id_cust_bank_account"`
	BankBranchID      string  `json:"bank_branch_id"`
	BankID            string  `json:"bank_id"`
	BankName          string  `json:"bank_name"`
	AccountType       string  `json:"account_type"`
	AccountTypeName   string  `json:"account_type_name"`
	AccountNumber     string  `json:"account_number"`
	AccountName       string  `json:"account_name"`
	Currency          string  `json:"currency"`
	CurrencyName      string  `json:"currency_name"`
	AvailableBalance  float64 `json:"available_balance"`
	LedgerBalance     float64 `json:"ledger_balance"`
	Desc              string  `json:"desc"`
	Branch            string  `json:"branch"`
	Status            string  `json:"status"`
	IsTaxAmnesty      string  `json:"is_tax_amnesty"`
}

type Address struct {
	Address       string `json:"address"`
	AddressTypeID string `json:"address_type_id"`
	Phone         string `json:"phone"`
	PostalCode    string `json:"postal_code"`
	CountryID     string `json:"country_id"`
}
