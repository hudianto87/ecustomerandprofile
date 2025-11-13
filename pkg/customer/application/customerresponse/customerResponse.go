package customerresponse

import (
	"time"
)

type CustomerResponse struct {
	ID                    string `json:"id"`
	InvestorType          string `json:"investor_type"`
	SIDRequestName        string `json:"sid_request_name,omitempty"`
	CIF                   string `json:"cif"`
	DividenInvestType     string `json:"dividen_invest_type"`
	FirstName             string `json:"first_name"`
	MiddleName            string `json:"middle_name"`
	LastName              string `json:"last_name"`
	FullName              string `json:"full_name"`
	NickName              string `json:"nick_name"`
	FamilyName            string `json:"family_name"`
	CustomerTypeID        string `json:"customer_type_id"`
	CustomerTypeName      string `json:"customer_type_name,omitempty"`
	ReferenceNumber       string `json:"reference_number"`
	ExternalUnitHolder    string `json:"external_unit_holder"`
	SegmentID             string `json:"segment_id"`
	SegmentName           string `json:"segment_name,omitempty"`
	TierID                string `json:"tier_id"`
	TierName              string `json:"tier_name,omitempty"`
	AMLWatchlist          bool   `json:"aml_watchlist"`
	AriaEnabled           bool   `json:"aria_enabled"`
	PlaceOfBirth          string `json:"place_of_birth"`
	DateOfBirth           string `json:"date_of_birth"`
	NationalityID         string `json:"nationality_id"`
	CountryName           string `json:"country_name,omitempty"`
	ReligionID            string `json:"religion_id"`
	ReligionName          string `json:"religion_name,omitempty"`
	MotherMaidenName      string `json:"mother_maiden_name"`
	SpousesName           string `json:"spouses_name"`
	Gender                string `json:"gender"`
	GenderName            string `json:"gender_name,omitempty"`
	NumberOfDependent     int    `json:"number_of_dependent"`
	LastEducation         string `json:"last_education"`
	LastEducationName     string `json:"last_education_name,omitempty"`
	MaritalStatusID       string `json:"marital_status_id"`
	MaritalStatusName     string `json:"marital_status_name,omitempty"`
	TitleBeforeNameID     string `json:"title_before_name"`
	TitleAfterNameID      string `json:"title_after_name"`
	Beneficiary           string `json:"beneficiary"`
	MinimalInvestment     int    `json:"minimal_investment"`
	MinimalTimePeriod     int    `json:"minimal_time_period"`
	IsHighRisk            bool   `json:"is_high_risk"`
	EmployeeStatus        bool   `json:"employee_status"`
	PreferredLanguageID   string `json:"preferred_language_id"`
	PreferredLanguageName string `json:"preferred_language_name"`
	Remarks               string `json:"remarks"`
	Status                string `json:"status"`
	EntryUser             string `json:"entry_user"`
	DataStatus            string `json:"data_status"`
	LastModifiedName      string `json:"last_modified_name"`
	LastModifiedTime      string `json:"last_modified_time"`
	LastModifiedHost      string `json:"last_modified_host"`
	LastApprovedBy        string `json:"last_approved_by"`
	ReturnNote            string `json:"return_note,omitempty"`
	ReturnBy              string `json:"return_by,omitempty"`

	// Customer's Institution Information
	CompanyCharacteristicID   string  `json:"company_characteristic_id"`
	CharacteristicName        string  `json:"company_characteristic_name,omitempty"`
	CompanyTypeID             string  `json:"company_type_id"`
	CompanyTypeName           string  `json:"company_type_name,omitempty"`
	PlaceOfEstablishmentID    string  `json:"place_of_establishment_id"`
	PlaceOfEstablishmentName  string  `json:"place_of_establishment_name,omitempty"`
	DateOfEstablishment       string  `json:"date_of_establishment"`
	ChangingDate              string  `json:"changing_date"`
	LastAmendmentNo           string  `json:"last_amendment_no"`
	DeedOfEstablishmentNumber string  `json:"deed_of_establishment_number"`
	EstablishmentDate         string  `json:"establishment_date"`
	DomicileID                string  `json:"domicile_id"`
	LocalPercentage           float64 `json:"local_percentage"`
	ForeignPercentage         float64 `json:"foreign_percentage"`
	NotaryName                string  `json:"notary_name"`
	NotaryAt                  string  `json:"notary_at"`
	NotaryName2               string  `json:"notary_name_2"`
	NotaryAt2                 string  `json:"notary_at_2"`

	//Customer's Business Information
	TotalAsset1stYear           string `json:"total_asset_1st_year"`
	TotalAsset2ndYear           string `json:"total_asset_2nd_year"`
	TotalAsset3rdYear           string `json:"total_asset_3rd_year"`
	TotalIncome1stYear          string `json:"total_income_1st_year"`
	TotalIncome2ndYear          string `json:"total_income_2nd_year"`
	TotalIncome3rdYear          string `json:"total_income_3rd_year"`
	TotalOperatingIncome1stYear string `json:"total_operating_income_1st_year"`
	TotalOperatingIncome2ndYear string `json:"total_operating_income_2nd_year"`
	TotalOperatingIncome3rdYear string `json:"total_operating_income_3rd_year"`
	TotalNetProfit1stYear       string `json:"total_net_profit_1st_year"`
	TotalNetProfit2ndYear       string `json:"total_net_profit_2nd_year"`
	TotalNetProfit3rdYear       string `json:"total_net_profit_3rd_year"`

	CustomerAccount     []CustomerAccountResponse    `json:"customer_account"`
	Identitys           []IdentityResponse           `json:"identitys"`
	BankAccounts        []BankAccountResponse        `json:"bank_accounts"`
	Sales               []SalesResponse              `json:"sales"`
	Correspondences     []CorrespondenceResponse     `json:"correspondences"`
	Beneficiaries       []BeneficiaryResponse        `json:"beneficiaries"`
	KMILNs              []KMILNResponse              `json:"kmilns"`
	OtherInformations   OtherInformationResponse     `json:"other_informations"`
	Documents           []DocumentResponse           `json:"documents"`
	CustomerPfe         PfeCustomerDetailResponse    `json:"customer_pfe"`
	Occupation          OccupationResponse           `json:"occupation"`
	CustomerRiskProfile *CustomerRiskProfileResponse `json:"customer_risk_profile"`
	ParentOrSpouse      []ParentOrSpouse             `json:"parent_or_spouse"`

	// customer institution related data
	ContactPersons []ContactPersonResponse `json:"contact_persons"`
	Ownership      []Ownership             `json:"ownership"`

	//	helper echannel
	SourceSystemID string `json:"source_system_id"`

	CustomerRiskEchannel *CustomerRiskEchannel `json:"customer_risk_echannel"`
}

type PfeCustomerDetailResponse struct {
	ID             string     `json:"id"`
	Status         string     `json:"status"`
	RequestDate    time.Time  `json:"request_date"`
	SignOffDate    *time.Time `json:"sign_off_date"`
	ActivationDate *time.Time `json:"activation_date"`
}

type CustomerRiskEchannel struct {
	ID                  int64  `gorm:"column:id" json:"id"`
	FullName            string `gorm:"column:full_name" json:"full_name"`
	CIF                 string `gorm:"column:cif" json:"cif"`
	SID                 string `gorm:"column:sid" json:"sid"`
	IFUA                string `gorm:"column:ifua" json:"ifua"`
	SIDGov              string `gorm:"column:sidgov" json:"sid_gov"`
	SIDCorp             string `gorm:"column:sidcorp" json:"sid_corp"`
	SIDReqMF            bool   `gorm:"column:sidreqmf" json:"sid_req_mf"`
	SIDReq              bool   `gorm:"column:sidreq" json:"sid_req"`
	SIDReqStatusMF      string `gorm:"column:sidrequeststatusmf" json:"sid_req_status_mf"`
	SIDReqStatusCorp    string `gorm:"column:sidrequeststatuscorp" json:"sid_req_status_corp"`
	SIDReqStatusGov     string `gorm:"column:sidrequeststatusgov" json:"sid_req_status_gov"`
	SIDResponseMF       string `gorm:"column:sidresponsemf" json:"sid_response_mf"`
	SIDResponseCorp     string `gorm:"column:sidresponsecorp" json:"sid_response_corp"`
	SIDResponseGov      string `gorm:"column:sidresponsegov" json:"sid_response_gov"`
	IsInvestmentAckMf   bool   `gorm:"column:isinvestmentackmf" json:"is_investment_ack_mf"`
	IsInvestmentAckCorp bool   `gorm:"column:isinvestmentackcorp" json:"is_investment_ack_corp"`
	Profile             string `gorm:"column:profile" json:"profile"`
	RiskCategoryID      string `gorm:"column:risk_category_id" json:"risk_category_id"`
}
