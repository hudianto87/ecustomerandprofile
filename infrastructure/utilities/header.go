package infrastructureutilities

import (
	applicationmodel "E-CustomerAndProfile-Service/application/model"
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	"net/http"
)

func AddToRequest(h *http.Request, info applicationmodel.AuditInfo) {
	h.Header.Set("Content-Type", "application/json")
	h.Header.Set("Accept", "application/json")
	h.Header.Set("X-SSO-UserName", info.UserName)
	h.Header.Set("X-SSO-TenantCode", infrastructureconfiguration.TenantCode)
	h.Header.Set("X-Real-IP", info.RealIp)
	h.Header.Set("X-Forwarded-For", info.RealIp)
}

func BindMandatoryHeader(req *http.Request, info applicationmodel.AuditInfo) {
	req.Header.Add("Content-Type", "application/json")

	req.Header.Add("X-SSO-Tenantcode", info.TenantCode)
	req.Header.Add("X-SSO-Username", info.UserName)
	req.Header.Add("X-Real-Ip", info.RealIp)
	req.Header.Add("X-SSO-Roles", "user") // TODO: move to env later
	req.Header.Add("X-SSO-TokenID", "123")
}
