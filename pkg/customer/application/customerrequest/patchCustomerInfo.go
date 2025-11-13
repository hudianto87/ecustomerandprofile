package customerrequest

type PatchCustomerIndividuInfo struct {
	InvestorType     *string `json:"investor_type"`
	CIF              *string `json:"cif"`
	KMILNNumber      *string `json:"kmiln_number"`
	KMILNNationality *string `json:"kmiln_nationality"`
	FrontNameKMILN   *string `json:"front_name_kmiln"`
	LastNameKMILN    *string `json:"last_name_kmiln"`
	KMILNIssuedDate  *string `json:"kmiln_issued_date"`
	KMILNExpiredDate *string `json:"kmiln_expired_date"`

	//Customer Identification
	FirstName          *string `json:"first_name"`
	MiddleName         *string `json:"middle_name"`
	LastName           *string `json:"last_name"`
	FullName           *string `json:"full_name"`
	NickName           *string `json:"nick_name"`
	FamilyName         *string `json:"family_name"`
	CustomerTypeID     *string `json:"customer_type_id"`
	ReferenceNumber    *string `json:"reference_number"`
	ExternalUnitHolder *string `json:"external_unit_holder"`
	SegmentID          *string `json:"segment_id" `
	TierID             *string `json:"tier_id"`
	AMLWatchlist       *bool   `json:"aml_watchlist"`
	AriaEnabled        *bool   `json:"aria_enabled"`
	PlaceOfBirth       *string `json:"place_of_birth"`
	DateOfBirth        *string `json:"date_of_birth"`
	NationalityID      *string `json:"nationality_id"`
	ReligionID         *string `json:"religion_id"`
	MotherMaidenName   *string `json:"mother_maiden_name"`
	SpousesName        *string `json:"spouses_name"`
	Gender             *string `json:"gender"`
	NumberOfDependent  *int    `json:"number_of_dependent"`
	LastEducation      *string `json:"last_education"`
	MaritalStatusID    *string `json:"marital_status_id"`
	TitleBeforeName    *string `json:"title_before_name"`
	TitleAfterName     *string `json:"title_after_name"`
	Beneficiary        *string `json:"beneficiary"`
	MinimalInvestment  *int    `json:"minimal_investment"`
	MinimalTimePeriod  *int    `json:"minimal_time_period" `
	IsHighRisk         *bool   `json:"is_high_risk"`
	DividenInvestType  *string `json:"dividen_invest_type"`
	Remarks            *string `json:"remarks"`
	Status             *string `json:"status"`

	CustomerAccount   *[]CustomerAccountInfo `json:"customer_account"`
	BankAccounts      *[]BankAccountInfo     `json:"bank_accounts"`
	Saless            *[]SalesInfo           `json:"sales"`
	Correspondences   *[]CorrespondenceInfo  `json:"correspondences"`
	Beneficiaries     *[]BeneficiaryInfo     `json:"beneficiaries"`
	Occupation        *OccupationInfo        `json:"occupation"`
	OtherInformations *OtherInformationInfo  `json:"other_informations"`
	KMILNs            *[]KMILNInfo           `json:"kmilns"`
	Documents         *[]DocumentInfo        `json:"documents"`
	Identitys         *[]IdentityInfo        `json:"identitys"`
	ParentOrSpouse    *[]ParentOrSpouse      `json:"parent_or_spouse"`
}

type PatchCustomerInstitutionInfo struct {
	InvestorType            *string `json:"investor_type" validate:"required"`
	CIF                     *string `json:"cif" validate:"required"`
	CompanyCharacteristicID *string `json:"company_characteristic_id" validate:"required"`
	CompanyTypeID           *string `json:"company_type_id"`

	//Customer Identification
	FullName                  *string `json:"full_name" validate:"required"`
	CustomerTypeID            *string `json:"customer_type_id"`
	ReferenceNumber           *string `json:"reference_number"`
	ExternalUnitHolder        *string `json:"external_unit_holder"`
	SegmentID                 *string `json:"segment_id" `
	TierID                    *string `json:"tier_id"`
	AMLWatchlist              *bool   `json:"aml_watchlist" validate:"required"`
	PlaceOfEstablishmentID    *string `json:"place_of_establishment_id" validate:"required"`
	DateOfEstablishment       *string `json:"date_of_establishment" validate:"required"`
	ChangingDate              *string `json:"changing_date"`
	LastAmendmentNo           *string `json:"last_amendment_no"`
	DeedOfEstablishmentNumber *string `json:"deed_of_establishment_number"`
	EstablishmentDate         *string `json:"establishment_date"`
	DomicileID                *string `json:"domicile_id" validate:"required"`
	LocalPercentage           float64 `json:"local_percentage"`
	ForeignPercentage         float64 `json:"foreign_percentage"`
	NumberOfDependent         int     `json:"number_of_dependent"`
	MinimalInvestment         int     `json:"minimal_investment" `
	MinimalTimePeriod         int     `json:"minimal_time_period" `
	Remarks                   *string `json:"remarks"`
	AriaEnabled               *bool   `json:"aria_enabled" validate:"required"`
	DividenInvestType         *string `json:"dividen_invest_type"`
	NotaryName                *string `json:"notary_name"`
	NotaryAt                  *string `json:"notary_at"`
	NotaryName2               *string `json:"notary_name_2"`
	NotaryAt2                 *string `json:"notary_at_2"`
	PreferredLanguageID       *string `json:"preferred_language_id"`

	//Customer's Business Information
	TotalAsset1stYear           *string `json:"total_asset_1st_year"`
	TotalAsset2ndYear           *string `json:"total_asset_2nd_year"`
	TotalAsset3rdYear           *string `json:"total_asset_3rd_year"`
	TotalIncome1stYear          *string `json:"total_income_1st_year"`
	TotalIncome2ndYear          *string `json:"total_income_2nd_year"`
	TotalIncome3rdYear          *string `json:"total_income_3rd_year"`
	TotalOperatingIncome1stYear *string `json:"total_operating_income_1st_year"`
	TotalOperatingIncome2ndYear *string `json:"total_operating_income_2nd_year"`
	TotalOperatingIncome3rdYear *string `json:"total_operating_income_3rd_year"`
	TotalNetProfit1stYear       *string `json:"total_net_profit_1st_year"`
	TotalNetProfit2ndYear       *string `json:"total_net_profit_2nd_year"`
	TotalNetProfit3rdYear       *string `json:"total_net_profit_3rd_year"`
	Status                      *string `json:"status" validate:"required"`

	CustomerAccount   *[]CustomerAccountInfo `json:"customer_account" validate:"required"`
	BankAccounts      *[]BankAccountInfo     `json:"bank_accounts" validate:"required"`
	Sales             *[]SalesInfo           `json:"sales"`
	Correspondences   *[]CorrespondenceInfo  `json:"correspondences"`
	Beneficiaries     *[]BeneficiaryInfo     `json:"beneficiaries"`
	Occupation        *OccupationInfo        `json:"occupation"`
	OtherInformations *OtherInformationInfo  `json:"other_informations"`
	KMILNs            *[]KMILNInfo           `json:"kmilns"`
	Documents         *[]DocumentInfo        `json:"documents"`
	Identitys         *[]IdentityInfo        `json:"identitys"`
	ContactPersons    *[]ContactPersonInfo   `json:"contact_persons"`
	Ownership         *[]Ownership           `json:"ownership"`
}
