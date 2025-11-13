package customerrequest

import "time"

type InsertCustomerRequest struct {
	CreatedBy         string    `json:"created_by"`
	CreatedDate       time.Time `json:"created_date"`
	SysCreatedBy      string    `json:"sys_created_by"`
	SysCreatedTime    time.Time `json:"sys_created_time"`
	SysCreatedHost    string    `json:"sys_created_host"`
	SysActionType     string    `json:"sys_action_type"`
	SysApprovalStatus int       `json:"sys_approval_status"`
	SysRecStatus      bool      `json:"sys_rec_status"`

	IDEducation string `json:"last_education"`
	PhoneNumber string `json:"phone_number"`

	AriaEnabled         bool `json:"aria_enabled"`
	IsInvestmentAckMF   int  `json:"minimal_investment"`
	IsInvestmentAckCORP int  `json:"minimal_time_period"`

	InvestoryType      string            `json:"investor_type"` // 1: Individual, 2: Institutional
	CIF                string            `json:"cif"`
	SalesID            string            `json:"sales_id"`             // dari endpoint marketing
	DividendInvestType string            `json:"dividen_invest_type"`  //bisa kosongkan
	SIDRequestId       string            `json:"sid_request_id"`       //blank untuk MF , SG untu gond SC untuk corp
	SID                string            `json:"sid"`                  //bisa kosongkan
	FirtName           string            `json:"first_name"`           // dari endpoint corebank
	MiddleName         string            `json:"middle_name"`          // dari endpoint corebank
	LastName           string            `json:"last_name"`            // dari endpoint corebank
	FullName           string            `json:"full_name"`            // dari endpoint corebank
	NickName           string            `json:"nick_name"`            // dari endpoint corebank
	FamilyName         string            `json:"family_name"`          // dari endpoint corebank
	CustomerTypeId     string            `json:"customer_type_id"`     // static value
	RefefrenceNumber   string            `json:"reference_number"`     // static value
	UnitHolderIdNo     string            `json:"external_unit_holder"` // static value
	SegmentId          string            `json:"segment_id"`           // static value
	TierId             string            `json:"tier_id"`              // static value
	AmlWatchlist       bool              `json:"aml_watchlist"`        // static value
	PlaceOfBirth       string            `json:"place_of_birth"`       // dari endpoint corebank
	DateOfBirth        string            `json:"date_of_birth"`        // dari endpoint corebank
	NationalityId      string            `json:"nationality_id"`       // dari endpoint corebank
	ReligionId         string            `json:"religion_id"`          // dari endpoint corebank
	MotherMaidenName   string            `json:"mother_maiden_name"`   // dari endpoint corebank
	SpouseName         string            `json:"spouses_name"`         // dari endpoint corebank
	Gender             string            `json:"gender"`               // dari endpoint corebank
	NumberOfDependents float64           `json:"number_of_dependents"` // static value
	MartialStatusId    string            `json:"marital_status_id"`    // dari endpoint corebank
	TitleBeforeName    string            `json:"title_before_name"`    // dari endpoint corebank
	TitleAfterName     string            `json:"title_after_name"`     // dari endpoint corebank
	Beneficiary        string            `json:"beneficiary"`          // dari endpoint corebank
	Remarks            string            `json:"remarks"`              // static value
	Status             string            `json:"status"`               // static value
	KmilnNumber        string            `json:"kmiln_number"`         // dari endpoint corebank
	KmilnNationality   string            `json:"kmiln_nationality"`    // dari endpoint corebank
	FrontNameKmiln     string            `json:"front_name_kmiln"`     // dari endpoint corebank
	LastNameKmiln      string            `json:"last_name_kmiln"`      // dari endpoint corebank
	KmilnIssueDate     string            `json:"kmiln_issue_date"`     // dari endpoint corebank
	KmilnExpiredDate   string            `json:"kmiln_expired_date"`   // dari endpoint corebank
	KmilnStatus        string            `json:"kmiln_status"`         // dari endpoint corebank
	Occupation         OccupationRequest `json:"occupation"`

	CustomerAccount []CustomerAccountRequest `json:"customer_account"`
	BankAccount     []BankAccountRequest     `json:"bank_accounts"`
}

type OccupationRequest struct {
	InvesmentPurposeId         string  `json:"investment_purpose_id"`
	InvesmentHorizonId         string  `json:"investment_horizon_id"`
	ExperienceInProperties     string  `json:"experience_in_properties"`
	ExperienceInSaham          string  `json:"experience_in_saham"`
	ExperienceInReksadana      string  `json:"experience_in_reksadana"`
	ExperienceInObligasi       string  `json:"experience_in_obligasi"`
	ExperienceInValas          string  `json:"experience_in_valas"`
	ExperienceInDerivatif      string  `json:"experience_in_derivatif"`
	ExperienceInKomoditi       string  `json:"experience_in_komoditi"`
	OccupationId               string  `json:"occupation_id"`
	Position                   string  `json:"position"`
	Division                   string  `json:"division"`
	ObjectiveId                string  `json:"objective_id"`
	LinesOfBusiness            string  `json:"lines_of_business"`
	TypeOfBusinessId           string  `json:"type_of_business_id"`
	SourceIncomeId             string  `json:"source_income_id"`
	TotalIncome                float64 `json:"total_income"`
	AdditionIncomePerYear      string  `json:"addition_income_per_year"`
	SourceOfAdditionalIncomeId string  `json:"source_of_additional_income_id"`
	ExpensePerMonth            string  `json:"expense_per_month"`
	LengthOfEmployee           int     `json:"length_of_employee"`
	CompanyTotalAsset          float64 `json:"company_total_asset"`
	TotalSalesPerYear          float64 `json:"total_sales_per_year"`
	SibsJobId                  string  `json:"sibs_job_id"`
	NikKaryawan                string  `json:"nik_karyawan"`
}

type CustomerAccountRequest struct {
	AccountNumber string `json:"account_number"`
	AccountType   string `json:"account_type"`
}

type BankAccountRequest struct {
	BankName      string `json:"bank_name"`
	AccountNumber string `json:"account_number"`
}
