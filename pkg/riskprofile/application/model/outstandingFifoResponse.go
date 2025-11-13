package riskprofilemodel

type FifoReturn struct {
	List       []FifoData `json:"list"`
	TotalItems int        `json:"total_items"`
	TotalPages int        `json:"total_pages"`
	Page       int        `json:"page"`
	PageSize   int64      `json:"page_size"`
	Start      string     `json:"start"`
	Finish     string     `json:"finish"`
	Duration   string     `json:"duration"`
}

type FifoData struct {
	OutstandingFifoId   string   `json:"outstanding_fifo_id"`
	PortfolioAccountId  string   `json:"portfolio_account_id"`
	ProductId           string   `json:"product_id"`
	OutstandingDate     string   `json:"outstanding_date"`
	OrigOutstandingDate string   `json:"orig_outstanding_date"`
	BuyTransactionId    string   `json:"buy_transaction_id"`
	BuyDealDate         string   `json:"buy_deal_date"`
	BuyUnit             float64  `json:"buy_unit"`
	BuyPrice            float64  `json:"buy_price"`
	BuyRate             *float64 `json:"buy_rate"`
	BuyCostPrice        float64  `json:"buy_cost_price"`
	SellTransactionId   *string  `json:"sell_transaction_id"`
	SellDealDate        *string  `json:"sell_deal_date"`
	SellSettleDate      *string  `json:"sell_settle_date"`
	SellUnit            *float64 `json:"sell_unit"`
	SellPrice           *float64 `json:"sell_price"`
	IsActive            bool     `json:"is_active"`
	TenantCode          string   `json:"tenant_code"`
	SysCreatedBy        string   `json:"sys_created_by"`
	SysCreatedTime      string   `json:"sys_created_time"`
	SysCreatedHost      string   `json:"sys_created_host"`
	SysModifiedBy       *string  `json:"sys_modified_by"`
	SysModifiedTime     *string  `json:"sys_modified_time"`
	SysModifiedHost     *string  `json:"sys_modified_host"`
}
