package riskprofilemodel

type RiskProfileResponseData struct {
	Id               string            `json:"id"`
	TenantCode       string            `json:"tenant_code"`
	DataStatus       string            `json:"data_status"`
	GroupName        string            `json:"group_name"`
	GroupCode        string            `json:"group_code"`
	IsActive         bool              `json:"is_active"`
	RiskProfiles     []RiskProfileData `json:"risk_profiles"`
	LastModifiedTime string            `json:"last_modified_time"`
	LastModifiedDate string            `json:"last_modified_date"`
	LastModifiedBy   string            `json:"last_modified_by"`
}

type RiskProfileData struct {
	Id                 string `json:"id"`
	RiskProfileGroupId string `json:"risk_profile_group_id"`
	Level              int    `json:"level"`
	Name               string `json:"name"`
	ShortDescription   string `json:"short_description"`
	Description        string `json:"description"`
	MinValue           int    `json:"min_value"`
	MaxValue           int    `json:"max_value"`
	Remarks            string `json:"remarks"`
}
