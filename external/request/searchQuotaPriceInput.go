package externalrequest

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type SearchQuotaPriceInput struct {
	applicationmodel.AuditInfo `json:"-"`
	ProductId                  string `json:"product_id"`
}
