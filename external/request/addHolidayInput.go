package externalrequest

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type AddHolidayInput struct {
	applicationmodel.AuditInfo `json:"-"`
	CurrentDate                string `json:"current_date"`
	DaysToAdd                  int    `json:"days_to_add"`
}
