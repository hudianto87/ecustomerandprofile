package riskprofileresponse

type ResponseSFT struct {
	ResponseBase           `json:",inline"`
	CIMBSIDDiaspora        string `json:"CIMB_SIDDiaspora"`
	CIMBSIDRequestedStatus bool   `json:"CIMB_SIDRequestedStatus"`
	IsSIDMFBlocked         string `json:"IsSIDMFBlocked"`
	IsSIDGovBlocked        string `json:"IsSIDGovBlocked"`
	IsSIDCorpBlocked       string `json:"IsSIDCorpBlocked"`
	WaperdNo               string `json:"WaperdNo"`
	WaperdStartDate        string `json:"WaperdStartDate"`
	WaperdExpiredDate      string `json:"WaperdExpiredDate"`
	WPPENo                 string `json:"WPPENo"`
	WPPEStartDate          string `json:"WPPEStartDate"`
	WPPEExpiredDate        string `json:"WPPEExpiredDate"`

	//IsAML                  bool   `json:"IsAML"`
}
