package customerrequest

type BankAccountInfo struct {
	ID               string `json:"id"`
	BankID           string `json:"bank_id" `
	BankBranchID     string `json:"bank_branch_id" `
	AccountNumber    string `json:"account_number" `
	McaAccount       string `json:"mca_account"`
	AccountName      string `json:"account_name" `
	AccountType      string `json:"account_type" `
	Currency         string `json:"currency" `
	BankBranchName   string `json:"bank_branch_name"`
	Branch           string `json:"branch"`
	JointAccountType string `json:"joint_account_type"`
	Status           string `json:"status"`
	IsPriority       string `json:"is_priority" `
	IsCustody        string `json:"is_custody" `
	IsTaxAmnesty     string `json:"is_tax_amnesty" `
	IsMCA            string `json:"is_mca"`
	PaymentSeqCode   int64  `json:"payment_seq_code"`
}
