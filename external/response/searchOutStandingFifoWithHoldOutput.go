package externalresponse

import applicationresponse "E-CustomerAndProfile-Service/application/response"

type SearchOutStandingFifoWithHoldOutput struct {
	applicationresponse.BaseListResponse[OutStandingFifo]
}

type OutStandingFifo struct {
	OutstandingFifoId   string   `json:"outstanding_fifo_id"`
	CustomerId          string   `json:"customer_id"`
	PortfolioId         string   `json:"portfolio_id"`
	PortfolioAccountId  string   `json:"portfolio_account_id"`
	PfAccountNo         string   `json:"pf_account_no"`
	PfAccountType       string   `json:"pf_account_type"`
	ProductId           string   `json:"product_id"`
	OutstandingDate     string   `json:"outstanding_date"`
	OrigOutstandingDate string   `json:"orig_outstanding_date"`
	BuyTransactionId    string   `json:"buy_transaction_id"`
	BuyDealDate         string   `json:"buy_deal_date"`
	BuyUnit             int      `json:"buy_unit"`
	BuyPrice            float64  `json:"buy_price"`
	BuyRate             float64  `json:"buy_rate"`
	BuyCostPrice        float64  `json:"buy_cost_price"`
	SellTransactionId   string   `json:"sell_transaction_id"`
	SellDealDate        *string  `json:"sell_deal_date"`
	SellSettleDate      *string  `json:"sell_settle_date"`
	SellUnit            *int     `json:"sell_unit"`
	SellPrice           *float64 `json:"sell_price"`
	HoldUnit            int      `json:"hold_unit"`
	AvailableUnit       int      `json:"available_unit"`
	IsActive            bool     `json:"is_active"`
	TenantCode          string   `json:"tenant_code"`
	SysCreatedBy        string   `json:"sys_created_by"`
	SysCreatedTime      string   `json:"sys_created_time"`
	SysCreatedHost      string   `json:"sys_created_host"`
	SysModifiedBy       *string  `json:"sys_modified_by"`
	SysModifiedTime     *string  `json:"sys_modified_time"`
	SysModifiedHost     *string  `json:"sys_modified_host"`
}
