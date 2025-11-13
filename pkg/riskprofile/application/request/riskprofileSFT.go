package riskprofilerequest

type RiskProfileSFTRequest struct {
	ChannelID         string `json:"channelID" validate:"required"`
	CIF               string `json:"CIF" validate:"required"`
	ActionType        string `json:"ActionType" validate:"required"`
	IsRequestMF       bool   `json:"IsRequestMF"`
	IsRequestGov      bool   `json:"IsRequestGov"`
	IsRequestCorp     bool   `json:"IsRequestCorp"`
	IsRequestDiaspora bool   `json:"IsRequestDiaspora"`
	SalesCode         string `json:"SalesCode" validate:"required"`
}
