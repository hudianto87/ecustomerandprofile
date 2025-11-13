package customerresponse

type CustomerAccountResponse struct {
	Index                        int    `json:"index"`
	ID                           string `json:"id"`
	AccountTypeID                string `json:"account_type_id"`
	AccountTypeName              string `json:"account_type_name,omitempty"`
	RegisterDate                 string `json:"register_date"`
	AccountNumber                string `json:"account_number"`
	AccountStatusID              string `json:"account_status_id"`
	EffectiveDate                string `json:"effective_date"`
	ExpiredDate                  string `json:"expired_date"`
	GenerateDate                 string `json:"generate_date"`
	IsRequest                    bool   `json:"is_request"`
	Remarks                      string `json:"remarks"`
	SourceRegistrationGovernment string `json:"source_registration_government"`
	SourceRegistrationCorporate  string `json:"source_registration_corporate"`
	SourceRegistrationMutualFund string `json:"source_registration_mutual_fund"`
	IsInvestmentAckMF            bool   `json:"is_investment_ack_mf"`
	IsInvestmentAckCorp          bool   `json:"is_investment_ack_corp"`
}
