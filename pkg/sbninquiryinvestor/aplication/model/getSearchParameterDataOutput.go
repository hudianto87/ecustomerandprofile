package sbninquiryinvestormodel

import "time"

// GetSearchParameterDataOutput
// GetDataParameterOutput
// Response merepresentasikan struktur utama JSON
type GetSearchParameterDataOutput struct {
	List       []SBNSetting `json:"list"`
	TotalItems int          `json:"total_items"`
	TotalPages int          `json:"total_pages"`
	Page       int          `json:"page"`
	PageSize   int          `json:"page_size"`
	Start      time.Time    `json:"start"`
	Finish     time.Time    `json:"finish"`
	Duration   string       `json:"duration"`
}

type ParameterList struct {
	List []SBNSetting `json:"list"`
}

type GetDataParameterOutput struct {
	Data       ParameterList `json:"data"`
	TotalItems int           `json:"total_items"`
	TotalPages int           `json:"total_pages"`
	Page       int           `json:"page"`
	PageSize   int           `json:"page_size"`
	Start      time.Time     `json:"start"`
	Finish     time.Time     `json:"finish"`
	Duration   string        `json:"duration"`
}

// SBNSetting merepresentasikan data dalam array "list"
type SBNSetting struct {
	Index            int    `json:"index"`
	ID               string `json:"id"`
	TenantCode       string `json:"tenant_code"`
	DataStatus       string `json:"data_status"`
	GroupName        string `json:"group_name"`
	MainValueCaption string `json:"main_value_caption"`
	DisplayCaption   string `json:"display_caption"`
	ParentName       string `json:"parent_name"`
	ParentValue      string `json:"parent_value"`
	ValueCaption1    string `json:"value_caption_1"`
	ValueCaption2    string `json:"value_caption_2"`
	ValueCaption3    string `json:"value_caption_3"`
	ValueCaption4    string `json:"value_caption_4"`
	ValueCaption5    string `json:"value_caption_5"`
	ValueCaption6    string `json:"value_caption_6"`
	ValueCaption7    string `json:"value_caption_7"`
	ValueCaption8    string `json:"value_caption_8"`
	ValueType1       string `json:"value_type_1"`
	ValueType2       string `json:"value_type_2"`
	ValueType3       string `json:"value_type_3"`
	ValueType4       string `json:"value_type_4"`
	ValueType5       string `json:"value_type_5"`
	ValueType6       string `json:"value_type_6"`
	ValueType7       string `json:"value_type_7"`
	ValueType8       string `json:"value_type_8"`
	Level            int    `json:"level"`
	Permission       string `json:"permission"`
	Remarks          string `json:"remarks"`
	IsActive         bool   `json:"is_active"`
}
