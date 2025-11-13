package riskprofilemodel

type CustomerCoreBankResponse struct {
	Cif                    string                    `json:"cif"`
	FullName               string                    `json:"full_name"`
	Status                 string                    `json:"status"`
	Country                string                    `json:"country"`
	SegmentId              string                    `json:"segment_id"`
	BankAccounts           []CustomerCoreBankAccount `json:"bank_accounts"`
	CustomerAddress        []CustomerCoreBankAddress `json:"customer_address"`
	IdNumber               string                    `json:"id_number"`
	IdTypeId               string                    `json:"id_type_id"`
	IdExpDate              string                    `json:"id_exp_date"`
	Npwp                   string                    `json:"npwp"`
	NpwpRegDate            string                    `json:"npwp_reg_date"`
	TdpNumber              interface{}               `json:"tdp_number"`
	Skd                    interface{}               `json:"skd"`
	Siup                   interface{}               `json:"siup"`
	KmilnNumber            interface{}               `json:"kmiln_number"`
	KmilnNationality       interface{}               `json:"kmiln_nationality"`
	FrontNameKmiln         interface{}               `json:"front_name_kmiln"`
	LastNameKmiln          interface{}               `json:"last_name_kmiln"`
	AmlWatchlist           interface{}               `json:"aml_watchlist"`
	TitleBeforeNameId      string                    `json:"title_before_name_id"`
	DateOfBirth            string                    `json:"date_of_birth"`
	Gender                 string                    `json:"gender"`
	MaritalStatusId        string                    `json:"marital_status_id"`
	NationalityId          interface{}               `json:"nationality_id"`
	ReligionId             string                    `json:"religion_id"`
	LastEducation          interface{}               `json:"last_education"`
	Occupation             string                    `json:"occupation"`
	Position               string                    `json:"position"`
	NumberOfDependent      int                       `json:"number_of_dependent"`
	Division               string                    `json:"division"`
	PlaceOfBirth           string                    `json:"place_of_birth"`
	TitleAfterName         string                    `json:"title_after_name"`
	NickName               string                    `json:"nick_name"`
	MainIncomePerYear      string                    `json:"main_income_per_year"`
	DeedOfEstablishment    string                    `json:"deed_of_establishment"`
	DateOfEstablishment    string                    `json:"date_of_establishment"`
	CharacteristicId       interface{}               `json:"characteristic_id"`
	DomicileId             string                    `json:"domicile_id"`
	PlaceOfEstablishmentId string                    `json:"place_of_establishment_id"`
	TypeOfBusinessId       string                    `json:"type_of_business_id"`
	LineOfBusiness         string                    `json:"line_of_business"`
	FileName               interface{}               `json:"file_name"`
}

type CustomerCoreBankAccount struct {
	IdCustBankAccount interface{} `json:"id_cust_bank_account"`
	BankBranchId      string      `json:"bank_branch_id"`
	BankId            string      `json:"bank_id"`
	BankName          string      `json:"bank_name"`
	AccountType       string      `json:"account_type"`
	AccountTypeName   string      `json:"account_type_name"`
	AccountNumber     string      `json:"account_number"`
	AccountName       string      `json:"account_name"`
	Currency          string      `json:"currency"`
	CurrencyName      string      `json:"currency_name"`
	AvailableBalance  int         `json:"available_balance"`
	LedgerBalance     int         `json:"ledger_balance"`
	Desc              string      `json:"desc"`
	Branch            string      `json:"branch"`
	Status            string      `json:"status"`
	IsTaxAmnesty      string      `json:"is_tax_amnesty"`
}

type CustomerCoreBankAddress struct {
	Address       string `json:"address"`
	AddressTypeId string `json:"address_type_id"`
	Phone         string `json:"phone"`
	PostalCode    string `json:"postal_code"`
	CountryId     string `json:"country_id"`
}
