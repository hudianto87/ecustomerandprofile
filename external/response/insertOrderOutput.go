package externalresponse

type InsertOrderOutput struct {
	AddPayoutAmount                  float64                     `json:"add_payout_amount"`
	AssetClassID                     string                      `json:"asset_class_id"`
	AssetClassName                   string                      `json:"asset_class_name"`
	AssetSubClassID                  string                      `json:"asset_sub_class_id"`
	AssetSubClassName                string                      `json:"asset_sub_class_name"`
	AssetTypeID                      string                      `json:"asset_type_id"`
	AssetTypeName                    string                      `json:"asset_type_name"`
	ChannelID                        string                      `json:"channel_id"`
	ChannelName                      string                      `json:"channel_name"`
	CheckFormulaPIAfterTax           float64                     `json:"check_formula_pi_after_tax"`
	CIFNo                            string                      `json:"cif_no"`
	CollectiveOrderID                string                      `json:"collective_order_id"`
	CustomerID                       string                      `json:"customer_id"`
	CustomerName                     string                      `json:"customer_name"`
	CustomerRiskProfile              string                      `json:"customer_risk_profile"`
	DebitAccountCcy                  string                      `json:"debit_account_ccy"`
	DebitAccountNo                   string                      `json:"debit_account_no"`
	DebitBankName                    string                      `json:"debit_bank_name"`
	DetailTransactionBondResp        DetailTransactionBondResp   `json:"detail_transaction_bond_resp"`
	DetailTransactionMFResp          DetailTransactionMFResp     `json:"detail_transaction_mf_resp"`
	DetailTransactionXC              []DetailTransactionXCOutput `json:"detail_transaction_xc"`
	FixingDate                       string                      `json:"fixing_date"`
	FixingTime                       string                      `json:"fixing_time"`
	LowerBarrier                     float64                     `json:"lower_barrier"`
	MaturityDate                     string                      `json:"maturity_date"`
	MinAccrInterest                  float64                     `json:"min_accr_interest"`
	MinAccrInterestAfterTax          float64                     `json:"min_accr_interest_after_tax"`
	NumberOfDays                     int                         `json:"number_of_days"`
	OrderAccruedInterest             float64                     `json:"order_accrued_interest"`
	OrderAmount                      float64                     `json:"order_amount"`
	OrderDate                        string                      `json:"order_date"`
	OrderDepositsNo                  string                      `json:"order_deposits_no"`
	OrderEffectiveID                 string                      `json:"order_effective_id"`
	OrderEffectiveName               string                      `json:"order_effective_name"`
	OrderEquivalentAmount            float64                     `json:"order_equivalent_amount"`
	OrderExpiry                      string                      `json:"order_expiry"`
	OrderID                          string                      `json:"order_id"`
	OrderNetAmount                   float64                     `json:"order_net_amount"`
	OrderNo                          string                      `json:"order_no"`
	OrderPayoutAmountAfterTax        float64                     `json:"order_payout_amount_after_tax"`
	OrderPriceCcy                    string                      `json:"order_price_ccy"`
	OrderStatusID                    string                      `json:"order_status_id"`
	OrderStyleID                     string                      `json:"order_style_id"`
	OrderStyleName                   string                      `json:"order_style_name"`
	OrderTaxOnAccrInterest           float64                     `json:"order_tax_on_accr_interest"`
	OrderTypeID                      string                      `json:"order_type_id"`
	OrderTypeName                    string                      `json:"order_type_name"`
	ParentOrderID                    int                         `json:"parent_order_id"`
	Pending                          PendingDetails              `json:"pending"`
	PendingID                        string                      `json:"pending_id"`
	ProductCcyID                     string                      `json:"product_ccy_id"`
	ProductCcyName                   string                      `json:"product_ccy_name"`
	ProductCountryID                 string                      `json:"product_country_id"`
	ProductID                        string                      `json:"product_id"`
	ProductName                      string                      `json:"product_name"`
	ProfitAmount                     float64                     `json:"profit_amount"`
	ReferenceNo                      string                      `json:"reference_no"`
	ReferralCode                     string                      `json:"referral_code"`
	Remarks                          string                      `json:"remarks"`
	SalesBranchArea                  string                      `json:"sales_branch_area"`
	SalesBranchCode                  string                      `json:"sales_branch_code"`
	SalesBranchName                  string                      `json:"sales_branch_name"`
	SalesCode                        string                      `json:"sales_code"`
	SalesName                        string                      `json:"sales_name"`
	SalesPersonID                    string                      `json:"sales_person_id"`
	SpotRate                         float64                     `json:"spot_rate"`
	StartObservation                 string                      `json:"start_observation"`
	SummitDealID                     string                      `json:"summit_deal_id"`
	TaxAddPayoutAmount               float64                     `json:"tax_add_payout_amount"`
	TaxOnMinAccrInterest             float64                     `json:"tax_on_min_accr_interest"`
	TotalBDIPaidToCounterpartyTrader float64                     `json:"total_bdi_paid_to_counterparty_trader"`
	TradeDate                        string                      `json:"trade_date"`
	UnderlyingProductCcyID           string                      `json:"underlying_product_ccy_id"`
	UnderlyingProductCcyName         string                      `json:"underlying_product_ccy_name"`
	UnderlyingProductID              string                      `json:"underlying_product_id"`
	UnderlyingProductName            string                      `json:"underlying_product_name"`
	UpperBarrier                     float64                     `json:"upper_barrier"`
	ValueDate                        string                      `json:"value_date"`
}

type DetailTransactionXCOutput struct {
	BankPriceTarget     float64 `json:"bank_price_target"`
	BankSpread          float64 `json:"bank_spread"`
	CreditAccountCcy    string  `json:"credit_account_ccy"`
	CreditAccountNo     string  `json:"credit_account_no"`
	CustomerPriceTarget float64 `json:"customer_price_target"`
	DebitAccountCcy     string  `json:"debit_account_ccy"`
	DebitAccountNo      string  `json:"debit_account_no"`
	EquivalentAmount    float64 `json:"equivalent_amount"`
	Leg                 int     `json:"leg"`
	OrderAmount         float64 `json:"order_amount"`
	OrderStatusID       string  `json:"order_status_id"`
	ReferenceRate       float64 `json:"reference_rate"`
	TransactionType     string  `json:"transaction_type"`
}

type DetailTransactionBondResp struct {
	ApprovedAt      string   `json:"approved_at"`
	BFC             BFCResp  `json:"bfc"`
	Buy             BuyResp  `json:"buy"`
	EntriedAt       string   `json:"entried_at"`
	OrderPlanID     string   `json:"order_plan_id"`
	OrderPlanName   string   `json:"order_plan_name"`
	OrderTypeID     string   `json:"order_type_id"`
	OrderTypeName   string   `json:"order_type_name"`
	PendingSettleAt string   `json:"pending_settle_at"`
	Sell            SellResp `json:"sell"`
	SettledAt       string   `json:"settled_at"`
	UnapproveAt     string   `json:"unapprove_at"`
	UnsettleAt      string   `json:"unsettle_at"`
	UnverifiedAt    string   `json:"unverified_at"`
	VerifiedAt      string   `json:"verified_at"`
}

type BFCResp struct {
	AccruedInterest  float64 `json:"accrued_interest"`
	DebitAccountNo   string  `json:"debit_account_no"`
	FaceValue        float64 `json:"face_value"`
	FeeAmount        float64 `json:"fee_amount"`
	InstDPAmount     float64 `json:"inst_dp_amount"`
	InstDPPercentage float64 `json:"inst_dp_percentage"`
	InstTenor        int     `json:"inst_tenor"`
	Price            float64 `json:"price"`
	PriceDate        string  `json:"price_date"`
	PrincipalAmount  float64 `json:"principal_amount"`
	SettlementAmount float64 `json:"settlement_amount"`
	SettlementDate   string  `json:"settlement_date"`
	TaxFeeAmount     float64 `json:"tax_fee_amount"`
	TaxPercentage    float64 `json:"tax_percentage"`
	YTM              float64 `json:"ytm"`
}

type BuyResp struct {
	AccruedInterest  float64 `json:"accrued_interest"`
	DebitAccountCcy  string  `json:"debit_account_ccy"`
	DebitAccountName string  `json:"debit_account_name"`
	DebitAccountNo   string  `json:"debit_account_no"`
	DebitBankName    string  `json:"debit_bank_name"`
	FaceValue        float64 `json:"face_value"`
	FeeAmount        float64 `json:"fee_amount"`
	Price            float64 `json:"price"`
	PriceDate        string  `json:"price_date"`
	PrincipalAmount  float64 `json:"principal_amount"`
	SettlementAmount float64 `json:"settlement_amount"`
	SettlementDate   string  `json:"settlement_date"`
	TaxAmount        float64 `json:"tax_amount"`
	TaxPercentage    float64 `json:"tax_percentage"`
	YTM              float64 `json:"ytm"`
}

type SellResp struct {
	AccruedInterest  float64 `json:"accrued_interest"`
	DebitAccountCcy  string  `json:"debit_account_ccy"`
	DebitAccountName string  `json:"debit_account_name"`
	DebitAccountNo   string  `json:"debit_account_no"`
	DebitBankName    string  `json:"debit_bank_name"`
	FaceValue        float64 `json:"face_value"`
	FeeAmount        float64 `json:"fee_amount"`
	Price            float64 `json:"price"`
	PriceDate        string  `json:"price_date"`
	PrincipalAmount  float64 `json:"principal_amount"`
	SettlementAmount float64 `json:"settlement_amount"`
	SettlementDate   string  `json:"settlement_date"`
	TaxAmount        float64 `json:"tax_amount"`
	TaxPercentage    float64 `json:"tax_percentage"`
	YTM              float64 `json:"ytm"`
}

type DetailTransactionMFResp struct {
	ApprovedAt      string           `json:"approved_at"`
	EntriedAt       string           `json:"entried_at"`
	Installment     InstallmentResp  `json:"installment"`
	OrderPlanID     string           `json:"order_plan_id"`
	OrderPlanName   string           `json:"order_plan_name"`
	OrderTypeID     string           `json:"order_type_id"`
	OrderTypeName   string           `json:"order_type_name"`
	PendingSettleAt string           `json:"pending_settle_at"`
	Redemption      RedemptionResp   `json:"redemption"`
	SettledAt       string           `json:"settled_at"`
	Subscription    SubscriptionResp `json:"subscription"`
	Switching       SwitchingResp    `json:"switching"`
	UnapproveAt     string           `json:"unapprove_at"`
	UnsettleAt      string           `json:"unsettle_at"`
	UnverifiedAt    string           `json:"unverified_at"`
	VerifiedAt      string           `json:"verified_at"`
}

type InstallmentResp struct {
	BreakDate             string  `json:"break_date"`
	Charges               float64 `json:"charges"`
	DebitAccountNo        string  `json:"debit_account_no"`
	EndDebitedDate        string  `json:"end_debited_date"`
	Frequently            int     `json:"frequently"`
	InvestmentAmount      float64 `json:"investment_amount"`
	OrderFeeAmount        float64 `json:"order_fee_amount"`
	OrderFeePercentage    float64 `json:"order_fee_percentage"`
	OrderOptionID         string  `json:"order_option_id"`
	OrderSettlementAmount float64 `json:"order_settlement_amount"`
	OrderTaxAmount        float64 `json:"order_tax_amount"`
	OrderTaxPercentage    float64 `json:"order_tax_percentage"`
	RegistrationDate      string  `json:"registration_date"`
	RegularDebitDate      int     `json:"regular_debit_date"`
	SIPType               string  `json:"sip_type"`
	StartDebitedDate      string  `json:"start_debited_date"`
	TotalInvestmentAmount float64 `json:"total_investment_amount"`
	TotalTenor            int     `json:"total_tenor"`
}

type RedemptionResp struct {
	Charges                   float64 `json:"charges"`
	CreditAccountCcy          string  `json:"credit_account_ccy"`
	CreditAccountName         string  `json:"credit_account_name"`
	CreditAccountNo           string  `json:"credit_account_no"`
	CreditBankName            string  `json:"credit_bank_name"`
	EstimatedRedemptionAmount float64 `json:"estimated_redemption_amount"`
	EstimatedSettlementAmount float64 `json:"estimated_settlement_amount"`
	IsRedeemAll               bool    `json:"is_redeem_all"`
	OrderFeeAmount            float64 `json:"order_fee_amount"`
	OrderFeeOption            string  `json:"order_fee_option"`
	OrderFeeOptionName        string  `json:"order_fee_option_name"`
	OrderFeePercentage        float64 `json:"order_fee_percentage"`
	OrderSettlementDate       string  `json:"order_settlement_date"`
	OrderTaxAmount            float64 `json:"order_tax_amount"`
	OrderTaxPercentage        float64 `json:"order_tax_percentage"`
	PriceDate                 string  `json:"price_date"`
	RedemptionModeID          string  `json:"redemption_mode_id"`
	UnitToRedeem              float64 `json:"unit_to_redeem"`
}

type SubscriptionResp struct {
	Charges               float64 `json:"charges"`
	DebitAccountCcy       string  `json:"debit_account_ccy"`
	DebitAccountName      string  `json:"debit_account_name"`
	DebitAccountNo        string  `json:"debit_account_no"`
	DebitBankName         string  `json:"debit_bank_name"`
	InvestmentAmount      float64 `json:"investment_amount"`
	OrderFeeAmount        float64 `json:"order_fee_amount"`
	OrderFeeConfig        string  `json:"order_fee_config"`
	OrderFeeOptionName    string  `json:"order_fee_option_name"`
	OrderFeePercentage    float64 `json:"order_fee_percentage"`
	OrderFeeTypeOption    string  `json:"order_fee_type_option"`
	OrderOptionID         string  `json:"order_option_id"`
	OrderOptionName       string  `json:"order_option_name"`
	OrderPrice            float64 `json:"order_price"`
	OrderPriceDate        string  `json:"order_price_date"`
	OrderQuantity         float64 `json:"order_quantity"`
	OrderSettlementAmount float64 `json:"order_settlement_amount"`
	OrderSettlementDate   string  `json:"order_settlement_date"`
	OrderTaxAmount        float64 `json:"order_tax_amount"`
	OrderTaxPercentage    float64 `json:"order_tax_percentage"`
	PriceDate             string  `json:"price_date"`
	ProductRefPrice       float64 `json:"product_ref_price"`
}

type SwitchingResp struct {
	Charges                   float64       `json:"charges"`
	DebitAccountCcy           string        `json:"debit_account_ccy"`
	DebitAccountName          string        `json:"debit_account_name"`
	DebitAccountNo            string        `json:"debit_account_no"`
	DebitBankName             string        `json:"debit_bank_name"`
	DetailPairing             DetailPairing `json:"detail_pairing"`
	EstimatedSettlementAmount float64       `json:"estimated_settlement_amount"`
	EstimatedSwitchAmount     float64       `json:"estimated_switch_amount"`
	IsSwitchAll               bool          `json:"is_switch_all"`
	OrderFeeAmount            float64       `json:"order_fee_amount"`
	OrderFeeOption            string        `json:"order_fee_option"`
	OrderFeeOptionName        string        `json:"order_fee_option_name"`
	OrderFeePercentage        float64       `json:"order_fee_percentage"`
	OrderTaxAmount            float64       `json:"order_tax_amount"`
	OrderTaxPercentage        float64       `json:"order_tax_percentage"`
	PriceDate                 string        `json:"price_date"`
	ProductRefPriceIn         float64       `json:"product_ref_price_in"`
	SettlementDate            string        `json:"settlement_date"`
	SwitchModeID              string        `json:"switch_mode_id"`
	SwitchModeName            string        `json:"switch_mode_name"`
	UnitToSwitch              float64       `json:"unit_to_switch"`
}

type DetailPairing struct {
	ProductCcyNamePair     string  `json:"product_ccy_name_pair"`
	ProductCountryIDPair   string  `json:"product_country_id_pair"`
	ProductIDSwitchingPair string  `json:"product_id_switching_pair"`
	ProductNamePair        string  `json:"product_name_pair"`
	ProductRefPriceOut     float64 `json:"product_ref_price_out"`
	TransactionSourceID    string  `json:"transaction_source_id"`
}

type PendingDetails struct {
	ActionType  string `json:"action_type"`
	ID          string `json:"id"`
	NewValue    []int  `json:"new_value"`
	ObjectID    string `json:"object_id"`
	ObjectName  string `json:"object_name"`
	PendingBy   string `json:"pending_by"`
	PendingHost string `json:"pending_host"`
	PendingTime string `json:"pending_time"`
	ReturnNotes string `json:"return_notes"`
	RowStatus   int    `json:"row_status"`
	TableName   string `json:"table_name"`
	TenantCode  string `json:"tenant_code"`
}
