package externalrequest

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type SearchHolidayDataInput struct {
	applicationmodel.AuditInfo `json:"-"`
	HolidayDate                string `json:"holiday_date"`
	CurrencyId                 string `json:"currency_id"`
	Type                       string `json:"type"`
}
