package externalresponse

import applicationresponse "E-CustomerAndProfile-Service/application/response"

type GetProductByCodeOutput struct {
	applicationresponse.BaseListResponse[ProductCode]
}

type ProductCode struct {
	Index             int     `json:"index"`
	ID                string  `json:"id"`
	TenantCode        string  `json:"tenant_code"`
	DataStatus        string  `json:"data_status"`
	Code              string  `json:"code"`
	FullName          string  `json:"full_name"`
	ShortName         string  `json:"short_name"`
	TypeID            string  `json:"type_id"`
	TypeName          string  `json:"type_name"`
	AssetClassID      string  `json:"asset_class_id"`
	AssetClassName    string  `json:"asset_class_name"`
	SubAssetClassID   string  `json:"sub_asset_class_id"`
	SubAssetClassName string  `json:"sub_asset_class_name"`
	RiskCategoryID    string  `json:"risk_category_id"`
	RiskCategoryName  string  `json:"risk_category_name"`
	CurrencyID        string  `json:"currency_id"`
	CurrencyName      string  `json:"currency_name"`
	UnderlyingID      string  `json:"underlying_id"`
	UnderlyingName    string  `json:"underlying_name"`
	RegionGroupID     *string `json:"region_group_id"`
	RegionGroupName   *string `json:"region_group_name"`
	FundTypeID        string  `json:"fund_type_id"`
	FundType          string  `json:"fund_type"`
	Status            string  `json:"status"`
	CreatedAt         string  `json:"created_at"`
	UpdatedAt         string  `json:"updated_at"`
}
