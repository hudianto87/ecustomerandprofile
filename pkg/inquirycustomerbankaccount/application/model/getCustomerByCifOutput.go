package v2inquirycustomerbankaccountapplicationmodel

type GetCustomerByCifUseCaseOutput struct {
	ID                    string                        `json:"id"`
	InvestorType          string                        `json:"investor_type"`
	CIF                   string                        `json:"cif"`
	DividenInvestType     string                        `json:"dividen_invest_type"`
	FirstName             string                        `json:"first_name"`
	MiddleName            string                        `json:"middle_name"`
	LastName              string                        `json:"last_name"`
	FullName              string                        `json:"full_name"`
	NickName              string                        `json:"nick_name"`
	FamilyName            string                        `json:"family_name"`
	CustomerTypeID        string                        `json:"customer_type_id"`
	ReferenceNumber       string                        `json:"reference_number"`
	ExternalUnitHolder    string                        `json:"external_unit_holder"`
	SegmentID             string                        `json:"segment_id"`
	SegmentName           string                        `json:"segment_name"`
	TierID                string                        `json:"tier_id"`
	TierName              string                        `json:"tier_name"`
	AMLWatchlist          bool                          `json:"aml_watchlist"`
	AriaEnabled           bool                          `json:"aria_enabled"`
	PlaceOfBirth          string                        `json:"place_of_birth"`
	DateOfBirth           string                        `json:"date_of_birth"`
	NationalityID         string                        `json:"nationality_id"`
	ReligionID            string                        `json:"religion_id"`
	ReligionName          string                        `json:"religion_name"`
	MotherMaidenName      string                        `json:"mother_maiden_name"`
	SpousesName           string                        `json:"spouses_name"`
	Gender                string                        `json:"gender"`
	GenderName            string                        `json:"gender_name"`
	NumberOfDependent     int                           `json:"number_of_dependent"`
	LastEducation         string                        `json:"last_education"`
	LastEducationName     string                        `json:"last_education_name"`
	MaritalStatusID       string                        `json:"marital_status_id"`
	MaritalStatusName     string                        `json:"marital_status_name"`
	TitleBeforeName       string                        `json:"title_before_name"`
	TitleAfterName        string                        `json:"title_after_name"`
	Beneficiary           string                        `json:"beneficiary"`
	MinimalInvestment     int                           `json:"minimal_investment"`
	MinimalTimePeriod     int                           `json:"minimal_time_period"`
	IsHighRisk            bool                          `json:"is_high_risk"`
	PreferredLanguageID   string                        `json:"preferred_language_id"`
	PreferredLanguageName string                        `json:"preferred_language_name"`
	Remarks               string                        `json:"remarks"`
	Status                string                        `json:"status"`
	EntryUser             string                        `json:"entry_user"`
	DataStatus            string                        `json:"data_status"`
	LastModifiedName      string                        `json:"last_modified_name"`
	LastModifiedTime      string                        `json:"last_modified_time"`
	LastModifiedHost      string                        `json:"last_modified_host"`
	CustomerAccount       []CustomerAccount             `json:"customer_account"`
	Identities            []Identity                    `json:"identitys"`
	BankAccounts          []BankAccountGetCustomerByCif `json:"bank_accounts"`
	Sales                 []Sale                        `json:"sales"`
	Correspondences       []Correspondence              `json:"correspondences"`
	Beneficiaries         interface{}                   `json:"beneficiaries"`
	Kmilns                []Kmiln                       `json:"kmilns"`
	OtherInformations     OtherInformation              `json:"other_informations"`
	Documents             interface{}                   `json:"documents"`
	CustomerPFE           CustomerPFE                   `json:"customer_pfe"`
	Occupation            Occupation                    `json:"occupation"`
	CustomerRiskProfile   CustomerRiskProfile           `json:"customer_risk_profile"`
	ParentOrSpouse        interface{}                   `json:"parent_or_spouse"`
}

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

type Identity struct {
	Index          int    `json:"index"`
	ID             string `json:"id"`
	IdentityTypeID string `json:"identity_type_id"`
	IdentityNo     string `json:"identity_no"`
	EffectiveDate  string `json:"effective_date"`
	ExpiredDate    string `json:"expired_date"`
	IsLifeTime     bool   `json:"is_life_time"`
	Status         string `json:"status"`
}

type BankAccountGetCustomerByCif struct {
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
	IsMca            string `json:"is_mca"`
}

type Sale struct {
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

type Correspondence struct {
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

type Kmiln struct {
	Index            int    `json:"index"`
	ID               string `json:"id"`
	KmilnNumber      string `json:"kmiln_number"`
	FrontNameKmiln   string `json:"front_name_kmiln"`
	LastNameKmiln    string `json:"last_name_kmiln"`
	KmilnNationality string `json:"kmiln_nationality"`
	KmilnIssuedDate  string `json:"kmiln_issued_date"`
	KmilnExpiredDate string `json:"kmiln_expired_date"`
	KmilnStatus      string `json:"kmiln_status"`
}

type OtherInformation struct {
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
	Quest4IsYes     string `json:"quest_4_is_yes"`
	AnswerQuest4    string `json:"answer_quest_4"`
	AddAnswerQuest4 string `json:"add_answer_quest_4"`
	Quest5IsYes     string `json:"quest_5_is_yes"`
	AnswerQuest5    string `json:"answer_quest_5"`
	AddAnswerQuest5 string `json:"add_answer_quest_5"`
}

type CustomerPFE struct {
	ID             string      `json:"id"`
	Status         string      `json:"status"`
	RequestDate    string      `json:"request_date"`
	SignOffDate    interface{} `json:"sign_off_date"`
	ActivationDate interface{} `json:"activation_date"`
}

type Occupation struct {
	InvestmentPurposeID           string  `json:"investment_purpose_id"`
	InvestmentHorizonID           string  `json:"investment_horizon_id"`
	ExperienceInProperties        string  `json:"experience_in_properties"`
	ExperienceInSaham             string  `json:"experience_in_saham"`
	ExperienceInReksadana         string  `json:"experience_in_reksadana"`
	ExperienceInObligasi          string  `json:"experience_in_obligasi"`
	ExperienceInValas             string  `json:"experience_in_valas"`
	ExperienceInDerivatif         string  `json:"experience_in_derivatif"`
	ExperienceInKomoditi          string  `json:"experience_in_komoditi"`
	OccupationID                  string  `json:"occupation_id"`
	Position                      string  `json:"position"`
	Division                      string  `json:"division"`
	LineOfBusiness                string  `json:"line_of_business"`
	TypeOfBusinessID              string  `json:"type_of_business_id"`
	ObjectiveID                   string  `json:"objective_id"`
	ObjectiveName                 string  `json:"objective_name"`
	IncomeID                      string  `json:"income_id"`
	SourceIncomeID                string  `json:"source_income_id"`
	MainIncomePerYearID           string  `json:"main_income_per_year_id"`
	TotalIncome                   int     `json:"total_income"`
	AdditionalIncomePerYear       string  `json:"additional_income_per_year"`
	SourceOfAdditionalIncomeID    string  `json:"source_of_additional_income_id"`
	ExpensePerMonth               string  `json:"expense_per_month"`
	SourceOfFundID                string  `json:"source_of_fund_id"`
	LengthOfEmployee              int     `json:"length_of_employee"`
	CompanyTotalAsset             float64 `json:"company_total_asset"`
	TotalSalesPerYear             float64 `json:"total_sales_per_year"`
	SibsJobID                     string  `json:"sibs_job_id"`
	NikKaryawan                   string  `json:"nik_karyawan"`
	OtherOccupation               string  `json:"other_occupation"`
	OtherSourceOfMainIncome       string  `json:"other_source_of_main_income"`
	OtherSourceOfAdditionalIncome string  `json:"other_source_of_additional_income"`
}

type CustomerRiskProfile struct {
	ID                  string `json:"id"`
	CustomerID          string `json:"customer_id"`
	CIF                 string `json:"cif"`
	Name                string `json:"name"`
	Category            string `json:"category"`
	Score               int    `json:"score"`
	Profile             string `json:"profile"`
	EffectiveDate       string `json:"effective_date"`
	ExpiredDate         string `json:"expired_date"`
	Status              string `json:"status"`
	GroupNameQuestionID string `json:"group_name_question_id"`
	GroupNameProfileID  string `json:"group_name_profile_id"`
	AgreedRiskProfile   string `json:"agreed_risk_profile"`
	SysCreatedTime      string `json:"sys_created_time"`
	SysLastApproveTime  string `json:"sys_last_approve_time"`
}
