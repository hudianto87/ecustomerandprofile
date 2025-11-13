package v2marketingcoreentities

import "time"

type MarketingStructureBySalesID struct {
	Index         int32     `json:"index"`
	Id            string    `json:"id"`
	LevelID       string    `json:"level_id"`
	TenantCode    string    `json:"tenant_code"`
	EffectiveDate time.Time `json:"effective_date"`
	SalesName     string    `json:"sales_name"`
	SalesCode     string    `json:"sales_code"`
	SalesID       string    `json:"sales_id"`
	SalesNIK      string    `json:"sales_nik"`
	RegionName    string    `json:"region_name"`
	RegionCode    string    `json:"region_code"`
	RegionID      string    `json:"region_id"`
	AreaName      string    `json:"area_name"`
	AreaCode      string    `json:"area_code"`
	AreaID        string    `json:"area_id"`
	BranchName    string    `json:"branch_name"`
	BranchCode    string    `json:"branch_code"`
	BranchID      string    `json:"branch_id"`
}
