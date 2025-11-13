package applicationusecase

import (
	applicationexception "E-CustomerAndProfile-Service/application/exception"
	applicationmodel "E-CustomerAndProfile-Service/application/model"
	applicationservice "E-CustomerAndProfile-Service/application/service"
	externalrequest "E-CustomerAndProfile-Service/external/request"
	externalusecase "E-CustomerAndProfile-Service/external/usecase"
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	customerrequest "E-CustomerAndProfile-Service/pkg/customer/application/customerrequest"
	customerresponse "E-CustomerAndProfile-Service/pkg/customer/application/customerresponse"
	customerrepository "E-CustomerAndProfile-Service/pkg/customer/infrastructure/customerrepository"
	customerutils "E-CustomerAndProfile-Service/pkg/customer/infrastructure/utils"
	requestCustomerRisk "E-CustomerAndProfile-Service/pkg/insertRiskProfile/application/request"
	applicationusecase "E-CustomerAndProfile-Service/pkg/insertRiskProfile/application/usecase"
	"E-CustomerAndProfile-Service/pkg/insertRiskProfile/infrastructure/repository"
	"E-CustomerAndProfile-Service/pkg/insertRiskProfile/infrastructure/utils"
	"E-CustomerAndProfile-Service/pkg/insertRiskProfileSFT/application/request"
	repositorysft "E-CustomerAndProfile-Service/pkg/insertRiskProfileSFT/infrastructure/repository"
	v2questionanswerinfrastructurerepository "E-CustomerAndProfile-Service/pkg/questionanswer/infrastructure/repository"

	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

type riskProfileUsecase struct {
	questionnerUsecase       repository.QuestionnerRepository
	questionAnswerRepository v2questionanswerinfrastructurerepository.QuestionAnswerRepository
	customerRepository       customerrepository.CustomerRepository
	calculateScore           *externalusecase.CalculateScoreUseCase
	logger                   applicationservice.ILogger
}

func NewInsertRiskProfileUsecase(
	questionAnswerRepository v2questionanswerinfrastructurerepository.QuestionAnswerRepository,
	customerRepository customerrepository.CustomerRepository,
	calculateScore *externalusecase.CalculateScoreUseCase,
	logger applicationservice.ILogger,
) repositorysft.InsertRiskProfileRepository {
	return &riskProfileUsecase{
		questionnerUsecase:       applicationusecase.NewQuestionnerUsecase(),
		questionAnswerRepository: questionAnswerRepository,
		customerRepository:       customerRepository,
		calculateScore:           calculateScore,
		logger:                   logger,
	}
}

func (s *riskProfileUsecase) InsertRiskProfile(ctx *fiber.Ctx, audit applicationmodel.AuditInfo, req request.InsertRiskProfileRequestSFT, salesID string, dataCustomer customerresponse.CustomerResponse, isCustomerExist bool, configKeyValue string) (result customerresponse.CustomerRiskProfileResponse, error error) {

	expiryConfigValue, _ := strconv.Atoi(configKeyValue)
	if expiryConfigValue == 0 {
		expiryConfigValue = 2
	}

	var (
		sourceRegistration    string
		requestInsertCustomer customerrequest.CreateCustomerInfo
	)

	if req.ChannelID == "GOMOB" {
		sourceRegistration = applicationmodel.SOURCE_REGISTRATION_GOMOB
	} else {
		sourceRegistration = applicationmodel.SOURCE_REGISTRATION_CLICKS
	}

	//insert customer
	var customerId string
	if len(req.RiskProfile.Questionnaire) > 0 {
		if isCustomerExist {
			inqAnswers, err := s.questionAnswerRepository.FetchAll(ctx.UserContext(), infrastructureconfiguration.TenantCode, req.ChannelID)
			if len(inqAnswers) == 0 || err != nil {
				return result, applicationexception.GetErrorMessage(applicationexception.CODE_0914, nil)
			}
			answerId := inqAnswers[0].ID
			inqAnswerByIds, err := s.questionAnswerRepository.FetchByID(ctx.UserContext(), infrastructureconfiguration.TenantCode, answerId)
			if err != nil {
				s.logger.Error("InsertRiskProfile", "sad", "questionAnswerRepository.FetchByID", "Error", err)
				return result, applicationexception.GetErrorMessage(applicationexception.CODE_0914, nil)
			}

			groupNameQuestionId := inqAnswerByIds.ID
			groupProfileId := inqAnswerByIds.GroupProfileId
			customerType := inqAnswerByIds.InvestorType
			questionary := inqAnswerByIds.Questionnaire
			customerId = dataCustomer.ID
			customerName := dataCustomer.FullName

			var score int
			var scoreToCalculate []int
			questionList := []requestCustomerRisk.QuestionnaireRiskProfileServiceRequest{}
			for _, qR := range questionary {
				for _, requesA := range req.RiskProfile.Questionnaire {
					if strings.ToUpper(requesA.Type) != "RISK" {
						continue
					}

					question := requestCustomerRisk.QuestionnaireRiskProfileServiceRequest{}
					if qR.SeqNo == int16(requesA.QuestionNo) {
						answerDetail := []requestCustomerRisk.QuestionnaireRiskProfileServiceDetailsRequest{}
						for _, qrDetail := range qR.Details {
							answerItem := requestCustomerRisk.QuestionnaireRiskProfileServiceDetailsRequest{}
							answerItem.Id = qrDetail.ID
							answerItem.Number = qrDetail.No
							answerItem.AnswerText = qrDetail.AnswerText
							answerItem.Value = int(qrDetail.Value)
							answerItem.Remarks = qrDetail.Remarks
							answerItem.Status = "Active"

							if mapAnswer(requesA.Answer) == qrDetail.No {
								scoreToCalculate = append(scoreToCalculate, qrDetail.Value)
								score += qrDetail.Value
								answerItem.Selected = true
							}

							answerDetail = append(answerDetail, answerItem)
						}

						question.QuestionText = qR.QuestionText
						question.QuestionTitle = qR.QuestionTitle
						question.CustomerType = customerType
						question.Remarks = qR.Remarks
						question.Details = answerDetail

						questionList = append(questionList, question)
					}
				}
			}

			out, err := s.calculateScore.Execute(ctx.UserContext(), externalrequest.CalculateScoreInput{
				AuditInfo: audit,
				Score:     scoreToCalculate,
			})

			if err != nil || out.Data == nil || strings.Contains(strings.ToLower(out.Data.RiskProfile), "not risk profile") {
				return result, applicationexception.GetErrorMessage(applicationexception.CODE_0914, nil)
			}

			inputRiskProfileService := requestCustomerRisk.InsertRiskProfileServiceRequest{
				CustomerID:          customerId,
				Name:                customerName,
				CIF:                 req.RiskProfile.Cif,
				Category:            customerType,
				Profile:             out.Data.RiskProfile,
				Status:              "Active",
				EffectiveDate:       time.Now(),
				ExpiryDate:          time.Now().AddDate(expiryConfigValue, 0, 0),
				GroupNameQuestionId: groupNameQuestionId,
				GroupNameProfileId:  groupProfileId,
				AgreedRiskProfile:   "",
				Questionary:         questionList,
				Score:               score,
			}

			result, err = s.customerRepository.InsertCustomerRiskAutoApprove(ctx, req.ChannelID, inputRiskProfileService)
			if err != nil {
				if strings.Contains(strings.ToLower(err.Error()), "reference invalid") {
					return result, applicationexception.GetErrorMessage(applicationexception.CODE_0985, map[string]string{"message": err.Error()})
				}
				return result, err
			}

			return result, nil
		} else {
			//inquiry data answer
			inqAnswers, err := s.questionAnswerRepository.FetchAll(ctx.UserContext(), infrastructureconfiguration.TenantCode, req.ChannelID)
			if len(inqAnswers) == 0 || err != nil {
				return result, applicationexception.GetErrorMessage(applicationexception.CODE_0914, nil)
			}
			answerId := inqAnswers[0].ID
			inqAnswerByIds, err := s.questionAnswerRepository.FetchByID(ctx.UserContext(), infrastructureconfiguration.TenantCode, answerId)
			if err != nil {
				s.logger.Error("InsertRiskProfile", "sad", "questionAnswerRepository.FetchByID", "Error", err)
				return result, applicationexception.GetErrorMessage(applicationexception.CODE_0914, nil)
			}

			for _, q := range req.RiskProfile.Questionnaire {
				switch utils.ToUpperCase(q.Type) {
				case "RISK":
					break
				case "KYCI":
					dataCustomer.Occupation.SourceIncomeID = getIncomeSource(q.Answer)
					break
				case "KYCO":
					dataCustomer.Occupation.ObjectiveID = getObjective(q.Answer)
					break
				case "KYCE":
					dataCustomer.LastEducation = mapEducation(q.Answer)
					break
				case "KYCP":
					found := false
					for i, _ := range requestInsertCustomer.Correspondences {
						if requestInsertCustomer.Correspondences[i].Primary {
							requestInsertCustomer.Correspondences[i].MobilePhone1 = strings.TrimSpace(q.Answer)
							found = true
						}
					}
					if !found {
						correspondence := customerrequest.CorrespondenceInfo{}
						correspondence.MobilePhone1 = strings.TrimSpace(q.Answer)
						correspondence.Primary = true
						requestInsertCustomer.Correspondences = append(requestInsertCustomer.Correspondences, correspondence)
					}
					break
				default:
					return result, fmt.Errorf("0980|Questionnaire Type is not valid")
				}
			}

			requestInsertCustomer = customerutils.ConvertCustomerResponseToCreateInfo(dataCustomer, salesID)
			requestInsertCustomer.SourceSystemID = infrastructureconfiguration.SourceSystemId
			requestInsertCustomer.CIF = req.RiskProfile.Cif
			if req.IsInvestmentAckMF {
				requestInsertCustomer.SIDRequestID = applicationmodel.SID_MF
			} else if req.IsRequestDiaspora {
				requestInsertCustomer.SIDRequestID = applicationmodel.SID_DIASPORA
			} else if req.IsInvestmentAckCORP {
				requestInsertCustomer.SIDRequestID = applicationmodel.SID_CORP
			} else if req.IsRequestGov {
				requestInsertCustomer.SIDRequestID = applicationmodel.SID_GOV
			}

			requestInsertCustomer.AriaEnabled = true
			requestInsertCustomer.MinimalInvestment = func() int {
				if req.IsInvestmentAckMF {
					return 1
				} else {
					return 0
				}
			}()
			requestInsertCustomer.MinimalTimePeriod = func() int {
				if req.IsInvestmentAckCORP {
					return 1
				} else {
					return 0
				}
			}()
			customerAccount := customerrequest.CustomerAccountInfo{}
			customerAccount.IsRequest = true
			if req.IsInvestmentAckMF {
				customerAccount.AccountTypeID = applicationmodel.SID_MF
				customerAccount.IsInvestmentAckMF = req.IsInvestmentAckMF
				customerAccount.SourceRegistrationMutualFund = sourceRegistration
				requestInsertCustomer.CustomerAccount = append(requestInsertCustomer.CustomerAccount, customerAccount)
			} else if req.IsRequestDiaspora {
				customerAccount.AccountTypeID = applicationmodel.SID_DIASPORA
				requestInsertCustomer.CustomerAccount = append(requestInsertCustomer.CustomerAccount, customerAccount)
			} else if req.IsInvestmentAckCORP {
				customerAccount.AccountTypeID = applicationmodel.SID_CORP
				customerAccount.IsInvestmentAckCorp = req.IsInvestmentAckCORP
				customerAccount.SourceRegistrationCorporate = sourceRegistration
				requestInsertCustomer.CustomerAccount = append(requestInsertCustomer.CustomerAccount, customerAccount)
			} else if req.IsRequestGov {
				customerAccount.AccountTypeID = applicationmodel.SID_GOV
				customerAccount.SourceRegistrationGovernment = sourceRegistration
				requestInsertCustomer.CustomerAccount = append(requestInsertCustomer.CustomerAccount, customerAccount)
			}

			respinsertCust, err := s.customerRepository.InsertCustomer(ctx, salesID, req.ChannelID, requestInsertCustomer)
			if err != nil {
				errMsg := strings.ToLower(err.Error())

				if strings.Contains(errMsg, "already exists") {
					customerId = dataCustomer.ID
				} else if strings.Contains(errMsg, "reference invalid") {
					return result, applicationexception.GetErrorMessage(applicationexception.CODE_0985, map[string]string{"message": err.Error()})
				} else {
					return result, err
				}
			} else {
				customerId = respinsertCust.ID
			}

			groupNameQuestionId := inqAnswerByIds.ID
			groupProfileId := inqAnswerByIds.GroupProfileId
			customerType := inqAnswerByIds.InvestorType
			questionary := inqAnswerByIds.Questionnaire
			customerName := dataCustomer.FullName

			// handle validation of empty name
			if isCustomerExist {
				customerName = dataCustomer.FullName
			} else {
				customerName = "Dummy Name"
			}

			var score int
			var scoreToCalculate []int
			questionList := []requestCustomerRisk.QuestionnaireRiskProfileServiceRequest{}
			for _, qR := range questionary {
				for _, requesA := range req.RiskProfile.Questionnaire {
					if strings.ToUpper(requesA.Type) != "RISK" {
						continue
					}

					question := requestCustomerRisk.QuestionnaireRiskProfileServiceRequest{}
					if qR.SeqNo == int16(requesA.QuestionNo) {
						answerDetail := []requestCustomerRisk.QuestionnaireRiskProfileServiceDetailsRequest{}
						for _, qrDetail := range qR.Details {
							answerItem := requestCustomerRisk.QuestionnaireRiskProfileServiceDetailsRequest{}
							answerItem.Id = qrDetail.ID
							answerItem.Number = qrDetail.No
							answerItem.AnswerText = qrDetail.AnswerText
							answerItem.Value = int(qrDetail.Value)
							answerItem.Remarks = qrDetail.Remarks
							answerItem.Status = "Active"

							if mapAnswer(requesA.Answer) == qrDetail.No {
								scoreToCalculate = append(scoreToCalculate, qrDetail.Value)
								score += qrDetail.Value
								answerItem.Selected = true
							}

							answerDetail = append(answerDetail, answerItem)
						}

						question.QuestionText = qR.QuestionText
						question.QuestionTitle = qR.QuestionTitle
						question.CustomerType = customerType
						question.Remarks = qR.Remarks
						question.Details = answerDetail

						questionList = append(questionList, question)
					}
				}
			}

			out, err := s.calculateScore.Execute(ctx.UserContext(), externalrequest.CalculateScoreInput{
				AuditInfo: audit,
				Score:     scoreToCalculate,
			})

			if err != nil || out.Data == nil || strings.Contains(strings.ToLower(out.Data.RiskProfile), "not risk profile") {
				return result, applicationexception.GetErrorMessage(applicationexception.CODE_0914, nil)
			}

			inputRiskProfileService := requestCustomerRisk.InsertRiskProfileServiceRequest{
				CustomerID:          customerId,
				Name:                customerName,
				CIF:                 req.RiskProfile.Cif,
				Category:            customerType,
				Profile:             out.Data.RiskProfile,
				Status:              "Active",
				EffectiveDate:       time.Now(),
				ExpiryDate:          time.Now().AddDate(expiryConfigValue, 0, 0),
				GroupNameQuestionId: groupNameQuestionId,
				GroupNameProfileId:  groupProfileId,
				AgreedRiskProfile:   "",
				Questionary:         questionList,
				Score:               score,
			}

			result, err = s.customerRepository.InsertCustomerRiskAutoApprove(ctx, req.ChannelID, inputRiskProfileService)
			if err != nil {
				if strings.Contains(strings.ToLower(err.Error()), "reference invalid") {
					return result, applicationexception.GetErrorMessage(applicationexception.CODE_0985, map[string]string{"message": err.Error()})
				}
				return result, err
			}

			return result, nil

		}

	} else if len(req.RiskProfile.Questionnaire) == 0 {

		//insert customer
		requestInsertCustomer = customerutils.ConvertCustomerResponseToCreateInfo(dataCustomer, salesID)
		requestInsertCustomer.SourceSystemID = infrastructureconfiguration.SourceSystemId
		requestInsertCustomer.CIF = req.RiskProfile.Cif
		if req.IsInvestmentAckMF {
			requestInsertCustomer.SIDRequestID = applicationmodel.SID_MF
		} else if req.IsRequestDiaspora {
			requestInsertCustomer.SIDRequestID = applicationmodel.SID_DIASPORA
		} else if req.IsInvestmentAckCORP {
			requestInsertCustomer.SIDRequestID = applicationmodel.SID_CORP
		} else if req.IsRequestGov {
			requestInsertCustomer.SIDRequestID = applicationmodel.SID_GOV
		}

		requestInsertCustomer.AriaEnabled = true
		requestInsertCustomer.MinimalInvestment = func() int {
			if req.IsInvestmentAckMF {
				return 1
			} else {
				return 0
			}
		}()
		requestInsertCustomer.MinimalTimePeriod = func() int {
			if req.IsInvestmentAckCORP {
				return 1
			} else {
				return 0
			}
		}()
		customerAccount := customerrequest.CustomerAccountInfo{}
		customerAccount.IsRequest = true

		if req.IsInvestmentAckMF {
			customerAccount.AccountTypeID = applicationmodel.SID_MF
			customerAccount.IsInvestmentAckMF = req.IsInvestmentAckMF
			customerAccount.SourceRegistrationMutualFund = sourceRegistration
			requestInsertCustomer.CustomerAccount = append(requestInsertCustomer.CustomerAccount, customerAccount)
		} else if req.IsRequestDiaspora {
			customerAccount.AccountTypeID = applicationmodel.SID_DIASPORA
			requestInsertCustomer.CustomerAccount = append(requestInsertCustomer.CustomerAccount, customerAccount)
		} else if req.IsInvestmentAckCORP {
			customerAccount.AccountTypeID = applicationmodel.SID_CORP
			customerAccount.IsInvestmentAckCorp = req.IsInvestmentAckCORP
			customerAccount.SourceRegistrationCorporate = sourceRegistration
			requestInsertCustomer.CustomerAccount = append(requestInsertCustomer.CustomerAccount, customerAccount)
		} else if req.IsRequestGov {
			customerAccount.AccountTypeID = applicationmodel.SID_GOV
			customerAccount.SourceRegistrationGovernment = sourceRegistration
			requestInsertCustomer.CustomerAccount = append(requestInsertCustomer.CustomerAccount, customerAccount)
		}

		respinsertCust, err := s.customerRepository.InsertCustomer(ctx, salesID, req.ChannelID, requestInsertCustomer)
		if err != nil {
			errMsg := strings.ToLower(err.Error())

			// if the customer is already exists, than update customer to request sid
			if strings.Contains(errMsg, "already exists") {
				result, err := s.UpdateRiskProfile(ctx, audit, req, salesID, dataCustomer, isCustomerExist, configKeyValue)
				if err != nil {
					return result, err
				}
			} else if strings.Contains(errMsg, "reference invalid") {
				return result, applicationexception.GetErrorMessage(applicationexception.CODE_0985, map[string]string{"message": err.Error()})
			} else {
				return result, err
			}
		} else {
			customerId = respinsertCust.ID
		}

		if dataCustomer.CustomerRiskProfile == nil {
			return result, applicationexception.GetErrorMessage(applicationexception.CODE_0914, nil)
		} else {
			result = *dataCustomer.CustomerRiskProfile
			result.RiskLevel, _ = strconv.Atoi(dataCustomer.CustomerRiskEchannel.RiskCategoryID)
			expiredDateStr := dataCustomer.CustomerRiskProfile.ExpiredDate.Format("2006-01-02")
			now := time.Now()
			nowString := now.Format("2006-01-02")
			if expiredDateStr < nowString {
				return result, applicationexception.GetErrorMessage(applicationexception.CODE_0101, nil)
			}
		}
	}

	// always refetch customer to update cache
	go s.refreshCustomerCache(ctx, req.ChannelID, req.RiskProfile.Cif)

	return result, nil

}

func (s *riskProfileUsecase) UpdateRiskProfile(ctx *fiber.Ctx, audit applicationmodel.AuditInfo, req request.InsertRiskProfileRequestSFT, salesID string, dataCustomer customerresponse.CustomerResponse, isCustomerExist bool, configKeyValue string) (result customerresponse.CustomerRiskProfileResponse, error error) {

	expiryConfigValue, _ := strconv.Atoi(configKeyValue)
	if expiryConfigValue == 0 {
		expiryConfigValue = 2
	}

	var (
		sourceRegistration    string
		requestUpdateCustomer customerrequest.UpdateCustomerInfo
	)

	if req.ChannelID == "GOMOB" {
		sourceRegistration = applicationmodel.SOURCE_REGISTRATION_GOMOB
	} else {
		sourceRegistration = applicationmodel.SOURCE_REGISTRATION_CLICKS
	}

	requestUpdateCustomer = customerutils.ConvertCustomerResponseToUpdateInfo(dataCustomer)
	requestUpdateCustomer.SourceSystemID = infrastructureconfiguration.SourceSystemId

	if len(req.RiskProfile.Questionnaire) > 0 {

		inqAnswers, err := s.questionAnswerRepository.FetchAll(ctx.UserContext(), infrastructureconfiguration.TenantCode, req.ChannelID)
		if len(inqAnswers) == 0 || err != nil {
			return result, applicationexception.GetErrorMessage(applicationexception.CODE_0914, nil)
		}
		answerId := inqAnswers[0].ID
		inqAnswerByIds, err := s.questionAnswerRepository.FetchByID(ctx.UserContext(), infrastructureconfiguration.TenantCode, answerId)
		if err != nil {
			s.logger.Error("InsertRiskProfile", "sad", "questionAnswerRepository.FetchByID", "Error", err)
			return result, applicationexception.GetErrorMessage(applicationexception.CODE_0914, nil)
		}

		//loop questionnaire
		for _, q := range req.RiskProfile.Questionnaire {
			//switch case type question
			switch utils.ToUpperCase(q.Type) {
			case "RISK":
				break
			case "KYCI":
				dataCustomer.Occupation.SourceIncomeID = getIncomeSource(q.Answer)
				break
			case "KYCO":
				dataCustomer.Occupation.ObjectiveID = getObjective(q.Answer)
				break
			case "KYCE":
				dataCustomer.LastEducation = mapEducation(q.Answer)
				break
			case "KYCP":
				found := false
				for i, _ := range requestUpdateCustomer.Correspondences {
					if requestUpdateCustomer.Correspondences[i].Primary {
						requestUpdateCustomer.Correspondences[i].MobilePhone1 = strings.TrimSpace(q.Answer)
						found = true
					}
				}
				if !found {
					correspondence := customerrequest.CorrespondenceInfo{}
					correspondence.MobilePhone1 = strings.TrimSpace(q.Answer)
					correspondence.Primary = true
					requestUpdateCustomer.Correspondences = append(requestUpdateCustomer.Correspondences, correspondence)
				}
				break
			default:
				return result, fmt.Errorf("0980|Questionnaire Type is not valid")
			}
		}

		requestUpdateCustomer.MinimalInvestment = func() int {
			if req.IsInvestmentAckMF {
				return 1
			} else {
				return 0
			}
		}()
		requestUpdateCustomer.MinimalTimePeriod = func() int {
			if req.IsInvestmentAckCORP {
				return 1
			} else {
				return 0
			}
		}()

		//update customer
		customerAccount := customerrequest.CustomerAccountInfo{}
		customerAccount.IsRequest = true
		if req.IsInvestmentAckMF {
			customerAccount.AccountTypeID = applicationmodel.SID_MF
			customerAccount.IsInvestmentAckMF = req.IsInvestmentAckMF
			customerAccount.SourceRegistrationMutualFund = sourceRegistration
			requestUpdateCustomer.CustomerAccount = append(requestUpdateCustomer.CustomerAccount, customerAccount)
		} else if req.IsRequestDiaspora {
			customerAccount.AccountTypeID = applicationmodel.SID_DIASPORA
			requestUpdateCustomer.CustomerAccount = append(requestUpdateCustomer.CustomerAccount, customerAccount)
		} else if req.IsInvestmentAckCORP {
			customerAccount.AccountTypeID = applicationmodel.SID_CORP
			customerAccount.IsInvestmentAckCorp = req.IsInvestmentAckCORP
			customerAccount.SourceRegistrationCorporate = sourceRegistration
			requestUpdateCustomer.CustomerAccount = append(requestUpdateCustomer.CustomerAccount, customerAccount)
		} else if req.IsRequestGov {
			customerAccount.AccountTypeID = applicationmodel.SID_GOV
			customerAccount.SourceRegistrationGovernment = sourceRegistration
			requestUpdateCustomer.CustomerAccount = append(requestUpdateCustomer.CustomerAccount, customerAccount)
		}

		_, err = s.customerRepository.UpdateCustomer(ctx, dataCustomer.ID, req.ChannelID, requestUpdateCustomer)
		if err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "pending") {
				return result, applicationexception.GetErrorMessage(applicationexception.CODE_0903, nil)
			} else if strings.Contains(strings.ToLower(err.Error()), "reference invalid") {
				return result, applicationexception.GetErrorMessage(applicationexception.CODE_0985, map[string]string{"message": err.Error()})
			}
			return result, err
		}

		groupNameQuestionId := inqAnswerByIds.ID
		groupProfileId := inqAnswerByIds.GroupProfileId
		customerType := inqAnswerByIds.InvestorType
		questionary := inqAnswerByIds.Questionnaire
		customerId := dataCustomer.ID
		customerName := dataCustomer.FullName

		var score int
		var scoreToCalculate []int
		questionList := []requestCustomerRisk.QuestionnaireRiskProfileServiceRequest{}
		for _, qR := range questionary {
			for _, requesA := range req.RiskProfile.Questionnaire {
				if strings.ToUpper(requesA.Type) != "RISK" {
					continue
				}

				question := requestCustomerRisk.QuestionnaireRiskProfileServiceRequest{}
				if qR.SeqNo == int16(requesA.QuestionNo) {
					answerDetail := []requestCustomerRisk.QuestionnaireRiskProfileServiceDetailsRequest{}
					for _, qrDetail := range qR.Details {
						answerItem := requestCustomerRisk.QuestionnaireRiskProfileServiceDetailsRequest{}
						answerItem.Id = qrDetail.ID
						answerItem.Number = qrDetail.No
						answerItem.AnswerText = qrDetail.AnswerText
						answerItem.Value = int(qrDetail.Value)
						answerItem.Remarks = qrDetail.Remarks
						answerItem.Status = "Active"

						if mapAnswer(requesA.Answer) == qrDetail.No {
							scoreToCalculate = append(scoreToCalculate, qrDetail.Value)
							score += qrDetail.Value
							answerItem.Selected = true
						}

						answerDetail = append(answerDetail, answerItem)
					}

					question.QuestionText = qR.QuestionText
					question.QuestionTitle = qR.QuestionTitle
					question.CustomerType = customerType
					question.Remarks = qR.Remarks
					question.Details = answerDetail

					questionList = append(questionList, question)
				}
			}
		}

		out, err := s.calculateScore.Execute(ctx.UserContext(), externalrequest.CalculateScoreInput{
			AuditInfo: audit,
			Score:     scoreToCalculate,
		})

		if err != nil || out.Data == nil || strings.Contains(strings.ToLower(out.Data.RiskProfile), "not risk profile") {
			return result, applicationexception.GetErrorMessage(applicationexception.CODE_0914, nil)
		}

		inputRiskProfileService := requestCustomerRisk.InsertRiskProfileServiceRequest{
			CustomerID:          customerId,
			Name:                customerName,
			CIF:                 req.RiskProfile.Cif,
			Category:            customerType,
			Profile:             out.Data.RiskProfile,
			Status:              "Active",
			EffectiveDate:       time.Now(),
			ExpiryDate:          time.Now().AddDate(expiryConfigValue, 0, 0),
			GroupNameQuestionId: groupNameQuestionId,
			GroupNameProfileId:  groupProfileId,
			AgreedRiskProfile:   "",
			Questionary:         questionList,
			Score:               score,
		}

		result, err = s.customerRepository.InsertCustomerRiskAutoApprove(ctx, req.ChannelID, inputRiskProfileService)
		if err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "reference invalid") {
				return result, applicationexception.GetErrorMessage(applicationexception.CODE_0985, map[string]string{"message": err.Error()})
			}
			return result, err
		}

		return result, nil

	} else if len(req.RiskProfile.Questionnaire) == 0 {

		//update customer
		customerAccount := customerrequest.CustomerAccountInfo{}
		customerAccount.IsRequest = true
		if req.IsInvestmentAckMF {
			customerAccount.AccountTypeID = applicationmodel.SID_MF
			customerAccount.IsInvestmentAckMF = req.IsInvestmentAckMF
			customerAccount.SourceRegistrationMutualFund = sourceRegistration
			requestUpdateCustomer.CustomerAccount = append(requestUpdateCustomer.CustomerAccount, customerAccount)
		} else if req.IsRequestDiaspora {
			customerAccount.AccountTypeID = applicationmodel.SID_DIASPORA
			requestUpdateCustomer.CustomerAccount = append(requestUpdateCustomer.CustomerAccount, customerAccount)
		} else if req.IsInvestmentAckCORP {
			customerAccount.AccountTypeID = applicationmodel.SID_CORP
			customerAccount.IsInvestmentAckCorp = req.IsInvestmentAckCORP
			customerAccount.SourceRegistrationCorporate = sourceRegistration
			requestUpdateCustomer.CustomerAccount = append(requestUpdateCustomer.CustomerAccount, customerAccount)
		} else if req.IsRequestGov {
			customerAccount.AccountTypeID = applicationmodel.SID_GOV
			customerAccount.SourceRegistrationGovernment = sourceRegistration
			requestUpdateCustomer.CustomerAccount = append(requestUpdateCustomer.CustomerAccount, customerAccount)
		}

		_, err := s.customerRepository.UpdateCustomer(ctx, dataCustomer.ID, req.ChannelID, requestUpdateCustomer)
		if err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "pending") {
				return result, applicationexception.GetErrorMessage(applicationexception.CODE_0903, nil)
			} else if strings.Contains(strings.ToLower(err.Error()), "reference invalid") {
				return result, applicationexception.GetErrorMessage(applicationexception.CODE_0985, map[string]string{"message": err.Error()})
			}

			return result, err
		}

		if dataCustomer.CustomerRiskProfile == nil {
			return result, applicationexception.GetErrorMessage(applicationexception.CODE_0914, nil)
		} else {
			result = *dataCustomer.CustomerRiskProfile
			result.RiskLevel, _ = strconv.Atoi(dataCustomer.CustomerRiskEchannel.RiskCategoryID)

			expiredDate := dataCustomer.CustomerRiskProfile.ExpiredDate.Format("2006-01-02")
			now := time.Now()
			nowString := now.Format("2006-01-02")
			if expiredDate < nowString {
				return result, applicationexception.GetErrorMessage(applicationexception.CODE_0101, nil)
			}
		}
	}

	// always refetch customer to update cache
	go s.refreshCustomerCache(ctx, req.ChannelID, req.RiskProfile.Cif)

	return result, nil
}

func (s *riskProfileUsecase) refreshCustomerCache(ctx *fiber.Ctx, channelId string, cif string) {
	_, err := s.customerRepository.SearchCustomerByCIF(ctx, channelId, cif)
	if err != nil {
		s.logger.Error("InsertRiskProfileUsecase", "refreshCustomerCache", "customerRepository.RefreshCustomerCache", "Error", err)
	}
}

func getIncomeSource(answer string) string {
	switch strings.ToUpper(answer) {
	case "A":
		return "1"
	case "B":
		return "2"
	case "C":
		return "3"
	case "D":
		return "4"
	case "E":
		return "5"
	case "F":
		return "6"
	default:
		return "10"
	}
}

func getObjective(answer string) string {
	switch strings.ToUpper(answer) {
	case "A":
		return "1"
	case "B":
		return "2"
	case "C":
		return "3"
	case "D":
		return "4"
	default:
		return "5"
	}
}

func mapEducation(answer string) string {
	switch strings.ToUpper(answer) {
	case "A":
		return "1"
	case "B":
		return "2"
	case "C":
		return "3"
	case "D":
		return "4"
	case "E":
		return "5"
	case "F":
		return "6"
	case "G":
		return "7"
	default:
		return "8"
	}
}

func mapAnswer(answer string) int {
	result := 0

	switch answer {
	case "A":
		result = 1
		break
	case "B":
		result = 2
		break
	case "C":
		result = 3
		break
	case "D":
		result = 4
		break
	case "E":
		result = 5
		break
	}

	return result
}
