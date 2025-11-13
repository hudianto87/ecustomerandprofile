package riskprofilemodel

type SalesMarketingResponse struct {
	Id                          string                         `json:"id"`
	DataStatus                  string                         `json:"data_status"`
	MarketingLevel              string                         `json:"marketing_level"`
	MarketingStructure          string                         `json:"marketing_structure"`
	Name                        string                         `json:"name"`
	LevelId                     string                         `json:"level_id"`
	Nik                         string                         `json:"nik"`
	User                        string                         `json:"user"`
	UserId                      string                         `json:"user_id"`
	Code                        string                         `json:"code"`
	SexId                       string                         `json:"sex_id"`
	BirthOfDate                 string                         `json:"birth_of_date"`
	MaritalStatusId             string                         `json:"marital_status_id"`
	NationalityId               string                         `json:"nationality_id"`
	MarketingTypeId             string                         `json:"marketing_type_id"`
	OccupationId                string                         `json:"occupation_id"`
	TaxNumber                   string                         `json:"tax_number"`
	MothersMaidenName           string                         `json:"mothers_maiden_name"`
	Beneficiary                 string                         `json:"beneficiary"`
	OfficeCode                  string                         `json:"office_code"`
	TaxCategory                 string                         `json:"tax_category"`
	IdType                      string                         `json:"id_type"`
	IdNumber                    string                         `json:"id_number"`
	ExternalCode                string                         `json:"external_code"`
	IdIssuedDate                string                         `json:"id_issued_date"`
	IdExpiredDate               string                         `json:"id_expired_date"`
	Status                      string                         `json:"status"`
	EffectiveDate               interface{}                    `json:"effective_date"`
	Location                    string                         `json:"location"`
	LocationCode                string                         `json:"location_code"`
	JobTitle                    string                         `json:"job_title"`
	LocationBancas              string                         `json:"location_bancas"`
	LocationCodeBancas          string                         `json:"location_code_bancas"`
	WaperdPpjId                 string                         `json:"waperd_ppj_id"`
	IsPpj                       bool                           `json:"is_ppj"`
	IsUpdateStructure           bool                           `json:"is_update_structure"`
	ParentId                    string                         `json:"parent_id"`
	IsPreferred                 bool                           `json:"is_preferred"`
	IsRegular                   bool                           `json:"is_regular"`
	IsPrivate                   bool                           `json:"is_private"`
	MoveMarketing               string                         `json:"move_marketing"`
	Segment                     string                         `json:"segment"`
	CorpTitle                   string                         `json:"corp_title"`
	IsSyariah                   bool                           `json:"is_syariah"`
	DataSource                  string                         `json:"data_source"`
	ReportToId                  int64                          `json:"report_to_id"`
	MainBranchInitial           string                         `json:"main_branch_initial"`
	LocationPositionInitial     string                         `json:"location_position_initial"`
	JoiningOnStaffingSpt        string                         `json:"joining_on_staffing_spt"`
	Handled                     string                         `json:"handled"`
	SegmentGroup                string                         `json:"segment_group"`
	KodeBranchInitAperd         string                         `json:"kode_branch_init_aperd"`
	InternalCertificationBancas string                         `json:"internal_certification_bancas"`
	BiCode                      string                         `json:"bi_code"`
	InactiveDate                string                         `json:"inactive_date"`
	SprintCode                  string                         `json:"sprint_code"`
	IsApperd                    bool                           `json:"is_apperd"`
	IsStaffing                  bool                           `json:"is_staffing"`
	MarketingBank               []SalesMarketingBank           `json:"marketing_bank"`
	Corespondences              []SalesMarketingCorrespondence `json:"corespondences"`
	MarketingProducts           []SalesMarketingProduct        `json:"marketing_products"`
	MarketingCertification      []SalesMarketingCertification  `json:"marketing_certification"`
}

type SalesMarketingBank struct {
	Id            string `json:"id"`
	AgentId       string `json:"agent_id"`
	BankId        string `json:"bank_id"`
	BankBranchId  string `json:"bank_branch_id"`
	AccountNumber string `json:"account_number"`
	AccountName   string `json:"account_name"`
	AccountType   string `json:"account_type"`
	Currency      string `json:"currency"`
	Status        string `json:"status"`
	IsPriority    bool   `json:"is_priority"`
}

type SalesMarketingCorrespondence struct {
	Id          string `json:"id"`
	AgentId     string `json:"agent_id"`
	Type        string `json:"type"`
	CountryId   string `json:"country_id"`
	ProvinceId  string `json:"province_id"`
	Address     string `json:"address"`
	PostalCode  string `json:"postal_code"`
	PhoneNumber string `json:"phone_number"`
	FaxNumber   string `json:"fax_number"`
	Email       string `json:"email"`
	CityId      string `json:"city_id"`
	DistrictId  string `json:"district_id"`
}

type SalesMarketingProduct struct {
	Id                string  `json:"id"`
	AgentId           string  `json:"agent_id"`
	ProductId         string  `json:"product_id"`
	EffectiveDate     string  `json:"effective_date"`
	SharingFeeId      string  `json:"sharing_fee_id"`
	SharingFeeCharges float64 `json:"sharing_fee_charges"`
	OtherFeeId        string  `json:"other_fee_id"`
	OtherFeeCharges   float64 `json:"other_fee_charges"`
	Remarks           string  `json:"remarks"`
}

type SalesMarketingCertification struct {
	Id                   string `json:"id"`
	AgentId              string `json:"agent_id"`
	CertificateTypeId    string `json:"certificate_type_id"`
	CertificateFormatId  string `json:"certificate_format_id"`
	CertificateNo        string `json:"certificate_no"`
	CertificateStartDate string `json:"certificate_start_date"`
	CertificateEndDate   string `json:"certificate_end_date"`
	CertificateYear      string `json:"certificate_year"`
	CertificateStatusId  string `json:"certificate_status_id"`
	CertificatePpNo      string `json:"certificate_pp_no"`
	XxxxFormat           string `json:"xxxx_format"`
	YyyyFormat           string `json:"yyyy_format"`
	DeliveryMethodId     string `json:"delivery_method_id"`
	Title                string `json:"title"`
}
