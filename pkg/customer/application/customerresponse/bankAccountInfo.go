package customerresponse

type BankAccountInfo struct {
	IDCustBankAccount string `json:"id_cust_bank_account"`
	BankID            string `json:"bank_id"`
	BankName          string `json:"bank_name"`
	BankBranchID      string `json:"bank_branch_id"`
	BankBranchName    string `json:"bank_branch_name"`
	AccountNumber     string `json:"account_number"`
	AccountName       string `json:"account_name"`
	AccountType       string `json:"account_type"`
	AccountTypeName   string `json:"account_type_name"`
	Currency          string `json:"currency"`
	CurrencyName      string `json:"currency_name"`
	Branch            string `json:"branch"`
	JointAccountType  string `json:"joint_account_type"`
	Status            string `json:"status"`
	IsPriority        string `json:"is_priority"`
	IsCustody         string `json:"is_custody"`
	IsTaxAmnesty      string `json:"is_tax_amnesty"`
	IsMCA             string `json:"is_mca"`
	PaymentSeqCode    int64  `json:"payment_seq_code"`
}
