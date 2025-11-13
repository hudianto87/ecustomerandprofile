package customerresponse

type BankAccountResponse struct {
	Index            int    `json:"index,omitempty"`
	ID               string `json:"id,omitempty"`
	BankID           string `json:"bank_id"`
	BIC              string `json:"BIC"`
	BankName         string `json:"bank_name"`
	BankBranchID     string `json:"bank_branch_id"`
	BankBranchName   string `json:"bank_branch_name"`
	AccountNumber    string `json:"account_number"`
	McaAccount       string `json:"mca_account"`
	AccountName      string `json:"account_name"`
	AccountType      string `json:"account_type"`
	AccountTypeName  string `json:"account_type_name"`
	SIBSCode         string `json:"sibs_code"`
	Currency         string `json:"currency"`
	CurrencyName     string `json:"currency_name"`
	Branch           string `json:"branch"`
	JointAccountType string `json:"joint_account_type"`
	Status           string `json:"status"`
	IsPriority       string `json:"is_priority"`
	IsCustody        string `json:"is_custody"`
	IsTaxAmnesty     string `json:"is_tax_amnesty"`
	IsMCA            string `json:"is_mca"`
	PaymentSeqCode   int64  `json:"payment_seq_code"`
}
