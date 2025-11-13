package externalresponse

type SearchProductCouponDataOutput struct {
	LastCouponDate string  `json:"last_coupon_date"`
	NextCouponDate string  `json:"next_coupon_date"`
	LastCouponRate float64 `json:"last_coupon_rate"`
	NextCouponRate float64 `json:"next_coupon_rate"`
	AccruedDays    float64 `json:"accrued_days"`
	Base           string  `json:"base"`
	MaturityDate   string  `json:"maturity_date"`
	Frequency      string  `json:"frequency"`
}
