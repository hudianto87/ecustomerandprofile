package response

type EsBlogLogResponse struct {
	Data  interface{} `json:"data"`
	Error string      `json:"error"`
}
