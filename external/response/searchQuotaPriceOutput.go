package externalresponse

type SearchQuotaPriceOutput struct {
	List       []QuotaPrice `json:"list"`
	TotalItems int          `json:"total_items"`
	TotalPages int          `json:"total_pages"`
	Page       int          `json:"page"`
	PageSize   int          `json:"page_size"`
	Start      string       `json:"start"`
	Finish     string       `json:"finish"`
	Duration   string       `json:"duration"`
}

type QuotaPrice struct {
	Index                int     `json:"index"`
	ID                   string  `json:"id"`
	ProductID            string  `json:"product_id"`
	ProductName          string  `json:"product_name"`
	DataStatus           string  `json:"data_status"`
	Date                 string  `json:"date"`
	MaturityDate         string  `json:"maturity_date"`
	Rating               string  `json:"rating"`
	Currency             string  `json:"currency"`
	Channel              string  `json:"channel"`
	Segment              string  `json:"segment"`
	BankBuyQuota         int64   `json:"bank_buy_quota"`
	BankSellQuota        int64   `json:"bank_sell_quota"`
	BankBuyPrice         float64 `json:"bank_buy_price"`
	BankSellPrice        float64 `json:"bank_sell_price"`
	BankBuyTrade         int     `json:"bank_buy_trade"`
	BankSellTrade        int     `json:"bank_sell_trade"`
	BankBuyBalance       int64   `json:"bank_buy_balance"`
	BankSellBalance      int64   `json:"bank_sell_balance"`
	BuyYield             float64 `json:"buy_yield"`
	SellYield            float64 `json:"sell_yield"`
	IsActive             bool    `json:"is_active"`
	IsFreeze             bool    `json:"is_freeze"`
	SysCreatedBy         string  `json:"sys_created_by"`
	SysCreatedTime       int64   `json:"sys_created_time"`
	SysCreatedHost       string  `json:"sys_created_host"`
	SysLastApprovalNotes string  `json:"sys_last_approval_notes"`
	SysLastPendingBy     string  `json:"sys_last_pending_by"`
	SysLastPendingTime   int64   `json:"sys_last_pending_time"`
	SysLastPendingHost   string  `json:"sys_last_pending_host"`
	SysLastApprovedBy    string  `json:"sys_last_approved_by"`
	SysLastApproveTime   int64   `json:"sys_last_approve_time"`
	SysLastApproveHost   string  `json:"sys_last_approve_host"`
	Remarks              string  `json:"remarks"`
	IsinCode             string  `json:"isin_code"`
	MurexLabel           string  `json:"murex_label"`
	BondTypeID           string  `json:"bond_type_id"`
}
