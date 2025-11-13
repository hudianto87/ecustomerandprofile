package response

import (
	"time"

	"github.com/google/uuid"
)

type HttpRespose struct {
	CorrelationID string         `json:"correlationid"`
	Success       bool           `json:"success"`
	Error         string         `json:"error"`
	Tin           time.Time      `json:"tin"`
	Tout          time.Time      `json:"tout"`
	Data          map[string]any `json:"data"`
}

// default respose HTTP 200 OK with result success
func NewResponseWriter() *HttpRespose {
	return &HttpRespose{
		CorrelationID: uuid.New().String(),
		Success:       true,
		Tin:           time.Now(),
		Tout:          time.Now(),
		Data:          map[string]any{}, //empty map
	}
}

func (h *HttpRespose) WriteError(errMessage string) *HttpRespose {
	h.Success = false
	h.Error = errMessage
	h.Data = nil

	return h
}

func (h *HttpRespose) WriteData(data map[string]any) *HttpRespose {
	h.Data = data
	return h
}

func (h *HttpRespose) WriteDataNew(data map[string]any, errMessage string) *HttpRespose {
	h.Error = errMessage
	h.Data = data
	return h
}
