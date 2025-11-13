package sbninquiryinvestormodel

import "time"

// TransactionFeeChannel merepresentasikan data JSON utama
type GetParameterByIdOutput struct {
	ID               string                 `json:"id"`
	GroupName        string                 `json:"group_name"`
	MainValueCaption string                 `json:"main_value_caption"`
	DisplayCaption   string                 `json:"display_caption"`
	ParentName       string                 `json:"parent_name"`
	ParentValue      string                 `json:"parent_value"`
	ValueCaption1    string                 `json:"value_caption_1"`
	ValueCaption2    string                 `json:"value_caption_2"`
	ValueCaption3    string                 `json:"value_caption_3"`
	ValueCaption4    string                 `json:"value_caption_4"`
	ValueCaption5    string                 `json:"value_caption_5"`
	ValueCaption6    string                 `json:"value_caption_6"`
	ValueCaption7    string                 `json:"value_caption_7"`
	ValueCaption8    string                 `json:"value_caption_8"`
	ValueType1       string                 `json:"value_type_1"`
	ValueType2       string                 `json:"value_type_2"`
	ValueType3       string                 `json:"value_type_3"`
	ValueType4       string                 `json:"value_type_4"`
	ValueType5       string                 `json:"value_type_5"`
	ValueType6       string                 `json:"value_type_6"`
	ValueType7       string                 `json:"value_type_7"`
	ValueType8       string                 `json:"value_type_8"`
	Level            int                    `json:"level"`
	Permission       string                 `json:"permission"`
	Remarks          string                 `json:"remarks"`
	IsActive         bool                   `json:"is_active"`
	LastModifyTime   time.Time              `json:"last_modify_time"`
	LastModifyBy     string                 `json:"last_modify_by"`
	LastModifyHost   string                 `json:"last_modify_host"`
	Details          []TransactionFeeDetail `json:"details"`
}

// TransactionFeeDetail merepresentasikan data dalam array "details"
type TransactionFeeDetail struct {
	MainValue string `json:"main_value"`
	Display   string `json:"display"`
	SortOrder int    `json:"sort_order"`
	Color     string `json:"color"`
	AltValue1 string `json:"alt_value_1"`
	AltValue2 string `json:"alt_value_2"`
	AltValue3 string `json:"alt_value_3"`
	AltValue4 string `json:"alt_value_4"`
	AltValue5 string `json:"alt_value_5"`
	AltValue6 string `json:"alt_value_6"`
	AltValue7 string `json:"alt_value_7"`
	AltValue8 string `json:"alt_value_8"`
	Remarks   string `json:"remarks"`
	IsActive  bool   `json:"is_active"`
}
