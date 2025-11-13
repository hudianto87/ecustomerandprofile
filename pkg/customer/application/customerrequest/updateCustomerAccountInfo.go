package customerrequest

type UpdateCustomerAccountInfo struct {
	ID            string `json:"id" validate:"required"`
	AccountTypeID string `json:"account_type_id" validate:"required"`
	RegisterDate  string `json:"register_date"`
	IsRequest     bool   `json:"is_request" validate:"required"`
	Remarks       string `json:"remarks"`
}
