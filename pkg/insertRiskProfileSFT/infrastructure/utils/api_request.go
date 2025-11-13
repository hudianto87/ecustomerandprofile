package utils

import (
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	"net/http"
)

// add header to request
func AddHeader(header http.Header, channelID string, ip string) {
	//header set
	header.Set("Accept", "application/json")
	header.Set("Content-Type", "application/json")
	header.Set("X-SSO-UserName", channelID)
	header.Set("X-SSO-TenantCode", infrastructureconfiguration.TenantCode)
	header.Set("X-REAL-IP", ip)

}
