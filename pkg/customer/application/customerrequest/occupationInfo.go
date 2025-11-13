package customerrequest

type OccupationInfo struct {
	//Investment Background & Objectives
	InvestmentPurposeID    string `json:"investment_purpose_id"`
	InvestmentHorizonID    string `json:"investment_horizon_id"`
	ExperienceInProperties string `json:"experience_in_properties"`
	ExperienceInSaham      string `json:"experience_in_saham"`
	ExperienceInReksadana  string `json:"experience_in_reksadana"`
	ExperienceInObligasi   string `json:"experience_in_obligasi"`
	ExperienceInValas      string `json:"experience_in_valas"`
	ExperienceInDerivatif  string `json:"experience_in_derivatif"`
	ExperienceInKomoditi   string `json:"experience_in_komoditi"`

	OccupationID                  string  `json:"occupation_id"`
	Position                      string  `json:"position"`
	Division                      string  `json:"division"`
	LineOfBusiness                string  `json:"line_of_business"`
	TypeOfBusinessID              string  `json:"type_of_business_id"`
	ObjectiveID                   string  `json:"objective_id"`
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
	SibsJobID                     string  `json:"sibs_job_id"`
	NikKaryawan                   string  `json:"nik_karyawan"`
	OtherOccupation               string  `json:"other_occupation"`
	OtherSourceOfMainIncome       string  `json:"other_source_of_main_income"`
	OtherSourceOfAdditionalIncome string  `json:"other_source_of_additional_income"`
}
