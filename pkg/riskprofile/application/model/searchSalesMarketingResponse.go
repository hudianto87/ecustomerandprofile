package riskprofilemodel

import "time"

type SearchSalesMarketingResponse struct {
	List       []SearchSalesMarketingResponseData `json:"list"`
	TotalItems int                                `json:"total_items"`
	TotalPages int                                `json:"total_pages"`
	Page       int                                `json:"page"`
	PageSize   int                                `json:"page_size"`
	Start      time.Time                          `json:"start"`
	Finish     time.Time                          `json:"finish"`
	Duration   string                             `json:"duration"`
}

type SearchSalesMarketingResponseData struct {
	Index              int       `json:"index"`
	Id                 string    `json:"id"`
	TenantCode         string    `json:"tenant_code"`
	DataStatus         string    `json:"data_status"`
	Name               string    `json:"name"`
	LevelId            string    `json:"level_id"`
	EffectiveDate      time.Time `json:"effective_date"`
	Status             string    `json:"status"`
	Nik                string    `json:"nik"`
	ParentId           string    `json:"parent_id"`
	Code               string    `json:"code"`
	User               string    `json:"user"`
	UserId             string    `json:"user_id"`
	JobTitle           string    `json:"job_title"`
	IsPpj              bool      `json:"is_ppj"`
	Location           string    `json:"location"`
	LocationCode       string    `json:"location_code"`
	LocationBancas     string    `json:"location_bancas"`
	LocationCodeBancas string    `json:"location_code_bancas"`
	MarketingLevel     string    `json:"marketing_level"`
	MarketingStructure string    `json:"marketing_structure"`
	IsApperd           bool      `json:"is_apperd"`
}
