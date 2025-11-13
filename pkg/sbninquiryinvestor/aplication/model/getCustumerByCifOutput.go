package sbninquiryinvestormodel

import "time"

// Customer adalah struktur utama dari data pelanggan
type GetCustumerByCifOutput struct {
	ID                    string              `json:"id"`
	InvestorType          string              `json:"investor_type"`
	CIF                   string              `json:"cif"`
	DividenInvestType     string              `json:"dividen_invest_type"`
	FirstName             string              `json:"first_name"`
	MiddleName            string              `json:"middle_name"`
	LastName              string              `json:"last_name"`
	FullName              string              `json:"full_name"`
	NickName              string              `json:"nick_name"`
	FamilyName            string              `json:"family_name"`
	CustomerTypeID        string              `json:"customer_type_id"`
	CustomerTypeName      string              `json:"customer_type_name"`
	ReferenceNumber       string              `json:"reference_number"`
	ExternalUnitHolder    string              `json:"external_unit_holder"`
	SegmentID             string              `json:"segment_id"`
	SegmentName           string              `json:"segment_name"`
	TierID                string              `json:"tier_id"`
	TierName              string              `json:"tier_name"`
	AmlWatchlist          bool                `json:"aml_watchlist"`
	AriaEnabled           bool                `json:"aria_enabled"`
	PlaceOfBirth          string              `json:"place_of_birth"`
	DateOfBirth           string              `json:"date_of_birth"`
	NationalityID         string              `json:"nationality_id"`
	ReligionID            string              `json:"religion_id"`
	ReligionName          string              `json:"religion_name"`
	MotherMaidenName      string              `json:"mother_maiden_name"`
	SpousesName           string              `json:"spouses_name"`
	Gender                string              `json:"gender"`
	NumberOfDependent     int                 `json:"number_of_dependent"`
	LastEducation         string              `json:"last_education"`
	LastEducationName     string              `json:"last_education_name"`
	MaritalStatusID       string              `json:"marital_status_id"`
	MaritalStatusName     string              `json:"marital_status_name"`
	TitleBeforeName       string              `json:"title_before_name"`
	TitleAfterName        string              `json:"title_after_name"`
	Beneficiary           string              `json:"beneficiary"`
	MinimalInvestment     int                 `json:"minimal_investment"`
	MinimalTimePeriod     int                 `json:"minimal_time_period"`
	IsHighRisk            bool                `json:"is_high_risk"`
	PreferredLanguageID   string              `json:"preferred_language_id"`
	PreferredLanguageName string              `json:"preferred_language_name"`
	Remarks               string              `json:"remarks"`
	Status                string              `json:"status"`
	EntryUser             string              `json:"entry_user"`
	DataStatus            string              `json:"data_status"`
	LastModifiedName      string              `json:"last_modified_name"`
	LastModifiedTime      string              `json:"last_modified_time"`
	LastModifiedHost      string              `json:"last_modified_host"`
	CustomerAccounts      []CustomerAccount   `json:"customer_account"`
	Identitys             []Identity          `json:"identitys"`
	BankAccounts          []BankAccount       `json:"bank_accounts"`
	Sales                 []Sales             `json:"sales"`
	Correspondences       []Correspondences   `json:"correspondences"`
	Beneficiaries         interface{}         `json:"beneficiaries"`
	Kmilns                interface{}         `json:"kmilns"`
	OtherInformations     OtherInformations   `json:"other_informations"`
	Documents             []Document          `json:"documents"`
	CustomerPFE           CustomerPFE         `json:"customer_pfe"`
	Occupation            Occupation          `json:"occupation"`
	CustomerRiskProfile   CustomerRiskProfile `json:"customer_risk_profile"`
	ParentOrSpouse        interface{}         `json:"parent_or_spouse"`
}
type Correspondences struct {
	Index         int    `json:"index"`
	ID            string `json:"id"`
	Primary       bool   `json:"primary"`
	AddressTypeID string `json:"address_type_id"`
	Address       string `json:"address"`
	CountryID     string `json:"country_id"`
	CountryName   string `json:"country_name"`
	ProvinceID    string `json:"province_id"`
	PostalCode    string `json:"postal_code"`
	Phone         string `json:"phone"`
	MobilePhone1  string `json:"mobile_phone_1"`
	MobilePhone2  string `json:"mobile_phone_2"`
	FaxNumber     string `json:"fax_number"`
	Email         string `json:"email"`
	StatementType string `json:"statement_type"`
}

// CustomerAccount menyimpan informasi akun pelanggan
type CustomerAccount struct {
	Index                        int    `json:"index"`
	ID                           string `json:"id"`
	AccountTypeID                string `json:"account_type_id"`
	AccountTypeName              string `json:"account_type_name"`
	RegisterDate                 string `json:"register_date"`
	AccountNumber                string `json:"account_number"`
	AccountStatusID              string `json:"account_status_id"`
	EffectiveDate                string `json:"effective_date"`
	ExpiredDate                  string `json:"expired_date"`
	GenerateDate                 string `json:"generate_date"`
	IsRequest                    bool   `json:"is_request"`
	Remarks                      string `json:"remarks"`
	SourceRegistrationGovernment string `json:"source_registration_government"`
	SourceRegistrationCorporate  string `json:"source_registration_corporate"`
	SourceRegistrationMutualFund string `json:"source_registration_mutual_fund"`
	IsInvestmentAckMF            bool   `json:"is_investment_ack_mf"`
	IsInvestmentAckCorp          bool   `json:"is_investment_ack_corp"`
}

// Sales berisi informasi sales yang menangani pelanggan
type Sales struct {
	Index          int    `json:"index"`
	ID             string `json:"id"`
	SalesID        string `json:"sales_id"`
	EffectiveDate  string `json:"effective_date"`
	AgentName      string `json:"agent_name"`
	NIK            string `json:"nik"`
	SalesCode      string `json:"sales_code"`
	LocationBranch string `json:"location_branch"`
	AperdBranch    string `json:"aperd_branch"`
}

// OtherInformations menyimpan informasi tambahan
type OtherInformations struct {
	ID              string `json:"id"`
	Quest1IsYes     string `json:"quest_1_is_yes"`
	AnswerQuest1    string `json:"answer_quest_1"`
	AddAnswerQuest1 string `json:"add_answer_quest_1"`
	Quest2IsYes     string `json:"quest_2_is_yes"`
	AnswerQuest2    string `json:"answer_quest_2"`
	AddAnswerQuest2 string `json:"add_answer_quest_2"`
	Quest3IsYes     string `json:"quest_3_is_yes"`
	AnswerQuest3    string `json:"answer_quest_3"`
	AddAnswerQuest3 string `json:"add_answer_quest_3"`
}

// Document menyimpan informasi dokumen pelanggan
type Document struct {
	Index                int        `json:"index"`
	ID                   string     `json:"id"`
	DocumentTypeID       string     `json:"document_type_id"`
	Size                 string     `json:"size"`
	ContentType          string     `json:"content_type"`
	FileName             string     `json:"file_name"`
	Description          string     `json:"description"`
	Base64               string     `json:"base64"`
	DocumentTemplateCode string     `json:"document_template_code"`
	SignOffDate          *time.Time `json:"sign_off_date"`
}

// CustomerPFE menyimpan data terkait PFE pelanggan
type CustomerPFE struct {
	ID             string     `json:"id"`
	Status         string     `json:"status"`
	RequestDate    time.Time  `json:"request_date"`
	SignOffDate    *time.Time `json:"sign_off_date"`
	ActivationDate *time.Time `json:"activation_date"`
}

// Occupation menyimpan informasi pekerjaan pelanggan
type Occupation struct {
	InvestmentPurposeID    string `json:"investment_purpose_id"`
	InvestmentHorizonID    string `json:"investment_horizon_id"`
	ExperienceInProperties string `json:"experience_in_properties"`
	ExperienceInSaham      string `json:"experience_in_saham"`
	ExperienceInReksadana  string `json:"experience_in_reksadana"`
	ExperienceInObligasi   string `json:"experience_in_obligasi"`
	ExperienceInValas      string `json:"experience_in_valas"`
	ExperienceInDerivatif  string `json:"experience_in_derivatif"`
	OccupationID           string `json:"occupation_id"`
	Position               string `json:"position"`
	SibsJobId              string `json:"sibs_job_id"`
	LineOfBusiness         string `json:"line_of_business"`
	SourceIncomeID         string `json:"source_income_id"`
	SourceIncomeName       string `json:"source_income_name"`
	MainIncomePerYearID    string `json:"main_income_per_year_id"`
	TotalIncome            int    `json:"total_income"`
	OtherOccupation        string `json:"other_occupation"`
}

// CustomerRiskProfile menyimpan profil risiko pelanggan
type CustomerRiskProfile struct {
	ID         string `json:"id"`
	CustomerID string `json:"customer_id"`
	CIF        string `json:"cif"`
	Name       string `json:"name"`
	Category   string `json:"category"`
	Score      int    `json:"score"`
	Profile    string `json:"profile"`
	Status     string `json:"status"`
}
type BankAccount struct {
	Index            int    `json:"index"`
	ID               string `json:"id"`
	BankID           string `json:"bank_id"`
	BIC              string `json:"BIC"`
	BankName         string `json:"bank_name"`
	BankBranchID     string `json:"bank_branch_id"`
	BankBranchName   string `json:"bank_branch_name"`
	AccountNumber    string `json:"account_number"`
	AccountName      string `json:"account_name"`
	AccountType      string `json:"account_type"`
	AccountTypeName  string `json:"account_type_name"`
	SibsCode         string `json:"sibs_code"`
	Currency         string `json:"currency"`
	CurrencyName     string `json:"currency_name"`
	Branch           string `json:"branch"`
	JointAccountType string `json:"joint_account_type"`
	Status           string `json:"status"`
	IsPriority       string `json:"is_priority"`
	IsCustody        string `json:"is_custody"`
	IsTaxAmnesty     string `json:"is_tax_amnesty"`
	IsMCA            string `json:"is_mca"`
}

type Identity struct {
	ID               string `json:"id,omitempty"`
	IdentityTypeID   string `json:"identity_type_id"`
	IdentityTypeName string `json:"identity_type_name,omitempty"`
	IdentityNo       string `json:"identity_no"`
	EffectiveDate    string `json:"effective_date"`
	ExpiredDate      string `json:"expired_date"`
	IsLifeTime       bool   `json:"is_life_time"`
	Status           string `json:"status"`
}
