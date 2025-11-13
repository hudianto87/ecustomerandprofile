package externalresponse

type BondYTMOutput struct {
	SettlementDate  string  `json:"settlement_date"`
	MaturityDate    string  `json:"maturity_date"`
	CouponRate      float64 `json:"coupon_rate"`
	Price           float64 `json:"price"`
	ParValue        float64 `json:"par_value"`
	Frequency       int     `json:"frequency"`
	Basis           int     `json:"basis"`
	YieldToMaturity float64 `json:"yield_to_maturity"`
}
