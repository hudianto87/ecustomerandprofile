package externalresponse

import "time"

type GetMarketingByIdOutput struct {
	ID                          string                   `json:"id"`
	DataStatus                  string                   `json:"data_status"`
	MarketingLevel              string                   `json:"marketing_level"`
	MarketingStructure          string                   `json:"marketing_structure"`
	Name                        string                   `json:"name"`
	LevelID                     string                   `json:"level_id"`
	NIK                         string                   `json:"nik"`
	User                        string                   `json:"user"`
	UserID                      string                   `json:"user_id"`
	Code                        string                   `json:"code"`
	SexID                       string                   `json:"sex_id"`
	BirthOfDate                 string                   `json:"birth_of_date"`
	MaritalStatusID             string                   `json:"marital_status_id"`
	NationalityID               string                   `json:"nationality_id"`
	MarketingTypeID             string                   `json:"marketing_type_id"`
	OccupationID                string                   `json:"occupation_id"`
	TaxNumber                   string                   `json:"tax_number"`
	MothersMaidenName           string                   `json:"mothers_maiden_name"`
	Beneficiary                 string                   `json:"beneficiary"`
	OfficeCode                  string                   `json:"office_code"`
	TaxCategory                 string                   `json:"tax_category"`
	IDType                      string                   `json:"id_type"`
	IDNumber                    string                   `json:"id_number"`
	ExternalCode                string                   `json:"external_code"`
	IDIssuedDate                *string                  `json:"id_issued_date"`
	IDExpiredDate               *string                  `json:"id_expired_date"`
	Status                      string                   `json:"status"`
	EffectiveDate               string                   `json:"effective_date"`
	Location                    string                   `json:"location"`
	LocationCode                string                   `json:"location_code"`
	JobTitle                    string                   `json:"job_title"`
	LocationBancas              string                   `json:"location_bancas"`
	LocationCodeBancas          string                   `json:"location_code_bancas"`
	WaperdPpjID                 string                   `json:"waperd_ppj_id"`
	IsPpj                       bool                     `json:"is_ppj"`
	IsUpdateStructure           bool                     `json:"is_update_structure"`
	ParentID                    string                   `json:"parent_id"`
	IsPreferred                 bool                     `json:"is_preferred"`
	IsRegular                   bool                     `json:"is_regular"`
	IsPrivate                   bool                     `json:"is_private"`
	MoveMarketing               string                   `json:"move_marketing"`
	Segment                     string                   `json:"segment"`
	CorpTitle                   string                   `json:"corp_title"`
	IsSyariah                   bool                     `json:"is_syariah"`
	DataSource                  string                   `json:"data_source"`
	ReportToID                  int                      `json:"report_to_id"`
	MainBranchInitial           string                   `json:"main_branch_initial"`
	LocationPositionInitial     string                   `json:"location_position_initial"`
	JoiningOnStaffingSpt        *string                  `json:"joining_on_staffing_spt"`
	Handled                     string                   `json:"handled"`
	SegmentGroup                string                   `json:"segment_group"`
	KodeBranchInitAperd         string                   `json:"kode_branch_init_aperd"`
	InternalCertificationBancas string                   `json:"internal_certification_bancas"`
	BiCode                      string                   `json:"bi_code"`
	InactiveDate                *string                  `json:"inactive_date"`
	SprintCode                  string                   `json:"sprint_code"`
	IsApperd                    bool                     `json:"is_apperd"`
	IsStaffing                  bool                     `json:"is_staffing"`
	MarketingBank               []MarketingBank          `json:"marketing_bank"`
	Correspondences             interface{}              `json:"correspondences"`
	MarketingProduct            interface{}              `json:"marketing_product"`
	MarketingCertification      []MarketingCertification `json:"marketing_certification"`
}

type MarketingBank struct {
	ID            string `json:"id"`
	AgentID       string `json:"agent_id"`
	BankID        string `json:"bank_id"`
	BankBranchID  string `json:"bank_branch_id"`
	AccountNumber string `json:"account_number"`
	AccountName   string `json:"account_name"`
	AccountType   string `json:"account_type"`
	Currency      string `json:"currency"`
	Status        string `json:"status"`
	IsPriority    bool   `json:"is_priority"`
}

type MarketingCertification struct {
	ID                   string    `json:"id"`
	AgentID              string    `json:"agent_id"`
	CertificateTypeID    string    `json:"certificate_type_id"`
	CertificateFormatID  string    `json:"certificate_format_id"`
	CertificateNo        string    `json:"certificate_no"`
	CertificateStartDate time.Time `json:"certificate_start_date"`
	CertificateEndDate   time.Time `json:"certificate_end_date"`
	CertificateYear      *string   `json:"certificate_year,omitempty"`
	CertificateStatusID  string    `json:"certificate_status_id"`
	CertificatePPNo      string    `json:"certificate_pp_no"`
	XXXXFormat           string    `json:"xxxx_format"`
	YYYYFormat           string    `json:"yyyy_format"`
	DeliveryMethodID     string    `json:"delivery_method_id"`
	Title                string    `json:"title"`
}
