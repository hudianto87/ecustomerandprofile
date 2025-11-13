package riskprofileresponse

type ResponseNonSFT struct {
	ResponseBase         `json:",inline"`
	SIDRequestedStatus   bool   `json:"SIDRequestedStatus"`
	SIDRequestStatusMF   string `json:"SIDRequestStatusMF"`
	SIDRequestStatusCORP string `json:"SIDRequestStatusCORP"`
	SIDRequestStatusGOV  string `json:"SIDRequestStatusGOV"`
	SIDResponseMF        string `json:"SIDResponseMF"`
	SIDResponseCORP      string `json:"SIDResponseCORP"`
	SIDResponseGOV       string `json:"SIDResponseGOV"`
	IsInvestmentAckMF    bool   `json:"IsInvestmentAckMF"`
	IsInvestmentAckCorp  bool   `json:"IsInvestmentAckCorp"`
}
