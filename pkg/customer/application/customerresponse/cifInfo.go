package customerresponse

type CIFInfo struct {
	CIF                    string `json:"cif"`
	InvestorType           string `json:"investor_type"`
	MotherMaidenName       string `json:"mother_maiden_name"`
	FullName               string `json:"full_name"`
	IDNumber               string `json:"id_number"`
	TDPNumber              string `json:"tdp_number"`
	SKD                    string `json:"skd"`
	SID                    string `json:"sid"`
	FundUnitAccount        string `json:"fund_unit_account"`
	SubRegistry            string `json:"sub_registry"`
	AIDNumber              string `json:"aid_number"`
	AIDNumberDiaspora      string `json:"aid_number_diaspora"`
	KMILNNumber            string `json:"kmiln_number"`
	KMILNNationality       string `json:"kmiln_nationality"`
	FrontNameKMILN         string `json:"front_name_kmiln"`
	LastNameKMILN          string `json:"last_name_kmiln"`
	AMLWatchlist           string `json:"aml_watchlist"`
	SIDGovBond             string `json:"sid_gov_bond"`
	SIDCorpBond            string `json:"sid_corp_bond"`
	SIDDiasporaBond        string `json:"sid_diaspora_bond"`
	NickName               string `json:"nick_name"`
	TitleBeforeNameID      string `json:"title_before_name_id"`
	TitleAfterNameID       string `json:"title_after_name_id"`
	IDTypeID               string `json:"id_type_id"`
	IDExpDate              string `json:"id_exp_date"`
	PlaceOfBirthID         string `json:"place_of_birth"`
	DateOfBirth            string `json:"date_of_birth"`
	NPWP                   string `json:"npwp"`
	NPWPRegDate            string `json:"npwp_reg_date"`
	Gender                 string `json:"gender"`
	NumberOfDependent      int    `json:"number_of_dependent"`
	LastEducation          string `json:"last_education"`
	MaritalStatusID        string `json:"marital_status_id"`
	NationalityID          string `json:"nationality_id"`
	ReligionID             string `json:"religion_id"`
	SegmentID              string `json:"segment_id"`
	MainIncomePerYearID    string `json:"main_income_per_year_id"`
	Division               string `json:"division"`
	Position               string `json:"position"`
	Occupation             string `json:"occupation"`
	OccupationID           string `json:"occupation_id"`
	DeedOfEstablishment    string `json:"deed_of_establishment_number"`
	PlaceOfEstablishmentID string `json:"place_of_establishment_id"`
	DateOfEstablishment    string `json:"date_of_establishment"`
	CharacteristicID       string `json:"characteristic_id"`
	DomicileID             string `json:"domicile_id"`
	TypeOfBusinessID       string `json:"type_of_business_id"`
	LineOfBusiness         string `json:"line_of_business"`
	Status                 string `json:"status"`
	Country                string `json:"country"`

	BankAccounts    []BankAccountInfo        `json:"bank_accounts"`
	CustomerAddress []CorrespondenceResponse `json:"customer_address"`
	Identity        []IdentityResponse       `json:"identitys"`
}
