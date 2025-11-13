package externalrequest

import (
	applicationmodel "E-CustomerAndProfile-Service/application/model"
	"time"
)

type SearchOutStandingFifoWithHoldInput struct {
	applicationmodel.AuditInfo
	OutstandingPosition time.Time
	CustomerId          string
	ProductId           string
	BuyTransactionId    string
}
