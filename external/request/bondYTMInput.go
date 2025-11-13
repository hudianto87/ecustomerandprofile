package externalrequest

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type BondYTMInput struct {
	applicationmodel.AuditInfo `json:"-"`
	Settlement                 string  `json:"settlement"`
	Maturity                   string  `json:"maturity"`
	CouponRate                 float64 `json:"coupon_rate"`
	Price                      string  `json:"price"`
	ParValue                   float64 `json:"par_value"`
	Frequency                  string  `json:"frequency"`
	Basis                      string  `json:"basis"`
}
