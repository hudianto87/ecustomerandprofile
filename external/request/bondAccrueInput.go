package externalrequest

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type BondAccrueInput struct {
	applicationmodel.AuditInfo `json:"-"`
	LastCouponDate             string  `json:"last_coupon_date"`
	NextCouponDate             string  `json:"next_coupon_date"`
	DateReport                 string  `json:"date_report"`
	IntRate                    float64 `json:"int_rate"`
	Frequency                  string  `json:"frequency"`
	TransactionUnit            int64   `json:"transaction_unit"`
	Method                     string  `json:"method"`
}
