package applicationresponse

type BaseListResponse[T any] struct {
	List       []T    `json:"list"`
	TotalItems int    `json:"total_items"`
	TotalPages int    `json:"total_pages"`
	Page       int    `json:"page"`
	PageSize   int    `json:"page_size"`
	Start      string `json:"start"`
	Finish     string `json:"finish"`
	Duration   string `json:"duration"`
}
