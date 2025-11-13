package riskprofilemodel

type ResponseCustomerCif struct {
	ID                    string               `json:"id"`
	InvestorType          string               `json:"investor_type"`
	Cif                   string               `json:"cif"`
	DividenInvestType     string               `json:"dividen_invest_type"`
	FirstName             string               `json:"first_name"`
	MiddleName            string               `json:"middle_name"`
	LastName              string               `json:"last_name"`
	FullName              string               `json:"full_name"`
	NickName              string               `json:"nick_name"`
	FamilyName            string               `json:"family_name"`
	CustomerTypeID        string               `json:"customer_type_id"`
	ReferenceNumber       string               `json:"reference_number"`
	ExternalUnitHolder    string               `json:"external_unit_holder"`
	SegmentID             string               `json:"segment_id"`
	SegmentName           string               `json:"segment_name"`
	TierID                string               `json:"tier_id"`
	TierName              string               `json:"tier_name"`
	AmlWatchlist          bool                 `json:"aml_watchlist"`
	AriaEnabled           bool                 `json:"aria_enabled"`
	PlaceOfBirth          string               `json:"place_of_birth"`
	DateOfBirth           string               `json:"date_of_birth"`
	NationalityID         string               `json:"nationality_id"`
	ReligionID            string               `json:"religion_id"`
	ReligionName          string               `json:"religion_name"`
	MotherMaidenName      string               `json:"mother_maiden_name"`
	SpousesName           string               `json:"spouses_name"`
	Gender                string               `json:"gender"`
	GenderName            string               `json:"gender_name"`
	NumberOfDependent     int                  `json:"number_of_dependent"`
	LastEducation         string               `json:"last_education"`
	LastEducationName     string               `json:"last_education_name"`
	MaritalStatusID       string               `json:"marital_status_id"`
	MaritalStatusName     string               `json:"marital_status_name"`
	TitleBeforeName       string               `json:"title_before_name"`
	TitleAfterName        string               `json:"title_after_name"`
	Beneficiary           string               `json:"beneficiary"`
	MinimalInvestment     int                  `json:"minimal_investment"`
	MinimalTimePeriod     int                  `json:"minimal_time_period"`
	IsHighRisk            bool                 `json:"is_high_risk"`
	PreferredLanguageID   string               `json:"preferred_language_id"`
	PreferredLanguageName string               `json:"preferred_language_name"`
	Remarks               string               `json:"remarks"`
	Status                string               `json:"status"`
	EntryUser             string               `json:"entry_user"`
	DataStatus            string               `json:"data_status"`
	LastModifiedName      string               `json:"last_modified_name"`
	LastModifiedTime      string               `json:"last_modified_time"`
	LastModifiedHost      string               `json:"last_modified_host"`
	CustomerAccount       *[]CustomerAccount   `json:"customer_account"`
	Identitys             *[]Identity          `json:"identitys"`
	BankAccount           *[]BankAccount       `json:"bank_accounts"`
	Sales                 *[]Sales             `json:"sales"`
	Correspondences       *[]Correspondence    `json:"correspondences"`
	Beneficiaries         *[]Beneficiaries     `json:"beneficiaries"`
	Kmilns                *[]Kmilns            `json:"kmilns"`
	OtherInformations     OtherInformation     `json:"other_informations"`
	Documents             *[]Documents         `json:"documents"`
	CustomerPfe           *CustomerPfe         `json:"customer_pfe"`
	Occupation            *Occupation          `json:"occupation"`
	CustomerRiskProfile   *CustomerRiskProfile `json:"customer_risk_profile"`
	ParentOrSpouse        *[]ParentOrSpouse    `json:"parent_or_spouse"`

	//	helperforechannel
	CustomerRiskEchannel *CustomerRiskEchannel `json:"customer_risk_echannel"`
}

type CustomerAccount struct {
	Index                        int     `json:"index"`
	ID                           string  `json:"id"`
	AccountTypeID                string  `json:"account_type_id"`
	AccountTypeName              string  `json:"account_type_name"`
	RegisterDate                 *string `json:"register_date"`
	AccountNumber                string  `json:"account_number"`
	AccountStatusID              string  `json:"account_status_id"`
	EffectiveDate                string  `json:"effective_date"`
	ExpiredDate                  string  `json:"expired_date"`
	GenerateDate                 string  `json:"generate_date"`
	IsRequest                    bool    `json:"is_request"`
	Remarks                      string  `json:"remarks"`
	SourceRegistrationGovernment string  `json:"source_registration_government"`
	SourceRegistrationCorporate  string  `json:"source_registration_corporate"`
	SourceRegistrationMutualFund string  `json:"source_registration_mutual_fund"`
	IsInvestmentAckMf            bool    `json:"is_investment_ack_mf"`
	IsInvestmentAckCorp          bool    `json:"is_investment_ack_corp"`
}

type Identity struct {
	Index          int    `json:"index"`
	ID             string `json:"id"`
	IdentityTypeID string `json:"identity_type_id"`
	IdentityType   string `json:"identity_type"`
	EffectiveDate  string `json:"effective_date"`
	ExpiredDate    string `json:"expired_date"`
	IsLifeTime     bool   `json:"is_life_time"`
	Status         string `json:"status"`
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

type Beneficiaries struct {
	Index          int    `json:"index"`
	ID             string `json:"id"`
	Name           string `json:"name"`
	Address        string `json:"address"`
	IdentityTypeID string `json:"identity_type_id"`
	IdentityNumber string `json:"identity_number"`
	Relationship   string `json:"relationship"`
	Email          string `json:"email"`
	PhoneNumber    string `json:"phone_number"`
}

type Kmilns struct {
	Index            int    `json:"index"`
	ID               string `json:"id"`
	KMILNNumber      string `json:"kmiln_number"`
	FrontNameKMILN   string `json:"front_name_kmiln"`
	LastNameKMILN    string `json:"last_name_kmiln"`
	KMILNNationality string `json:"kmiln_nationality"`
	KMILNIssuedDate  string `json:"kmiln_issued_date"`
	KMILNExpiredDate string `json:"kmiln_expired_date"`
	KMILNStatus      string `json:"kmiln_status"`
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

type Documents struct {
	Index                int    `json:"index"`
	ID                   string `json:"id"`
	DocumentTypeID       string `json:"document_type_id"`
	Size                 string `json:"size"`
	ContentType          string `json:"content_type"`
	FileName             string `json:"file_name"`
	Description          string `json:"description"`
	Base64               string `json:"base64"`
	DocumentTemplateCode string `json:"document_template_code"`
}

type CustomerPfe struct {
	ID             string  `json:"id"`
	Status         string  `json:"status"`
	RequestDate    string  `json:"request_date"`
	SignOffDate    *string `json:"sign_off_date"`
	ActivationDate *string `json:"activation_date"`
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
	TotalIncome                   float64 `json:"total_income"`
	AdditionalIncomePerYear       string  `json:"additional_income_per_year"`
	SourceOfAdditionalIncomeID    string  `json:"source_of_additional_income_id"`
	ExpensePerMonth               string  `json:"expense_per_month"`
	SourceOfFundID                string  `json:"source_of_fund_id"`
	LengthOfEmployee              int     `json:"length_of_employee"`
	CompanyTotalAsset             float64 `json:"company_total_asset"`
	TotalSalesPerYear             float64 `json:"total_sales_per_year"`
	SIBSJobID                     string  `json:"sibs_job_id"`
	NIKKaryawan                   string  `json:"nik_karyawan"`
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

type ParentOrSpouse struct {
	Index                          int     `json:"index"`
	ID                             string  `json:"id"`
	FatherName                     string  `json:"father_name"`
	MotherName                     string  `json:"mother_name"`
	SpouseName                     string  `json:"spouse_name"`
	BirthDate                      string  `json:"birth_date"`
	PlaceBirth                     string  `json:"place_birth"`
	OccupationID                   string  `json:"occupation_id"`
	Other                          string  `json:"other"`
	Position                       string  `json:"position"`
	Division                       string  `json:"division"`
	LengthOfEmployee               int     `json:"length_of_employee"`
	LineOfBusiness                 string  `json:"line_of_business"`
	CompanyTotalAsset              float64 `json:"company_total_asset"`
	TotalSalesPerYear              string  `json:"total_sales_per_year"`
	NetProfitPerYear               string  `json:"net_profit_per_year"`
	NumberOfEmployees              int     `json:"number_of_employees"`
	MainIncomePerYear              string  `json:"main_income_per_year"`
	SourceIncomeID                 string  `json:"source_income_id"`
	SourceIncomeOthers             string  `json:"source_income_others"`
	AdditionalIncomePerYear        string  `json:"additional_income_per_year"`
	SourceOfAdditionalIncomeID     string  `json:"source_of_additional_income_id"`
	SourceOfAdditionalIncomeOthers string  `json:"source_of_additional_income_others"`
	TotalIncome                    string  `json:"total_income"`
	ExpensePerMonthID              string  `json:"expense_per_month_id"`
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
