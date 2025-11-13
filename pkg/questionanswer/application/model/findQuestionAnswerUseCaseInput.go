package v2questionanswerapplicationmodel

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type FindQuestionAnswerUseCaseInput struct {
	AuditInfo applicationmodel.AuditInfo
	ID        int64
}
