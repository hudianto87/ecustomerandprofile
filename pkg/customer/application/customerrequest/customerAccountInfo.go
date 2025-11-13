package customerrequest

type CustomerAccountInfo struct {
	ID                           string `json:"id"`
	AccountTypeID                string `json:"account_type_id"`
	RegisterDate                 string `json:"register_date"`
	IsRequest                    bool   `json:"is_request"`
	Remarks                      string `json:"remarks"`
	SourceRegistrationGovernment string `json:"source_registration_government"`
	SourceRegistrationCorporate  string `json:"source_registration_corporate"`
	SourceRegistrationMutualFund string `json:"source_registration_mutual_fund"`
	IsInvestmentAckMF            bool   `json:"is_investment_ack_mf"`
	IsInvestmentAckCorp          bool   `json:"is_investment_ack_corp"`
}
