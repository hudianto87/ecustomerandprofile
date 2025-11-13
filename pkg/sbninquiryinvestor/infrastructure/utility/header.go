package sbninquiryinvestoreutility

import (
	applicationmodel "E-CustomerAndProfile-Service/application/model"
	"net/http"
)

func BindMandatoryHeader(req *http.Request, info applicationmodel.AuditInfo) {
	req.Header.Add("X-Sso-Tenantcode", info.TenantCode)
	req.Header.Add("X-Sso-Username", info.UserName)
	req.Header.Add("X-Real-Ip", info.RealIp)
}
