package v2questionanswerinfrastructureutilities

import (
	v2questionanswerapplicationresponse "E-CustomerAndProfile-Service/pkg/questionanswer/application/response"
	v2questionanswercoreentities "E-CustomerAndProfile-Service/pkg/questionanswer/core/entities"
)

func ConvertToQuestionAnswer(e v2questionanswerapplicationresponse.QuestionAnswerResponse) v2questionanswercoreentities.QuestionGroupRead {
	questionGroupRead := v2questionanswercoreentities.QuestionGroupRead{}
	questionGroupRead.ID = e.ID
	questionGroupRead.GroupName = e.GroupName
	questionGroupRead.GroupCode = e.GroupCode
	questionGroupRead.InvestorType = e.InvestorType
	questionGroupRead.Remarks = e.Remarks
	questionGroupRead.IsActive = e.IsActive

	return questionGroupRead
}
