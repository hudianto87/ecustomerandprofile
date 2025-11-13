package externalresponse

type CalculateScoreOutput struct {
	RiskProfile string `json:"risk_profile"`
	TotalScore  int    `json:"total_score"`
}
