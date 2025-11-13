package v2inquirycustomerbankaccountapplicationmodel

type RegisterAccountOutput struct {
	IsOK         bool        `json:"isOk"`
	Message      string      `json:"message"`
	ResponseCode string      `json:"responseCode"`
	ResponseTime string      `json:"responseTime"`
	ResponseData interface{} `json:"responseData"`
}
