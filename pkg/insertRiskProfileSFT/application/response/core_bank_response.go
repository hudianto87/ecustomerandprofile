package response

type CoreBankResponse struct {
	Error string      `json:"error"`
	Data  interface{} `json:"data"`
}
