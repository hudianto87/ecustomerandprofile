package externalrequest

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type InsertOrderInput struct {
	applicationmodel.AuditInfo
	CustomerID            string                `json:"customer_id"`
	ProductID             string                `json:"product_id"`
	SalesPersonID         string                `json:"sales_person_id"`
	TypeID                string                `json:"type_id"`
	ChannelID             string                `json:"channel_id"`
	DebitAccountNo        string                `json:"debit_account_no"`
	DetailTransactionBond DetailTransactionBond `json:"detail_transaction_bond"`
	DetailTransactionMF   DetailTransactionMF   `json:"detail_transaction_mf"`
	DetailTransactionXC   DetailTransactionXC   `json:"detail_transaction_xc"`
	OrderAmount           float64               `json:"order_amount"`
	ReferenceNo           string                `json:"reference_no"`
	ReferralCode          string                `json:"referral_code"`
	Remarks               string                `json:"remarks"`
}

type DetailTransactionBond struct {
	BFC         BFCDetails  `json:"bfc"`
	Buy         BuyDetails  `json:"buy"`
	OrderPlanID string      `json:"order_plan_id"`
	OrderTypeID string      `json:"order_type_id"`
	Sell        SellDetails `json:"sell"`
}

type BFCDetails struct {
	AccruedInterest  float64 `json:"accrued_interest"`
	DebitAccountNo   string  `json:"debit_account_no"`
	FaceValue        float64 `json:"face_value"`
	FeeAmount        float64 `json:"fee_amount"`
	InstDPAmount     float64 `json:"inst_dp_amount"`
	InstDPPercentage float64 `json:"inst_dp_percentage"`
	InstTenor        int     `json:"inst_tenor"`
	Installment      float64 `json:"installment"`
	Price            float64 `json:"price"`
	PriceDate        string  `json:"price_date"`
	PrincipalAmount  float64 `json:"principal_amount"`
	SettlementAmount float64 `json:"settlement_amount"`
	SettlementDate   string  `json:"settlement_date"`
	TaxAmount        float64 `json:"tax_amount"`
	TaxFeeAmount     float64 `json:"tax_fee_amount"`
	YTM              float64 `json:"ytm"`
}

type BuyDetails struct {
	AccruedInterest  float64 `json:"accrued_interest"`
	DebitAccountNo   string  `json:"debit_account_no"`
	FaceValue        float64 `json:"face_value"`
	FeeAmount        float64 `json:"fee_amount"`
	Price            float64 `json:"price"`
	PriceDate        string  `json:"price_date"`
	PrincipalAmount  float64 `json:"principal_amount"`
	SettlementAmount float64 `json:"settlement_amount"`
	SettlementDate   string  `json:"settlement_date"`
	TaxAmount        float64 `json:"tax_amount"`
	TaxFeeAmount     float64 `json:"tax_fee_amount"`
	YTM              float64 `json:"ytm"`
}

type SellDetails struct {
	AccruedInterest       float64 `json:"accrued_interest"`
	AccruedInterestForTax float64 `json:"accrued_interest_for_tax"`
	AccruedInterestTax    float64 `json:"accrued_interest_tax"`
	BuyID                 string  `json:"buy_id"`
	CapitaGain            float64 `json:"capita_gain"`
	CapitalGainTax        float64 `json:"capital_gain_tax"`
	CreditAccountNo       string  `json:"credit_account_no"`
	FaceValue             float64 `json:"face_value"`
	FeeAmount             float64 `json:"fee_amount"`
	Price                 float64 `json:"price"`
	PriceDate             string  `json:"price_date"`
	PrincipalAmount       float64 `json:"principal_amount"`
	SettlementAmountGross float64 `json:"settlement_amount_gross"`
	SettlementAmountNett  float64 `json:"settlement_amount_nett"`
	SettlementDate        string  `json:"settlement_date"`
	TaxFeeAmount          float64 `json:"tax_fee_amount"`
	TaxPercentage         float64 `json:"tax_percentage"`
}

type DetailTransactionMF struct {
	Installment          InstallmentDetails  `json:"installment"`
	IsCombineSubs        bool                `json:"is_combine_subs"`
	OrderPlanID          string              `json:"order_plan_id"`
	OrderTypeID          string              `json:"order_type_id"`
	PortfolioAccountID   string              `json:"portfolio_account_id"`
	PortfolioAccountNo   string              `json:"portfolio_account_no"`
	PortfolioAccountType string              `json:"portfolio_account_type"`
	Redemption           RedemptionDetails   `json:"redemption"`
	Subscription         SubscriptionDetails `json:"subscription"`
	Switching            SwitchingDetails    `json:"switching"`
}

type InstallmentDetails struct {
	Charges               *float64 `json:"charges"`
	DebitAccountNo        string   `json:"debit_account_no"`
	EndDebitedDate        string   `json:"end_debited_date"`
	Frequently            int      `json:"frequently"`
	InvestmentAmount      float64  `json:"investment_amount"`
	OrderFeeAmount        float64  `json:"order_fee_amount"`
	OrderFeePercentage    float64  `json:"order_fee_percentage"`
	OrderOptionID         string   `json:"order_option_id"`
	OrderSettlementAmount float64  `json:"order_settlement_amount"`
	OrderTaxAmount        float64  `json:"order_tax_amount"`
	OrderTaxPercentage    float64  `json:"order_tax_percentage"`
	RegularDebitDate      int      `json:"regular_debit_date"`
	SIPType               *string  `json:"sip_type"`
	StartDebitedDate      string   `json:"start_debited_date"`
	TotalTenor            int      `json:"total_tenor"`
}

type RedemptionDetails struct {
	Charges                   float64 `json:"charges"`
	CreditAccountNo           string  `json:"credit_account_no"`
	EstimatedRedemptionAmount float64 `json:"estimated_redemption_amount"`
	EstimatedSettlementAmount float64 `json:"estimated_settlement_amount"`
	IsRedeemAll               bool    `json:"is_redeem_all"`
	OrderFeeAmount            float64 `json:"order_fee_amount"`
	OrderFeeOption            string  `json:"order_fee_option"`
	OrderFeePercentage        float64 `json:"order_fee_percentage"`
	OrderSettlementDate       string  `json:"order_settlement_date"`
	OrderTaxAmount            float64 `json:"order_tax_amount"`
	OrderTaxPercentage        float64 `json:"order_tax_percentage"`
	PriceDate                 string  `json:"price_date"`
	ProductRefPrice           float64 `json:"product_ref_price"`
	RedemptionModeID          string  `json:"redemption_mode_id"`
	UnitToRedeem              float64 `json:"unit_to_redeem"`
}

type SubscriptionDetails struct {
	Charges               float64 `json:"charges"`
	DebitAccountNo        string  `json:"debit_account_no"`
	InvestmentAmount      float64 `json:"investment_amount"`
	OrderFeeAmount        float64 `json:"order_fee_amount"`
	OrderFeeConfig        string  `json:"order_fee_config"`
	OrderFeeOption        string  `json:"order_fee_option"`
	OrderFeePercentage    float64 `json:"order_fee_percentage"`
	OrderOptionID         string  `json:"order_option_id"`
	OrderSettlementAmount float64 `json:"order_settlement_amount"`
	OrderSettlementDate   string  `json:"order_settlement_date"`
	OrderTaxAmount        float64 `json:"order_tax_amount"`
	OrderTaxPercentage    float64 `json:"order_tax_percentage"`
	PriceDate             string  `json:"price_date"`
	ProductRefPrice       float64 `json:"product_ref_price"`
}

type SwitchingDetails struct {
	Charges                   float64 `json:"charges"`
	DebitedAccountNo          string  `json:"debited_account_no"`
	EstimatedSettlementAmount float64 `json:"estimated_settlement_amount"`
	EstimatedSwitchAmount     float64 `json:"estimated_switch_amount"`
	IsSwitchAll               bool    `json:"is_switch_all"`
	OrderFeeAmount            float64 `json:"order_fee_amount"`
	OrderFeeOption            string  `json:"order_fee_option"`
	OrderFeePercentage        float64 `json:"order_fee_percentage"`
	OrderTaxAmount            float64 `json:"order_tax_amount"`
	OrderTaxPercentage        float64 `json:"order_tax_percentage"`
	PortfolioAccountIDIn      string  `json:"portfolio_account_id_in"`
	PortfolioAccountNoIn      string  `json:"portfolio_account_no_in"`
	PortfolioAccountTypeIn    string  `json:"portfolio_account_type_in"`
	PriceDate                 string  `json:"price_date"`
	ProductRefPriceIn         float64 `json:"product_ref_price_in"`
	ProductRefPriceOut        float64 `json:"product_ref_price_out"`
	ProductSwitchingInID      string  `json:"product_switching_in_id"`
	SettlementDate            string  `json:"settlement_date"`
	SwitchModeID              string  `json:"switch_mode_id"`
	UnitToSwitch              float64 `json:"unit_to_switch"`
}

type DetailTransactionXC struct {
	DetailOrderXCReq     []DetailOrderXCReq `json:"detail_order_xc_req"`
	OrderEffective       string             `json:"order_effective"`
	OrderExpiryDate      string             `json:"order_expiry_date"`
	OrderExpiryTime      string             `json:"order_expiry_time"`
	OrderType            string             `json:"order_type"`
	StartObservationDate string             `json:"start_observation_date"`
	StartObservationTime string             `json:"start_observation_time"`
}

type DetailOrderXCReq struct {
	DebitAccountNo      string  `json:"debit_account_no"`
	BankPriceTarget     float64 `json:"bank_price_target"`
	BankSpread          float64 `json:"bank_spread"`
	CreditAccountNo     string  `json:"credit_account_no"`
	CustomerPriceTarget float64 `json:"customer_price_target"`
	EquivalentAmount    float64 `json:"equivalent_amount"`
	OrderAmount         float64 `json:"order_amount"`
	ReferenceRate       float64 `json:"reference_rate"`
	TransactionType     string  `json:"transaction_type"`
}
