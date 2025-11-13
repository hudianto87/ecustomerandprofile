package riskprofilemodel

type InsertCustomerBankAccountResponse struct {
	ID               string `json:"id"`
	BankId           string `json:"bank_id"`
	BIC              string `json:"BIC"`
	BankBranchId     string `json:"bank_branch_id"`
	AccountNumber    string `json:"account_number"`
	AccountName      string `json:"account_name"`
	AccountType      string `json:"account_type"`
	AccountTypeName  string `json:"account_type_name"`
	SibsCode         string `json:"sibs_code"`
	Currency         string `json:"currency"`
	Branch           string `json:"branch"`
	JointAccountType string `json:"joint_account_type"`
	Status           string `json:"status"`
	IsPriority       string `json:"is_priority"`
	IsCustody        string `json:"is_custody"`
	IsTaxAmnesty     string `json:"is_tax_amnesty"`
	IsMca            string `json:"is_mca"`
}
