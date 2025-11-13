package response

type InsertCustomerResponse struct {
	Error string      `json:"error"`
	Data  interface{} `json:"data"`
}
