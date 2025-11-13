package customerrequest

type SalesInfo struct {
	ID            string `json:"id"`
	SalesID       string `json:"sales_id" `
	EffectiveDate string `json:"effective_date"`
	AgentName     string `json:"agent_name"`
}
