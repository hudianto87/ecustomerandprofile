package response

type InsertRiskProfileResponse struct {
	Error string      `json:"error"`
	Data  interface{} `json:"data"`
}
