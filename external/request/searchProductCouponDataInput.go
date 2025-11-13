package externalrequest

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type SearchProductCouponDataInput struct {
	applicationmodel.AuditInfo `json:"-"`
	ProductId                  string `json:"product_id"`
	Date                       string `json:"date"`
}
