package customerresponse

type CustomerRiskProfileResponse struct {
	ID                 string `json:"id"`
	SysCreatedTime     string `json:"sys_created_time"`
	SysLastApproveTime string `json:"sys_last_approve_time"`
	CustomerRiskProfileResponseCore
	Questionary []QuestionAnswerResponse `json:"questionary,omitempty"`
}
