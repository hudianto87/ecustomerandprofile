package externalresponse

import "time"

type SearchHolidayDataOutput struct {
	List       []HolidayData `json:"list"`
	TotalItems int           `json:"total_items"`
	TotalPages int           `json:"total_pages"`
	Page       int           `json:"page"`
	PageSize   int           `json:"page_size"`
	Start      time.Time     `json:"start"`
	Finish     time.Time     `json:"finish"`
	Duration   string        `json:"duration"`
}

type HolidayData struct {
	Index          int       `json:"index"`
	ID             string    `json:"id"`
	TenantCode     string    `json:"tenant_code"`
	DataStatus     string    `json:"data_status"`
	CurrencyID     string    `json:"currency_id"`
	Currency       string    `json:"currency"`
	HolidayDate    time.Time `json:"holiday_date"`
	Type           string    `json:"type"`
	AssetClassType string    `json:"asset_class_type"`
	IsBursa        bool      `json:"is_bursa"`
	IsBI           bool      `json:"is_bi"`
	Description    string    `json:"description"`
	Remarks        string    `json:"remarks"`
}
