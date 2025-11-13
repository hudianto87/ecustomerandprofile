package riskprofileresponse

type ResponseBase struct {
	RefId                string `json:"RefId"`
	ClientDt             string `json:"ClientDt"`
	CustPermId           string `json:"CustPermId"`
	CIMBRiskCategoryCode string `json:"CIMB_RiskCategoryCode"`
	Name                 string `json:"Name"`
	CIMBRiskProfileExpDt string `json:"CIMB_RiskProfileExpDt"`
	CIMBSID              string `json:"CIMB_SID"`
	CIMBIFUA             string `json:"CIMB_IFUA"`
	CIMBSIDCorp          string `json:"CIMB_SIDCorp"`
	CIMBSIDGov           string `json:"CIMB_SIDGov"`
	CIMBSubRegistryExp   string `json:"CIMB_SubRegistryExp"`
}
