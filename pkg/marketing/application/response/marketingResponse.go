package v2marketingapplicationresponse

import (
	"time"
)

type MarketingResponse struct {
	ID                 string    `json:"id"`
	Name               string    `json:"name"`
	LevelID            string    `json:"level_id"`
	NIK                string    `json:"nik"`
	User               string    `json:"user"`
	UserID             string    `json:"user_id"`
	Code               string    `json:"code"`
	SexID              string    `json:"sex_id"`
	BirthOfDate        time.Time `json:"birth_of_date"`
	MaritalStatusID    string    `json:"marital_status_id"`
	NationalityID      string    `json:"nationality_id"`
	MarketingTypeID    string    `json:"marketing_type_id"`
	OccupationID       string    `json:"occupation_id"`
	TaxNumber          string    `json:"tax_number"`
	MothersMaidenName  string    `json:"mothers_maiden_name"`
	Beneficiary        string    `json:"beneficiary"`
	OfficeCode         string    `json:"office_code"`
	TaxCategory        string    `json:"tax_category"`
	IDType             string    `json:"id_type"`
	IDNumber           string    `json:"id_number"`
	ExternalCode       string    `json:"external_code"`
	IDIssuedDate       time.Time `json:"id_issued_date"`
	IDExpiredDate      time.Time `json:"id_expired_date"`
	Status             string    `json:"status"`
	EffectiveDate      time.Time `json:"effective_date"`
	Location           string    `json:"location"`
	LocationCode       string    `json:"location_code"`
	JobTitle           string    `json:"job_title"`
	LocationBancas     string    `json:"location_bancas"`
	LocationCodeBancas string    `json:"location_code_bancas"`
	IsPPJ              bool      `json:"is_ppj"`
	IsUpdateStructure  bool      `json:"is_update_structure"`
	ParentID           string    `json:"parent_id"`
	MarketingStructure string    `json:"marketing_structure"`
	MoveMarketing      string    `json:"move_marketing"`
	IsPreferred        bool      `json:"is_preferred"`
	IsRegular          bool      `json:"is_regular"`
	IsPrivate          bool      `json:"is_private"`
	BiCode             string    `json:"bi_code"`
	InactiveDate       time.Time `json:"inactive_date"`
	SprintCode         string    `json:"sprint_code"`
	IsResign           bool      `json:"is_resign"`
}
