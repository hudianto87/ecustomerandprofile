package infrastructure

import (
	externalusecase "E-CustomerAndProfile-Service/external/usecase"
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	infrastructurecontainer "E-CustomerAndProfile-Service/infrastructure/container"
	"E-CustomerAndProfile-Service/infrastructure/handler"
	customerrepository "E-CustomerAndProfile-Service/pkg/customer/infrastructure/customerrepository"
	v2inquirycustomerbankaccountapplicationusecase "E-CustomerAndProfile-Service/pkg/inquirycustomerbankaccount/application/usecase"
	v2inquirycustomerbankaccounthandler "E-CustomerAndProfile-Service/pkg/inquirycustomerbankaccount/infrastructure/handler"
	v2inquirycustomerbankaccounttemp "E-CustomerAndProfile-Service/pkg/inquirycustomerbankaccount/temp"
	insertRiskUsecase "E-CustomerAndProfile-Service/pkg/insertRiskProfile/application/usecase"
	insertRiskProfilehandler "E-CustomerAndProfile-Service/pkg/insertRiskProfile/infrastructure/handler"
	insertRiskUsecaseSFT "E-CustomerAndProfile-Service/pkg/insertRiskProfileSFT/application/usecase"
	insertRiskProfileHandlerSFT "E-CustomerAndProfile-Service/pkg/insertRiskProfileSFT/infrastructure/handler"
	v2marketinginfrastructurerepository "E-CustomerAndProfile-Service/pkg/marketing/infrastructure/repository"
	v2questionanswerinfrastructurerepository "E-CustomerAndProfile-Service/pkg/questionanswer/infrastructure/repository"
	riskprofilehandler "E-CustomerAndProfile-Service/pkg/riskprofile/infrastructure/handler"
	riskprofileservice "E-CustomerAndProfile-Service/pkg/riskprofile/infrastructure/service"
	sbninquiryinvestorusecase "E-CustomerAndProfile-Service/pkg/sbninquiryinvestor/aplication/usecase"
	sbninquiryinvestorhandler "E-CustomerAndProfile-Service/pkg/sbninquiryinvestor/infrastructure/handler"

	//riskprofileservice "E-CustomerAndProfile-Service/pkg/riskprofile/infrastructure/service"
	"fmt"

	"github.com/gofiber/swagger"

	"github.com/gofiber/contrib/otelfiber"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

var APP *fiber.App

func InitializeRoute() {
	fiberApp := fiber.New(fiber.Config{ReadBufferSize: 15000})

	//enable CORS
	fiberApp.Use(cors.New())

	//customise span name
	fiberApp.Use(
		otelfiber.Middleware(otelfiber.WithSpanNameFormatter(func(ctx *fiber.Ctx) string {
			return fmt.Sprintf("%s %s", ctx.Method(), ctx.Route().Path)
		})))

	APP = fiberApp
	handler := handler.NewHandler()

	APP.Get("/"+infrastructureconfiguration.ApiPrefix+"/health/readiness", handler.Readiness)
	APP.Get("/"+infrastructureconfiguration.ApiPrefix+"/health/liveness", handler.Liveness)
	APP.Get("/"+infrastructureconfiguration.ApiPrefix+"/swagger/*", swagger.HandlerDefault)

	l := v2inquirycustomerbankaccounttemp.NewConsoleLogger()
	externalLog := externalusecase.NewErrorHandlerUseCase(l)

	// external request get key config parameter value
	getKeyConfigValue := externalusecase.NewGetKeyConfigValueUseCase(l)
	// external request get key config parameter value

	// === start insert risk profile
	questionAnswerRepo := v2questionanswerinfrastructurerepository.NewQuestionAnswerRemoteRepositoryImpl(infrastructurecontainer.LOGGER)
	customerRepo := customerrepository.NewCustomerRepositoryImpl(infrastructurecontainer.LOGGER)
	calculateScoreUc := externalusecase.NewCalculateScoreUseCase(l)
	insertRiskProfileUc := insertRiskUsecase.NewInsertRiskProfileUsecase(questionAnswerRepo, customerRepo, calculateScoreUc, infrastructurecontainer.LOGGER)
	esBlogUc := insertRiskUsecase.NewEsBlogUsecase()
	marketingUc := insertRiskUsecase.NewMarketingUsecase()
	coreBankUc := insertRiskUsecase.NewCoreBankUsecase()
	marketingRepo := v2marketinginfrastructurerepository.NewMarketingRemoteRepositoryImpl(infrastructurecontainer.LOGGER)
	insertRiskProfileHandler := insertRiskProfilehandler.NewHttpHandler(insertRiskProfileUc, esBlogUc, marketingUc, coreBankUc, externalLog, getKeyConfigValue, marketingRepo, customerRepo, infrastructurecontainer.LOGGER, questionAnswerRepo)
	// === end insert risk profile

	// === start insert risk profile SFT
	insertRiskProfileSFTUc := insertRiskUsecaseSFT.NewInsertRiskProfileUsecase(questionAnswerRepo, customerRepo, calculateScoreUc, infrastructurecontainer.LOGGER)
	esBlogUcSFT := insertRiskUsecaseSFT.NewEsBlogUsecase()
	marketingUcSFT := insertRiskUsecaseSFT.NewMarketingUsecase()
	insertRiskProfileSFTHandler := insertRiskProfileHandlerSFT.NewHttpHandler(insertRiskProfileSFTUc, esBlogUcSFT, marketingUcSFT, coreBankUc, externalLog, getKeyConfigValue, marketingRepo, customerRepo, infrastructurecontainer.LOGGER)
	// === end insert risk profile SFT

	getCustomerByCifUsecase := externalusecase.NewGetCustomerByCIFUseCase(l)
	accountSummaryInquiryUseCase := externalusecase.NewAccountSummaryInquiryUseCase(l)
	ApiPrefix := "/" + infrastructureconfiguration.ApiPrefix

	// Get Risk Profile
	getriskProfileSvc := riskprofileservice.NewRiskProfileService()
	getriskProfileHandler := riskprofilehandler.NewHttpHandler(getriskProfileSvc, externalLog)

	APP.Get(ApiPrefix+"/GetRiskProfile", getriskProfileHandler.GetRiskProfile)
	APP.Get(ApiPrefix+"/GetRiskProfileSFT", getriskProfileHandler.GetRiskProfileSFT)

	APP.Post(ApiPrefix+"/RiskProfile", insertRiskProfileHandler.Insert)
	APP.Post(ApiPrefix+"/RiskProfileSFT", insertRiskProfileSFTHandler.Insert)

	searchParameterUc := externalusecase.NewSearchParameterDataUseCase(l)
	findParameterUc := externalusecase.NewGetParameterByIdUseCase(l)
	r := v2inquirycustomerbankaccountapplicationusecase.NewRegisterAccountUseCase(l)
	v2inquiryCustomerHandler := v2inquirycustomerbankaccounthandler.NewInquiryCustomerBankAccountHandler(
		VALIDATOR,
		searchParameterUc,
		findParameterUc,
		getCustomerByCifUsecase,
		accountSummaryInquiryUseCase,
		r,
		externalLog,
	)

	APP.Get(ApiPrefix+"/InquiryCustomerBankAccount", v2inquiryCustomerHandler.Get)

	// sbninquiryinvestor
	sbnInquiryInvestorUseCase := sbninquiryinvestorusecase.NewSBNInquiryInvestorUseCase(l)
	sbninquiryinvesntorHandler := sbninquiryinvestorhandler.NewSbninquiryinvestorHandler(VALIDATOR, sbnInquiryInvestorUseCase)
	APP.Post(ApiPrefix+"/SBNInquiryInvestor", sbninquiryinvesntorHandler.SBNInquiryInvestor)
}

func Listen() {
	APP.Listen(":" + infrastructureconfiguration.Port)
}
