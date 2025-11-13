package corerepository

type OperationInfo struct {
	TenantCode         string
	OperationUserName  string
	OperationDate      int64
	OperationRealIp    string
	CompletionUserName string
	CompletionDate     int64
	CompletionRealIp   string
	OperationType      string
}
