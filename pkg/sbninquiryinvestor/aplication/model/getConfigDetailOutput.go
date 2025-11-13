package sbninquiryinvestormodel

type GetConfigDetailOutput struct {
	ConfigDetailID string `json:"config_detail_id"`
	ParentID       string `json:"parent_id"`
	TenantCode     string `json:"tenant_code"`
	ConfigKey      string `json:"config_key"`
	Label          string `json:"label"`
	Description    string `json:"description"`
	SortOrder      int    `json:"sort_order"`
	Value          string `json:"value"`
	NewValue       string `json:"new_value"`
	DataType       string `json:"data_type"`
	DefaultValue   string `json:"default_value"`
	AllowNull      bool   `json:"allow_null"`
	MaxLength      int    `json:"max_length"`
	MinValue       string `json:"min_value"`
	MaxValue       string `json:"max_value"`
}
