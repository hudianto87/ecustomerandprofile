package externalresponse

type SearchMarketingDataOutput struct {
	List       []MarketingData `json:"list"`
	TotalItems int             `json:"total_items"`
	TotalPages int             `json:"total_pages"`
	Page       int             `json:"page"`
	PageSize   int             `json:"page_size"`
	Start      string          `json:"start"`
	Finish     string          `json:"finish"`
	Duration   string          `json:"duration"`
}

type MarketingData struct {
	Index              int     `json:"index"`
	ID                 string  `json:"id"`
	TenantCode         string  `json:"tenant_code"`
	DataStatus         string  `json:"data_status"`
	Name               string  `json:"name"`
	LevelID            string  `json:"level_id"`
	EffectiveDate      *string `json:"effective_date"`
	Status             string  `json:"status"`
	NIK                string  `json:"nik"`
	ParentID           string  `json:"parent_id"`
	Code               string  `json:"code"`
	User               string  `json:"user"`
	UserID             string  `json:"user_id"`
	JobTitle           string  `json:"job_title"`
	IsPPJ              bool    `json:"is_ppj"`
	Location           string  `json:"location"`
	LocationCode       string  `json:"location_code"`
	LocationBancas     string  `json:"location_bancas"`
	LocationCodeBancas string  `json:"location_code_bancas"`
	MarketingLevel     string  `json:"marketing_level"`
	MarketingStructure string  `json:"marketing_structure"`
	IsApperd           bool    `json:"is_apperd"`
}
