package applicationmodel

type AuditInfo struct {
	CorrelationID string
	TraceID       string
	SpanID        string
	UserName      string
	TenantCode    string
	RealIp        string
	BranchName    BranchInfo
	RoleName      string
	TokenId       string
	OriginURL     string
}

type BranchInfo struct {
	Bc string `json:"bc"`
	Bn string `json:"bn"`
	Lv string `json:"lv"`
}
