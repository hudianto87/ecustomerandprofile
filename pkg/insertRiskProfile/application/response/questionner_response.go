package response

type GetAnswerResponse struct {
	Error string      `json:"error"`
	Data  interface{} `json:"data"`
}
