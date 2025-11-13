package customerresponse

type OccupationResponse struct {
	//Investment Background & Objectives
	InvestmentPurposeID    string `json:"investment_purpose_id"`
	InvestmentHorizonID    string `json:"investment_horizon_id"`
	InvestmentPurposeName  string `json:"investment_purpose_name,omitempty"`
	InvestmentHorizonName  string `json:"investment_horizon_name,omitempty"`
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
	LineOfBusinessName            string  `json:"line_of_business_name,omitempty"`
	TypeOfBusinessID              string  `json:"type_of_business_id"`
	TypeOfBusinessName            string  `json:"type_of_business_name,omitempty"`
	ObjectiveID                   string  `json:"objective_id"`
	ObjectiveName                 string  `json:"objective_name,omitempty"`
	IncomeID                      string  `json:"income_id"`
	IncomeName                    string  `json:"income_name,omitempty"`
	SourceIncomeID                string  `json:"source_income_id"`
	SourceIncomeName              string  `json:"source_income_name,omitempty"`
	MainIncomePerYearID           string  `json:"main_income_per_year_id"`
	MainIncomePerYearName         string  `json:"main_income_per_year_name,omitempty"`
	TotalIncome                   float64 `json:"total_income"`
	AdditionalIncomePerYear       string  `json:"additional_income_per_year"`
	SourceOfAdditionalIncomeID    string  `json:"source_of_additional_income_id"`
	ExpensePerMonth               string  `json:"expense_per_month"`
	SourceOfFundID                string  `json:"source_of_fund_id"`
	SourceOfFundName              string  `json:"source_of_fund_name,omitempty"`
	LengthOfEmployee              int     `json:"length_of_employee"`
	CompanyTotalAsset             float64 `json:"company_total_asset"`
	TotalSalesPerYear             float64 `json:"total_sales_per_year"`
	SibsJobID                     string  `json:"sibs_job_id"`
	NikKaryawan                   string  `json:"nik_karyawan"`
	OtherOccupation               string  `json:"other_occupation"`
	OtherSourceOfMainIncome       string  `json:"other_source_of_main_income"`
	OtherSourceOfAdditionalIncome string  `json:"other_source_of_additional_income"`
}
