package response

type MarketingResponse struct {
	Error string      `json:"error"`
	Data  interface{} `json:"data"`
}
