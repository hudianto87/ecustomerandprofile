package externalresponse

import applicationresponse "E-CustomerAndProfile-Service/application/response"

type SearchMarketingStructureDataOutput struct {
	applicationresponse.BaseListResponse[SalesData]
}

type SalesData struct {
	Index                   int    `json:"index"`
	ID                      string `json:"id"`
	TenantCode              string `json:"tenant_code"`
	DataStatus              string `json:"data_status"`
	Level1MarketingDetailID string `json:"level1_marketing_detail_id"`
	Level2MarketingDetailID string `json:"level2_marketing_detail_id"`
	Level3MarketingDetailID string `json:"level3_marketing_detail_id"`
	Level4MarketingDetailID string `json:"level4_marketing_detail_id"`
	EffectiveDate           string `json:"effective_date"`
	IsStaffing              bool   `json:"is_staffing"`
	IsResign                bool   `json:"is_resign"`
	NIK                     string `json:"nik"`
	AreaCode                string `json:"area_code"`
	AreaName                string `json:"area_name"`
	RegionCode              string `json:"region_code"`
	RegionName              string `json:"region_name"`
	BranchCode              string `json:"branch_code"`
	BranchName              string `json:"branch_name"`
	SalesCode               string `json:"sales_code"`
	SalesName               string `json:"sales_name"`
	SalesUser               string `json:"sales_user"`
	CIF                     string `json:"cif"`
	NasabahName             string `json:"nasabah_name"`
}
