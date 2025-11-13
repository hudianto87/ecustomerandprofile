package customerrequest

type ParentOrSpouse struct {
	ID                             string `json:"id"`
	FatherName                     string `json:"father_name"`
	MotherName                     string `json:"mother_name"`
	SpouseName                     string `json:"spouse_name"`
	BirthDate                      string `json:"birth_date"`
	PlaceBirth                     string `json:"place_birth"`
	OccupationID                   string `json:"occupation_id"`
	Other                          string `json:"other"`
	Position                       string `json:"position"`
	Division                       string `json:"division"`
	LengthOfEmployee               int    `json:"length_of_employee"`
	LineOfBusiness                 string `json:"line_of_business"`
	CompanyTotalAsset              string `json:"company_total_asset"`
	TotalSalesPerYear              string `json:"total_sales_per_year"`
	NetProfitPerYear               string `json:"net_profit_per_year"`
	NumberOfEmployees              string `json:"number_of_employees"`
	MainIncomePerYear              string `json:"main_income_per_year"`
	SourceIncomeID                 string `json:"source_income_id"`
	SourceIncomeOthers             string `json:"source_income_others"`
	AdditionalIncomePerYear        string `json:"additional_income_per_year"`
	SourceOfAdditionalIncomeID     string `json:"source_of_additional_income_id"`
	SourceOfAdditionalIncomeOthers string `json:"source_of_additional_income_others"`
	TotalIncome                    string `json:"total_income"`
	ExpensePerMonthID              string `json:"expense_per_month_id"`
}
