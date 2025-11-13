package riskprofilemodel

type CustomerSIDFailedResponse struct {
	List       []CustomerSIDFailedData `json:"list"`
	TotalItems int                     `json:"total_items"`
	TotalPages int                     `json:"total_pages"`
	Page       int                     `json:"page"`
	PageSize   int                     `json:"page_size"`
	Start      string                  `json:"start"`
	Finish     string                  `json:"finish"`
	Duration   string                  `json:"duration"`
}

type CustomerSIDFailedData struct {
	Index            int    `json:"index"`
	Id               string `json:"id"`
	InvestorType     string `json:"investor_type"`
	TenantCode       string `json:"tenant_code"`
	DataStatus       string `json:"data_status"`
	CustomerId       string `json:"customer_id"`
	Cif              string `json:"cif"`
	Name             string `json:"name"`
	DateOfBirth      string `json:"date_of_birth"`
	IdNumber         string `json:"id_number"`
	Npwp             string `json:"npwp"`
	OpDate           string `json:"op_date"`
	Type             string `json:"type"`
	RequestType      string `json:"request_type"`
	FailDescription  string `json:"fail_description"`
	GenerateStatus   bool   `json:"generate_status"`
	GenerateTime     string `json:"generate_time"`
	Channel          string `json:"channel"`
	UploadUser       string `json:"upload_user"`
	UploadTime       string `json:"upload_time"`
	LastModifiedHost string `json:"last_modified_host"`
	LastModifiedDate string `json:"last_modified_date"`
	LastModifiedTime string `json:"last_modified_time"`
	LastModifiedName string `json:"last_modified_name"`
	SMSType          int    `json:"sms_type,omitempty"`
}
