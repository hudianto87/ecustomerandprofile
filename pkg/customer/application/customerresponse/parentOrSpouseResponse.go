package customerresponse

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
	TotalSalesPerYear              float64 `json:"total_sales_per_year"`
	NetProfitPerYear               float64 `json:"net_profit_per_year"`
	NumberOfEmployees              int     `json:"number_of_employees"`
	MainIncomePerYear              string  `json:"main_income_per_year"`
	MainIncomePerYearName          string  `json:"main_income_per_year_name,omitempty"`
	SourceIncomeID                 string  `json:"source_income_id"`
	SourceIncomeName               string  `json:"source_income_name,omitempty"`
	SourceIncomeOthers             string  `json:"source_income_others"`
	AdditionalIncomePerYear        string  `json:"additional_income_per_year"`
	AdditionalIncomePerYearName    string  `json:"additional_income_per_year_name,omitempty"`
	SourceOfAdditionalIncomeID     string  `json:"source_of_additional_income_id"`
	SourceOfAdditionalIncomeName   string  `json:"source_of_additional_income_name,omitempty"`
	SourceOfAdditionalIncomeOthers string  `json:"source_of_additional_income_others"`
	TotalIncome                    string  `json:"total_income"`
	ExpensePerMonthID              string  `json:"expense_per_month_id"`
	ExpensePerMonthName            string  `json:"expense_per_month_name,omitempty"`
}
