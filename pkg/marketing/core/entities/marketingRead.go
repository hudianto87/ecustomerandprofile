package v2marketingcoreentities

import "time"

type MarketingRead struct {
	ID                 string
	TenantCode         string
	DataStatus         string
	TreeCode           string
	Name               string
	Level              string
	NIK                string
	ParentID           string
	Code               string
	User               string
	UserID             string
	JobTitle           string
	IsPPJ              bool
	Location           string
	LocationCode       string
	LocationBancas     string
	LocationCodeBancas string
	MarketingStructure string
	IsApperd           bool
	EffectiveDate      time.Time
	Status             string
}
