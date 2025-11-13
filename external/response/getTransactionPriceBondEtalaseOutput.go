package externalresponse

import "time"

type GetTransactionPriceBondEtalaseOutput struct {
	List       []Etalase `json:"list"`
	TotalItems int       `json:"total_items"`
	TotalPages int       `json:"total_pages"`
	Page       int       `json:"page"`
	PageSize   int       `json:"page_size"`
	Start      time.Time `json:"start"`
	Finish     time.Time `json:"finish"`
	Duration   string    `json:"duration"`
}

type Etalase struct {
	Index           int       `json:"index"`
	ID              string    `json:"id"`
	QuotaID         string    `json:"quota_id"`
	ProductID       string    `json:"product_id"`
	ProductName     string    `json:"product_name"`
	DataStatus      string    `json:"data_status"`
	Date            time.Time `json:"date"`
	MaturityDate    time.Time `json:"maturity_date"`
	Rating          string    `json:"rating"`
	CurrencyID      string    `json:"currency_id"`
	Channel         string    `json:"channel"`
	Segment         string    `json:"segment"`
	BankBuyQuota    int64     `json:"bank_buy_quota"`
	BankSellQuota   int64     `json:"bank_sell_quota"`
	BankBuyTrade    int       `json:"bank_buy_trade"`
	BankSellTrade   int       `json:"bank_sell_trade"`
	BankBuyBalance  int64     `json:"bank_buy_balance"`
	BankSellBalance int64     `json:"bank_sell_balance"`
	IsActive        bool      `json:"is_active"`
	SysCreatedTime  time.Time `json:"sys_created_time"`
	IsinCode        string    `json:"isin_code"`
	IsBfc           bool      `json:"is_bfc"`
	IssuerID        string    `json:"issuer_id"`
	IssuerName      string    `json:"issuer_name"`
	SeriProduct     string    `json:"seri_product"`
	BidYtm          float64   `json:"bid_ytm"`
	OfferYtm        float64   `json:"offer_ytm"`
	BidPrice        float64   `json:"bid_price"`
	OfferPrice      float64   `json:"offer_price"`
}
