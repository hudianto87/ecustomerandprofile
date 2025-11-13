package v2marketingcoreentities

import (
	"time"
)

type Marketing struct {
	ID                 int64
	Name               string
	LevelID            string
	NIK                string
	User               string
	UserID             string
	Code               string
	SexID              string
	BirthOfDate        time.Time
	MaritalStatusID    string
	NationalityID      string
	MarketingTypeID    string
	OccupationID       string
	TaxNumber          string
	MothersMaidenName  string
	Beneficiary        string
	OfficeCode         string
	TaxCategory        string
	IDType             string
	IDNumber           string
	ExternalCode       string
	IDIssuedDate       time.Time
	IDExpiredDate      time.Time
	Status             string
	EffectiveDate      time.Time
	Location           string
	LocationCode       string
	JobTitle           string
	LocationBancas     string
	LocationCodeBancas string
	IsPPJ              bool
	IsUpdateStructure  bool
	ParentID           int64
	MoveMarketing      int64
	IsPreferred        bool
	IsRegular          bool
	IsResign           bool
	IsPrivate          bool
	BiCode             string
	InactiveDate       time.Time
	SprintCode         string
	APERDBranch        string
}
