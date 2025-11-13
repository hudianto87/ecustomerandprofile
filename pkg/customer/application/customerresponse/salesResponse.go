package customerresponse

type SalesResponse struct {
	Index          int    `json:"index"`
	ID             string `json:"id"`
	SalesID        string `json:"sales_id"`
	EffectiveDate  string `json:"effective_date"`
	AgentName      string `json:"agent_name"`
	NIK            string `json:"nik"`
	SalesCode      string `json:"sales_code"`
	LocationBranch string `json:"location_branch"`
	APERDBranch    string `json:"aperd_branch"`
}
