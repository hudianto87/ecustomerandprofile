package response

type SearchCustomerByCIFResponse struct {
	Error string      `json:"error"`
	Data  interface{} `json:"data"`
}
