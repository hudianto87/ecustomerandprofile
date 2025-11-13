package v2questionanswerinfrastructurerepository

import (
	applicationservice "E-CustomerAndProfile-Service/application/service"
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	"E-CustomerAndProfile-Service/pkg/insertRiskProfile/infrastructure/utils"
	v2questionanswerapplicationresponse "E-CustomerAndProfile-Service/pkg/questionanswer/application/response"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"

	"go.opentelemetry.io/otel"
)

type QuestionAnswerRepository interface {
	FetchAll(ctx context.Context, tenantCode string, channel string) (result []v2questionanswerapplicationresponse.QuestionAnswerResponse, errres error)
	FetchByID(ctx context.Context, tenantCode string, id string) (result v2questionanswerapplicationresponse.QuestionAnswerResponse, errres error)
}

type QuestionAnswerRemoteRepositoryImpl struct {
	logger applicationservice.ILogger
}

func NewQuestionAnswerRemoteRepositoryImpl(logger applicationservice.ILogger) *QuestionAnswerRemoteRepositoryImpl {
	return &QuestionAnswerRemoteRepositoryImpl{logger}
}

func (rep *QuestionAnswerRemoteRepositoryImpl) FetchAll(ctx context.Context, tenantCode string, channel string) (result []v2questionanswerapplicationresponse.QuestionAnswerResponse, errres error) {
	// Use the global TracerProvider.
	tr := otel.Tracer("infrastructurerepository-QuestionAnswerRemoteRepositoryImpl")
	ctx, span := tr.Start(ctx, "FetchAll")
	defer span.End()

	correlationID := ""
	if v := ctx.Value("CorrelationID"); v != nil {
		correlationID = v.(string)
	}
	realIP := "127.0.0.1"
	if v := ctx.Value("RealIp"); v != nil {
		realIP = v.(string)
	}
	//userName := ""
	//if v := ctx.Value("UserName"); v != nil {
	//	userName = v.(string)
	//}

	defer func() {
		if err := recover(); err != nil {
			rep.logger.Info("QuestionAnswerRemoteRepositoryImpl.FetchAll()", correlationID, "Panic Recover()", "Error", err)

			errres = fmt.Errorf("panic attact with reason %v ", err)
		}
	}()

	filters := fmt.Sprintf("/v2/questionanswers?filter=data_status:Active:equals|investor_type:Individu:equals|is_active:true:equals")
	url := infrastructureconfiguration.UrlMasterServApi + filters

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		rep.logger.Error("QuestionAnswerRemoteRepositoryImpl.FetchAll()", correlationID, "http.NewRequest()", "Error", err)

		errres = err

		return
	}

	utils.AddHeader(req.Header, channel, realIP)

	rep.logger.Info("QuestionAnswerRemoteRepositoryImpl.FetchAll()", correlationID, "Request", "Request", req)

	response, err := http.DefaultClient.Do(req)
	if err != nil {
		rep.logger.Error("QuestionAnswerRemoteRepositoryImpl.FetchAll()", correlationID, "http.DefaultClient.Do()", "Error", err)

		errres = err

		return
	}

	responseData, err := io.ReadAll(response.Body)
	if err != nil {
		rep.logger.Error("QuestionAnswerRemoteRepositoryImpl.FetchAll()", correlationID, "ioutil.ReadAll()", "Error", err)

		errres = err

		return
	}

	apiResponse := v2questionanswerapplicationresponse.ApiResponseSelect{}

	rep.logger.Info("QuestionAnswerRemoteRepositoryImpl.FetchAll()", correlationID, "Response Status", "Status", response.Status)

	rep.logger.Info("QuestionAnswerRemoteRepositoryImpl.FetchAll()", correlationID, "Response Header", "Header", response.Header)

	rep.logger.Info("QuestionAnswerRemoteRepositoryImpl.FetchAll()", correlationID, "Response Body", "Body", string(responseData))

	err = json.Unmarshal(responseData, &apiResponse)
	if err != nil {
		rep.logger.Error("QuestionAnswerRemoteRepositoryImpl.FetchAll()", correlationID, "json.Unmarshal()", "Error", err)
		errres = err
		return
	}

	if apiResponse.Data != nil {
		result = apiResponse.Data.Data
	} else {
		errres = errors.New("Qna Not Found")
	}

	return
}

func (rep *QuestionAnswerRemoteRepositoryImpl) FetchByID(ctx context.Context, tenantCode string, id string) (result v2questionanswerapplicationresponse.QuestionAnswerResponse, errres error) {
	// Use the global TracerProvider.
	tr := otel.Tracer("infrastructurerepository-QuestionAnswerRemoteRepositoryImpl")
	ctx, span := tr.Start(ctx, "FetchByID")
	defer span.End()

	correlationID := ""
	if v := ctx.Value("CorrelationID"); v != nil {
		correlationID = v.(string)
	}
	realIP := ""
	if v := ctx.Value("RealIp"); v != nil {
		realIP = v.(string)
	}
	userName := ""
	if v := ctx.Value("UserName"); v != nil {
		userName = v.(string)
	}
	defer func() {
		if err := recover(); err != nil {
			rep.logger.Info("QuestionAnswerRemoteRepositoryImpl.FetchByID()", correlationID, "Panic Recover()", "Error", err)

			errres = fmt.Errorf("panic attact with reason %v ", err)
		}
	}()

	rep.logger.Info("QuestionAnswerRemoteRepositoryImpl.FetchByID()", correlationID, "FetchByID Param", "Param", id)

	url := infrastructureconfiguration.UrlMasterServApi + "/v2/questionanswers/" + id
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		rep.logger.Error("QuestionAnswerRemoteRepositoryImpl.FetchByID()", correlationID, "http.NewRequest()", "Error", err)

		errres = err

		return
	}

	utils.AddHeader(req.Header, userName, realIP)

	response, err := http.DefaultClient.Do(req)
	if err != nil {
		rep.logger.Error("QuestionAnswerRemoteRepositoryImpl.FetchByID()", correlationID, "http.DefaultClient.Do()", "Error", err)

		errres = err

		return
	}
	responseData, err := ioutil.ReadAll(response.Body)
	if err != nil {
		rep.logger.Error("QuestionAnswerRemoteRepositoryImpl.FetchByID()", correlationID, "ioutil.ReadAll()", "Error", err)

		errres = err

		return
	}

	apiResponse := v2questionanswerapplicationresponse.ApiResponseFind{}

	rep.logger.Info("QuestionAnswerRemoteRepositoryImpl.FetchByID()", "correlationID", "Response Status", "Status", response.Status)

	rep.logger.Info("QuestionAnswerRemoteRepositoryImpl.FetchByID()", "correlationID", "Response Header", "Header", response.Header)

	rep.logger.Info("QuestionAnswerRemoteRepositoryImpl.FetchByID()", "correlationID", "Response Body", "Body", string(responseData))

	err = json.Unmarshal(responseData, &apiResponse)
	if err != nil {
		rep.logger.Error("QuestionAnswerRemoteRepositoryImpl.FetchByID()", correlationID, "json.Unmarshal()", "Error", err)
		errres = err
		return
	}

	if apiResponse.Data != nil {
		result = *apiResponse.Data
	} else {
		errres = errors.New("Question Answer Not Found")
		return
	}

	return
}
