package riskprofilerequest

type RiskProfileRequest struct {
	ChannelID           string `json:"ChannelID" validate:"required"`
	CIF                 string `json:"CIF" validate:"required"`
	SIDRequested        string `json:"SIDRequested" validate:"omitempty"`
	IsInvestmentAckMF   bool   `json:"IsInvestmentAckMF"`
	IsInvestmentAckCORP bool   `json:"IsInvestmentAckCORP"`
}
