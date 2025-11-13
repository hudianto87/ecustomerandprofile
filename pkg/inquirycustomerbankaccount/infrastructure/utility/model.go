package v2inquirycustomerbankaccountutility

import (
	externalresponse "E-CustomerAndProfile-Service/external/response"
)

type BankAccount struct {
	ID               string  `json:"id,omitempty"`
	BankId           string  `json:"bank_id"`
	BankName         string  `json:"bank_name"`
	AccountName      string  `json:"account_name"`
	AccountType      string  `json:"account_type"`
	AccountTypeName  string  `json:"account_type_name"`
	AccountNumber    string  `json:"account_number"`
	Currency         string  `json:"currency"`
	CurrencyName     string  `json:"currency_name"`
	IsTaxAmnesty     string  `json:"is_tax_amnesty"`
	AvailableBalance float64 `json:"available_balance"`
	LedgerBalance    float64 `json:"ledger_balance"`
	AccountDesc      string  `json:"account_desc"`
	BankBranchID     string  `json:"bank_branch_id"`
	BankBranchName   string  `json:"bank_branch_name"`
	McaAccount       string  `json:"mca_account"`
	SIBSCode         string  `json:"sibs_code"`
	Branch           string  `json:"branch"`
	JointAccountType string  `json:"joint_account_type"`
	Status           string  `json:"status"`
	IsPriority       string  `json:"is_priority"`
	IsCustody        string  `json:"is_custody"`
	IsMCA            string  `json:"is_mca"`
	PaymentSeqCode   int64   `json:"payment_seq_code"`
}

func NewBankAccountFromInquiryCustomerBankAccountOutput(output externalresponse.BankAccountSummaryInquiry) BankAccount {
	return BankAccount{
		BankId:           output.BankID,
		BankName:         output.BankName,
		BankBranchID:     output.BankBranchID,
		AccountType:      output.AccountType,
		AccountName:      output.AccountName,
		AccountTypeName:  output.AccountTypeName,
		AccountNumber:    output.AccountNumber,
		Currency:         output.Currency,
		CurrencyName:     output.CurrencyName,
		IsTaxAmnesty:     output.IsTaxAmnesty,
		AvailableBalance: output.AvailableBalance,
		LedgerBalance:    output.LedgerBalance,
		AccountDesc:      output.Desc,
	}
}
