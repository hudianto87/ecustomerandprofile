package riskprofilemodel

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type InsertCustomerBankAccountRequest struct {
	PayloadBodyRequest InsertCustomerBankAccountBodyRequest
	CustomerId         string
	Audit              applicationmodel.AuditInfo
}

type InsertCustomerBankAccountBodyRequest struct {
	BankId           string `json:"bank_id"`
	BankBranchId     string `json:"bank_branch_id"`
	AccountNumber    string `json:"account_number"`
	AccountName      string `json:"account_name"`
	AccountType      string `json:"account_type"`
	Currency         string `json:"currency"`
	JointAccountType string `json:"joint_account_type"`
	Status           string `json:"status"`
	IsPriority       string `json:"is_priority"`
	IsCustody        string `json:"is_custody"`
	IsTaxAmnesty     string `json:"is_tax_amnesty"`
	IsMca            string `json:"is_mca"`
}
