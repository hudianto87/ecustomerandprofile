package customerrequest

type CoreBankRequest struct {
	CIF        string `json:"cif"`
	TenantCode string `json:"tenant_code"`
}
