package externalresponse

import "time"

type GetProductByIdOutput struct {
	ID                string               `json:"id"`
	DataStatus        string               `json:"data_status"`
	Code              string               `json:"code"`
	FullName          string               `json:"full_name"`
	ShortName         string               `json:"short_name"`
	TypeID            string               `json:"type_id"`
	TypeName          string               `json:"type_name"`
	AssetClassID      string               `json:"asset_class_id"`
	AssetClassName    string               `json:"asset_class_name"`
	RiskCategoryID    string               `json:"risk_category_id"`
	RiskCategoryName  string               `json:"risk_category_name"`
	SubAssetClassID   string               `json:"sub_asset_class_id"`
	SubAssetClassName string               `json:"sub_asset_class_name"`
	CountryID         string               `json:"country_id"`
	CountryName       string               `json:"country_name"`
	RegionGroupID     *string              `json:"region_group_id"`
	RegionGroupName   *string              `json:"region_group_name"`
	CurrencyID        string               `json:"currency_id"`
	CurrencyName      string               `json:"currency_name"`
	UnderlyingID      string               `json:"underlying_id"`
	UnderlyingName    string               `json:"underlying_name"`
	URLReference      string               `json:"url_reference"`
	Status            string               `json:"status"`
	BankAccounts      []ProductBankAccount `json:"bank_accounts"`
	Installments      []Installment        `json:"installments"`
	Subscription      Subscription         `json:"subscription"`
	Redemption        Redemption           `json:"redemption"`
	Switching         Switching            `json:"switching"`
	MutualFund        MutualFund           `json:"mutual_fund"`
	Bond              Bond                 `json:"bond"`
}

type ProductBankAccount struct {
	Index           int    `json:"index"`
	ID              string `json:"id"`
	ProductID       string `json:"product_id"`
	BankID          string `json:"bank_id"`
	Bank            string `json:"bank"`
	BankBranchID    string `json:"bank_branch_id"`
	BankBranch      string `json:"bank_branch"`
	AccountTypeID   string `json:"account_type_id"`
	AccountType     string `json:"account_type"`
	CategoryID      string `json:"category_id"`
	Category        string `json:"category"`
	BankAccountNo   string `json:"bank_account_no"`
	BankAccountName string `json:"bank_account_name"`
	CurrencyID      string `json:"currency_id"`
	Currency        string `json:"currency"`
	IsPriority      bool   `json:"is_priority"`
}

type InstallmentType struct {
	ID           string    `json:"id"`
	Code         string    `json:"code"`
	Name         string    `json:"name"`
	MaturityDate time.Time `json:"maturity_date"`
	Remarks      string    `json:"remarks"`
	Status       string    `json:"status"`
}

type FeeDetail struct {
	ID            string  `json:"id"`
	Tenor         int     `json:"tenor"`
	MinimumAmount float64 `json:"minimum_amount"`
	MaximumAmount float64 `json:"maximum_amount"`
	FeePercentage float64 `json:"fee_percentage"`
}

type InstallmentFee struct {
	ID      string      `json:"id"`
	FeeCode string      `json:"fee_code"`
	FeeName string      `json:"fee_name"`
	Status  string      `json:"status"`
	Remarks string      `json:"remarks"`
	Details []FeeDetail `json:"details"`
}

type Installment struct {
	ID                     string          `json:"id"`
	ProductID              string          `json:"product_id"`
	InstallmentTypeID      string          `json:"installment_type_id"`
	InstallmentType        InstallmentType `json:"installment_type"`
	ChannelID              string          `json:"channel_id"`
	ChannelName            string          `json:"channel_name"`
	InstallmentFeeID       string          `json:"installment_fee_id"`
	InstallmentFee         InstallmentFee  `json:"installment_fee"`
	MaxMonthlyDebitFailure int             `json:"max_monthly_debit_failure"`
	EffectiveStartDate     string          `json:"effective_start_date"`
	EffectiveEndDate       string          `json:"effective_end_date"`
	TierCodeID             string          `json:"tier_code_id"`
	TierCodeName           string          `json:"tier_code_name"`
	InstallmentFeeTypeID   string          `json:"installment_fee_type_id"`
	InstallmentFeeTypeName string          `json:"installment_fee_type_name"`
	IsActive               bool            `json:"is_active"`
	Remarks                string          `json:"remarks"`
}

type TransactionFeeDetail struct {
	ID            string  `json:"id"`
	SortOrder     int     `json:"sort_order"`
	FeePercentage float64 `json:"fee_percentage"`
	MinimumAmount float64 `json:"minimum_amount"`
	MaximumAmount float64 `json:"maximum_amount"`
	MinimumAge    int     `json:"minimum_age"`
	MaximumAge    int     `json:"maximum_age"`
	AgeType       string  `json:"age_type"`
	Status        string  `json:"status"`
}

type TransactionFee struct {
	ID       string                 `json:"id"`
	FeeCode  string                 `json:"fee_code"`
	FeeName  string                 `json:"fee_name"`
	Category string                 `json:"category"`
	Status   string                 `json:"status"`
	Remarks  string                 `json:"remarks"`
	Details  []TransactionFeeDetail `json:"Details"`
}

type TransactionFeeInfo struct {
	ID                   string         `json:"id"`
	ProductID            string         `json:"product_id"`
	CategoryID           string         `json:"category_id"`
	FeeID                string         `json:"fee_id"`
	FeeName              string         `json:"fee_name"`
	ChannelID            []string       `json:"channel_id"`
	ChannelName          []string       `json:"channel_name"`
	TierCodeID           string         `json:"tier_code_id"`
	TierCode             string         `json:"tier_code"`
	TransactionFeeTypeID []string       `json:"transaction_fee_type_id"`
	TransactionFeeType   []string       `json:"transaction_fee_type"`
	TransactionFeeID     string         `json:"transaction_fee_id"`
	TransactionFee       TransactionFee `json:"transaction_fee"`
	EffectiveBeginDate   string         `json:"effective_begin_date"`
	EffectiveEndDate     string         `json:"effective_end_date"`
	IsRetail             bool           `json:"is_retail"`
	IsPrivate            bool           `json:"is_private"`
}

type Subscription struct {
	ProductID           string               `json:"product_id"`
	InitialBuyAmount    float64              `json:"initial_buy_amount"`
	MaxInitialBuyAmount float64              `json:"max_initial_buy_amount"`
	SubMinNewAmount     float64              `json:"sub_min_new_amount"`
	TopupMinAmount      float64              `json:"topup_min_amount"`
	SubFeeMin           float64              `json:"sub_fee_min"`
	SubMaxNewAmount     float64              `json:"sub_max_new_amount"`
	TopupMaxAmount      float64              `json:"topup_max_amount"`
	SubFeeMax           float64              `json:"sub_fee_max"`
	SubMinAmount        float64              `json:"sub_min_amount"`
	SubMaxAmount        float64              `json:"sub_max_amount"`
	HoldingMax          float64              `json:"holding_max"`
	SubSettlement       float64              `json:"sub_settlement"`
	TransactionFees     []TransactionFeeInfo `json:"transaction_fees"`
}

type Bond struct {
	ID                    string               `json:"id"`
	ProductID             string               `json:"product_id"`
	AmountPrecision       float64              `json:"amount_precision"`
	RoundMethodAmountID   string               `json:"round_method_amount_id"`
	RoundMethodAmount     string               `json:"round_method_amount"`
	CouponRatePrecision   float64              `json:"coupon_rate_precision"`
	CreditRatingID        string               `json:"credit_rating_id"`
	CreditRating          string               `json:"credit_rating"`
	RoundMethodUnitID     string               `json:"round_method_unit_id"`
	RoundMethodUnit       string               `json:"round_method_unit"`
	ISINCode              string               `json:"isin_code"`
	MultipleOf            float64              `json:"multiple_of"`
	IsGov                 bool                 `json:"is_gov"`
	IsAllowTaxAmnesty     bool                 `json:"is_allow_tax_amnesty"`
	LaunchDate            time.Time            `json:"launch_date"`
	MaturityDate          time.Time            `json:"maturity_date"`
	CouponTypeID          string               `json:"coupon_type_id"`
	CouponType            string               `json:"coupon_type"`
	DistMethodID          string               `json:"dist_method_id"`
	DistMethod            string               `json:"dist_method"`
	IssuerID              string               `json:"issuer_id"`
	IssuerName            string               `json:"issuer_name"`
	SeriProduct           string               `json:"seri_product"`
	TreasurySystemCode    string               `json:"treasury_system_code"`
	CentralDepositoryCode string               `json:"central_depository_code"`
	CustodianCode         string               `json:"custodian_code"`
	BondTypeID            string               `json:"bond_type_id"`
	BondType              string               `json:"bond_type"`
	IsSyariah             bool                 `json:"is_syariah"`
	BuyCOT                time.Time            `json:"buy_cot"`
	SellCOT               time.Time            `json:"sell_cot"`
	IPOCOT                time.Time            `json:"ipo_cot"`
	BatchOrder            time.Time            `json:"batch_order"`
	CouponIntDaysID       string               `json:"coupon_intdays_id"`
	DayCountConvention    string               `json:"day_count_convention"`
	Basis                 string               `json:"basis"`
	CouponFrequencyID     string               `json:"coupon_frequency_id"`
	CouponFrequency       string               `json:"coupon_frequency"`
	Frequency             string               `json:"frequency"`
	IsAllowBuy            bool                 `json:"is_allow_buy"`
	IsAllowSell           bool                 `json:"is_allow_sell"`
	IsAllowBFC            bool                 `json:"is_allow_bfc"`
	IsAllowIPO            bool                 `json:"is_allow_ipo"`
	IsAllowBackDated      bool                 `json:"is_allow_back_dated"`
	IPOOfferingBegin      time.Time            `json:"ipo_offering_begin"`
	IPOOfferingEnd        time.Time            `json:"ipo_offering_end"`
	IPOAllotmentDate      time.Time            `json:"ipo_allotment_date"`
	IPOMinAmount          float64              `json:"ipo_min_amount"`
	IPOMaxAmount          float64              `json:"ipo_max_amount"`
	BuyMinAmount          float64              `json:"buy_min_amount"`
	BuyMaxAmount          float64              `json:"buy_max_amount"`
	SellMinUnit           float64              `json:"sell_min_unit"`
	BuySettleDaysID       string               `json:"buy_settle_days_id"`
	BuySettlePeriod       string               `json:"buy_settle_period"`
	BuySettleDays         string               `json:"buy_settle_days"`
	SellSettleDaysID      string               `json:"sell_settle_days_id"`
	SellSettlePeriod      string               `json:"sell_settle_period"`
	SellSettleDays        string               `json:"sell_settle_days"`
	BFCSettledDaysID      interface{}          `json:"bfc_settled_days_id"`
	BFCSettledPeriod      interface{}          `json:"bfc_settled_period"`
	BFCSettledDays        interface{}          `json:"bfc_settled_days"`
	BFCPinaltyAmount      float64              `json:"bfc_pinalty_amount"`
	ExternalCode2         string               `json:"external_code2"`
	Quota                 float64              `json:"quota"`
	ProviderID            string               `json:"provider_id"`
	Provider              string               `json:"provider"`
	KSEICode              string               `json:"ksei_code"`
	BondSells             []interface{}        `json:"bond_sells"`
	BondSpreads           []BondSpread         `json:"bond_spreads"`
	BondBFCFees           []interface{}        `json:"bond_bfc_fees"`
	BondOtherSettings     []BondOtherSetting   `json:"bond_other_settings"`
	BondTransactionFees   []BondTransactionFee `json:"bond_transaction_fees"`
	BondAssetTransferFees []interface{}        `json:"bond_asset_transfer_fees"`
}

type BondSpread struct {
	Index          int      `json:"index"`
	ID             string   `json:"id"`
	BondID         string   `json:"bond_id"`
	ChannelID      []string `json:"channel_id"`
	Channel        []string `json:"channel"`
	BankBuySpread  float64  `json:"bank_buy_spread"`
	BankSellSpread float64  `json:"bank_sell_spread"`
	Type           string   `json:"type"`
	TenorID        []string `json:"tenor_id"`
	Tenor          []string `json:"tenor"`
	SegmentID      []string `json:"segment_id"`
	Segment        []string `json:"segment"`
}

type BondOtherSetting struct {
	Index     float64  `json:"index"`
	ID        string   `json:"id"`
	BondID    string   `json:"bond_id"`
	ChannelID []string `json:"channel_id"`
	Channel   []string `json:"channel"`
	BuyMax    int      `json:"buy_max"`
	BuyMin    int      `json:"buy_min"`
	SellMin   int      `json:"sell_min"`
	Multiple  int      `json:"multiple"`
}

type BondTransactionFee struct {
	Index       int      `json:"index"`
	ID          string   `json:"id"`
	BondID      string   `json:"bond_id"`
	ChannelID   []string `json:"channel_id"`
	Channel     []string `json:"channel"`
	BankBuyFee  float32  `json:"bank_buy_fee"`
	BankSellFee float32  `json:"bank_sell_fee"`
	SegmentID   []string `json:"segment_id"`
	Segment     []string `json:"segment"`
	TierCodeID  []string `json:"tier_code_id"`
	TierCode    []string `json:"tier_code"`
	Type        string   `json:"type"`
	TenorID     []string `json:"tenor_id"`
	Tenor       []string `json:"tenor"`
}

type Redemption struct {
	ProductID                string               `json:"product_id"`
	RedMinMode               string               `json:"red_min_mode"`
	RedMinModeID             string               `json:"red_min_mode_id"`
	RedUnitMin               float64              `json:"red_unit_min"`
	RedMinFee                float64              `json:"red_min_fee"`
	RedMinBalanceAfterUnit   float64              `json:"red_min_balance_after_unit"`
	RedFeeCalcMethodID       string               `json:"red_fee_calc_method_id"`
	RedFeeCalcMethod         string               `json:"red_fee_calc_method"`
	RedMaxPerdayPercustomer  float64              `json:"red_max_perday_percustomer"`
	RedMaxFee                float64              `json:"red_max_fee"`
	RedMinBalanceAfterAmount float64              `json:"red_min_balance_after_amount"`
	RedSettlement            float64              `json:"red_settlement"`
	RedMaxTotalDaily         float64              `json:"red_max_total_daily"`
	RedFeePeriodeUnitID      string               `json:"red_fee_periode_unit_id"`
	RedFeePeriodeUnit        string               `json:"red_fee_periode_unit"`
	IsRedSettleToCore        bool                 `json:"is_red_settle_to_core"`
	RedMinBalanceAfter       float64              `json:"red_min_balance_after"`
	RedAmountMin             float64              `json:"red_amount_min"`
	TransactionFees          []TransactionFeeInfo `json:"transaction_fees"`
}

type Switching struct {
	ProductID                   string               `json:"product_id"`
	SwtMinUnit                  float64              `json:"swt_min_unit"`
	SwtMinFee                   float64              `json:"swt_min_fee"`
	SwtMinBalanceAfter          float64              `json:"swt_min_balance_after"`
	SwtMinBalanceAfterOutUnit   float64              `json:"swt_min_balance_after_out_unit"`
	SwtMaxUnit                  float64              `json:"swt_max_unit"`
	SwtMaxFee                   float64              `json:"swt_max_fee"`
	SwtMinAmount                float64              `json:"swt_min_amount"`
	SwtMinBalanceAfterOutAmount float64              `json:"swt_min_balance_after_out_amount"`
	SwtMinMode                  string               `json:"swt_min_mode"`
	SwtSettlementDays           float64              `json:"swt_settlement_days"`
	MaxSwitchIn                 float64              `json:"max_switch_in"`
	MaxSwitchOut                float64              `json:"max_switch_out"`
	MinSwitchIn                 float64              `json:"min_switch_in"`
	MinSwitchOut                float64              `json:"min_switch_out"`
	TransactionFees             []TransactionFeeInfo `json:"transaction_fees"`
}

type MutualFund struct {
	ID                       string    `json:"id"`
	ProductID                string    `json:"product_id"`
	IsSyariah                bool      `json:"is_syariah"`
	FundTypeID               string    `json:"fund_type_id"`
	FundType                 string    `json:"fund_type"`
	IsOffshore               bool      `json:"is_offshore"`
	LaunchDate               time.Time `json:"launch_date"`
	CustodianID              string    `json:"custodian_id"`
	Custodian                string    `json:"custodian"`
	MaturityDate             string    `json:"maturity_date"`
	InvestmentManagerID      string    `json:"investment_manager_id"`
	InvestmentManager        string    `json:"investment_manager"`
	ProductNature            string    `json:"product_nature"`
	SinvestFundCode          string    `json:"sinvest_fund_code"`
	ISINCode                 string    `json:"isin_code"`
	PortfolioCode            string    `json:"portfolio_code"`
	AmountPrecision          float64   `json:"amount_precision"`
	RoundMethodAmountID      string    `json:"round_method_amount_id"`
	RoundMethodAmount        string    `json:"round_method_amount"`
	NavPrecision             float64   `json:"nav_precision"`
	InitialNav               float64   `json:"initial_nav"`
	UnitPrecision            float64   `json:"unit_precision"`
	RoundMethodUnitID        string    `json:"round_method_unit_id"`
	RoundMethodUnit          string    `json:"round_method_unit"`
	DividendPrecision        float64   `json:"dividend_precision"`
	DividendTypeID           string    `json:"dividend_type_id"`
	DividendType             string    `json:"dividend_type"`
	CashDividendInvestment   string    `json:"cash_dividend_investment"`
	InitialUnitIssued        float64   `json:"initial_unit_issued"`
	MaxUnitIssued            float64   `json:"max_unit_issued"`
	MaxCustomer              float64   `json:"max_customer"`
	Yield                    float64   `json:"yield"`
	YieldPaymentPeriod       string    `json:"yield_payment_period"`
	ImbalHasil               float64   `json:"imbal_hasil"`
	ImbalHasilPeriodeID      string    `json:"imbal_hasil_periode_id"`
	NoOjkApproval            string    `json:"no_ojk_approval"`
	OjkApprovalDate          string    `json:"ojk_approval_date"`
	NoEffectiveStatement     string    `json:"no_effective_statement"`
	FundEffectiveDate        string    `json:"fund_effective_date"`
	PenyertaanBino           string    `json:"penyertaan_bino"`
	NoSuratEfektifPernyataan string    `json:"no_surat_efektif_pernyataan"`
	TaxNo                    string    `json:"tax_no"`
	TaxRegDate               string    `json:"tax_reg_date"`
	LiquidationDate          string    `json:"liquidation_date"`
	IsRegular                bool      `json:"is_regular"`
	IsPreferred              bool      `json:"is_preferred"`
	IsPrivate                bool      `json:"is_private"`
	IsSubscription           bool      `json:"is_subscription"`
	IsSwitching              bool      `json:"is_switching"`
	IsRedemption             bool      `json:"is_redemption"`
	IsTopUp                  bool      `json:"is_top_up"`
	CutOffTimeBuy            string    `json:"cut_off_time_buy"`
	CutOffTimeSell           string    `json:"cut_off_time_sell"`
	DayCountConventionID     string    `json:"day_count_convention_id"`
	OfferingBeginDate        string    `json:"offering_begin_date"`
	OfferingEndDate          string    `json:"offering_end_date"`
	SellSettlementDays       float64   `json:"sell_settlement_days"`
	ShariaStartDate          string    `json:"sharia_start_date"`
	ShariaExpiredDate        string    `json:"sharia_expired_date"`
	Underlying               string    `json:"underlying"`
	PricingSourceID          string    `json:"pricing_source_id"`
	InterestFrequency        string    `json:"interest_frequency"`
	ListingDate              string    `json:"listing_date"`
	EmitenStatus             string    `json:"emiten_status"`
	IsAffiliated             bool      `json:"is_affiliated"`
	IsInstallment            bool      `json:"is_installment"`
	ProductCategoryID        string    `json:"product_category_id"`
	Charges                  float64   `json:"charges"`
	Pph23                    bool      `json:"pph23"`
	IsUnitized               bool      `json:"is_unitized"`
	RelationCode             string    `json:"relation_code"`
	CutOffTimeSubscription   string    `json:"cut_off_time_subscription"`
	CutOffTimeRedemption     string    `json:"cut_off_time_redemption"`
	CutOffTimeSwitching      string    `json:"cut_off_time_switching"`
	CutOffTimeBatchOrder     string    `json:"cut_off_time_batch_order"`
	NavRedMethod             string    `json:"nav_red_method"`
	MinUnitValue             float64   `json:"min_unit_value"`
	FundMgrCode              string    `json:"fund_mgr_code"`
	GiCode                   string    `json:"gi_code"`
	ExternalCode1            string    `json:"external_code1"`
	ExternalCode2            string    `json:"external_code2"`
	MaxHoldAmount            float64   `json:"max_hold_amount"`
	MgtFeeCalcMethod         string    `json:"mgt_fee_calc_method"`
	MaxDaily                 float64   `json:"max_daily"`
	CloseAccountDay          int       `json:"close_account_day"`
	InitAgentCd              string    `json:"init_agent_cd"`
	LimitUnitAfterSwitching  float64   `json:"limit_unit_after_switching"`
}
