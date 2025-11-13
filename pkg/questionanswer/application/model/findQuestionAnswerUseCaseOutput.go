package v2questionanswerapplicationmodel

import v2questionanswercoreentities "E-CustomerAndProfile-Service/pkg/questionanswer/core/entities"

type FindQuestionAnswerUseCaseOutput struct {
	ID            int64
	GroupName     string
	GroupCode     string
	IsActive      bool
	DataStatus    string
	InvestorType  string
	Remarks       string
	Questionnaire []v2questionanswercoreentities.QuestionAnswer
}
