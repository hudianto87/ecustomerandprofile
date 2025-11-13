package customerresponse

import "time"

type FindCIFInfoResult struct {
	Success bool      `json:"success"`
	Error   string    `json:"error"`
	Tin     time.Time `json:"tin"`
	Tout    time.Time `json:"tout"`
	Data    CIFInfo   `json:"data"`
}
