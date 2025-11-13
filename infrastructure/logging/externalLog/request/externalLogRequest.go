package infrastructureexternallogrequest

import (
	applicationmodel "E-CustomerAndProfile-Service/application/model"
	"github.com/gofiber/fiber/v2"
	"time"
)

type ExternalLogInputRequest struct {
	Audit       applicationmodel.AuditInfo
	PayloadBody ExternalLogRequestBody
}

type ExternalLogRequestBody struct {
	TenantCode          string      `json:"tenant_code"`
	Direction           string      `json:"direction"`
	Channel             string      `json:"channel"`
	ServiceName         string      `json:"service_name"`
	ReferenceNo         *string     `json:"reference_no"`
	RequestData         interface{} `json:"request_data"`
	ResponseCode        int         `json:"response_code"`
	ResponseData        interface{} `json:"response_data"`
	ResponseDescription string      `json:"response_description"`
	Exception           *string     `json:"exception"`
	TimeIN              time.Time   `json:"time_in"`
	TimeOUT             time.Time   `json:"time_out"`
}

type HandleErrorExternalLog struct {
	Ctx           *fiber.Ctx
	Ip            string
	ErrMsg        string
	Channel       string
	UserName      string
	CorrelationID string
	TimeIn        time.Time
	ServiceName   string
	Req           interface{}
	StatusCode    int
	ReferenceNo   *string
}

type CreateLogData struct {
	Req          interface{}
	Response     interface{}
	ResponseCode int
	Channel      string
	ReferenceNo  *string
	TimeIn       time.Time
	TimeOut      time.Time
	ErrMsg       string
	ResponseDesc string
	ServiceName  string
}
