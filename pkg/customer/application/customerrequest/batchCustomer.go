package customerrequest

type BatchCustomerInfo struct {
	Action  string   `json:"action" validate:"required"`
	ID      []string `json:"id" validate:"required"`
	Remarks string   `json:"remarks"`
}
