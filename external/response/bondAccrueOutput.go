package externalresponse

type BondAccrueOutput struct {
	LastCouponDate   string  `json:"last_coupon_date"`
	NextCouponDate   string  `json:"next_coupon_date"`
	DateReport       string  `json:"date_report"`
	DaysAccrue       int     `json:"days_accrue"`
	DailyAccrueTrans float64 `json:"daily_accrue_trans"`
	AccrueInterest   float64 `json:"accrue_interest"`
}
