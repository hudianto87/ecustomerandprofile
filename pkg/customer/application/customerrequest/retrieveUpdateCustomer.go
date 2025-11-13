package customerrequest

type RetrieveUpdateCustomerInfo struct {
	BankAccounts      []BankAccounts    `json:"bank_accounts"`
	CustomerDetails   []CustomerDetail  `json:"customer_details"`
	CustomerAddresses []CustomerAddress `json:"customer_addresses"`
}

type CustomerDetail struct {
	ID              string      `json:"id"`
	FieldName       string      `json:"field_name"`
	Name            string      `json:"name"`
	OldValue        interface{} `json:"old_value"`
	NewValue        interface{} `json:"new_value"`
	NewValueDisplay string      `json:"new_value_display"`
	OldValueDisplay string      `json:"old_value_display"`
	TableName       string      `json:"table_name"`
}

type BankAccounts struct {
	ID            string `json:"id"`
	AccountNumber string `json:"account_number"`
	AccountName   string `json:"account_name"`
	AccountType   string `json:"account_type"`
	Currency      string `json:"currency"`
	Branch        string `json:"branch"`
	BankID        string `json:"bank_id"`
	BankBranchID  string `json:"bank_branch_id"`
	RegisterDate  string `json:"register_date"`
	Status        string `json:"status"`
	Register      string `json:"register"`
}

type CustomerAddress struct {
	ID            string      `json:"id"`
	TableName     string      `json:"table_name"`
	Name          string      `json:"name"`
	FieldName     string      `json:"field_name"`
	OldValue      interface{} `json:"old_value"`
	NewValue      interface{} `json:"new_value"`
	AddressTypeID string      `json:"address_type_id"`
}
