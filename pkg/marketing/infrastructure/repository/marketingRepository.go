package v2marketinginfrastructurerepository

import (
	applicationexception "E-CustomerAndProfile-Service/application/exception"
	applicationservice "E-CustomerAndProfile-Service/application/service"
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	infrastructureutilities "E-CustomerAndProfile-Service/infrastructure/utilities"
	v2marketingapplicationresponse "E-CustomerAndProfile-Service/pkg/marketing/application/response"
	v2marketingcoreentities "E-CustomerAndProfile-Service/pkg/marketing/core/entities"
	v2marketinginfrastructureutilities "E-CustomerAndProfile-Service/pkg/marketing/infrastructure/utilities"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"

	"go.opentelemetry.io/otel"
)

type MarketingRemoteRepository interface {
	FetchAll(ctx context.Context, tenantCode string) ([]v2marketingcoreentities.MarketingRead, error)
	FetchByID(ctx context.Context, tenantCode string, id string) (v2marketingcoreentities.Marketing, error)
	FetchByCode(ctx context.Context, tenantCode string, code string) (v2marketingcoreentities.Marketing, error)
}

type MarketingRemoteRepositoryImpl struct {
	logger applicationservice.ILogger
}

func NewMarketingRemoteRepositoryImpl(logger applicationservice.ILogger) *MarketingRemoteRepositoryImpl {
	return &MarketingRemoteRepositoryImpl{logger}
}

func (rep *MarketingRemoteRepositoryImpl) FetchAll(ctx context.Context, tenantCode string) (result []v2marketingcoreentities.MarketingRead, errres error) {
	// Use the global TracerProvider.
	tr := otel.Tracer("infrastructurerepository-MarketingRemoteRepositoryImpl")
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
			rep.logger.Info("MarketingRemoteRepositoryImpl.FetchAll()", correlationID, "Panic Recover()", "Error", err)

			errres = fmt.Errorf("panic attact with reason %v ", err)
		}
	}()

	url := infrastructureconfiguration.UrlMarketingServApi + "/v2/marketings" + "?pageSize=99999999"
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		rep.logger.Error("MarketingRemoteRepositoryImpl.FetchAll()", correlationID, "http.NewRequest()", "Error", err)

		errres = err

		return
	}

	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("X-SSO-TenantCode", infrastructureconfiguration.TenantCode)
	req.Header.Add("X-SSO-UserName", "asdasd")
	req.Header.Add("X-Real-IP", realIP)
	req.Header.Add("X-CORRELATION-ID", correlationID)

	rep.logger.Info("MarketingRemoteRepositoryImpl.FetchAll()", correlationID, "Request", "Request", req)

	response, err := http.DefaultClient.Do(req)
	if err != nil {
		rep.logger.Error("MarketingRemoteRepositoryImpl.FetchAll()", correlationID, "http.DefaultClient.Do()", "Error", err)

		errres = err

		return
	}

	responseData, err := io.ReadAll(response.Body)
	if err != nil {
		rep.logger.Error("MarketingRemoteRepositoryImpl.FetchAll()", correlationID, "ioutil.ReadAll()", "Error", err)

		errres = err

		return
	}

	apiResponse := v2marketingapplicationresponse.ApiResponseSelect{}

	rep.logger.Info("MarketingRemoteRepositoryImpl.FetchAll()", correlationID, "Response Status", "Status", response.Status)

	rep.logger.Info("MarketingRemoteRepositoryImpl.FetchAll()", correlationID, "Response Header", "Header", response.Header)

	rep.logger.Info("MarketingRemoteRepositoryImpl.FetchAll()", correlationID, "Response Body", "Body", string(responseData))

	err = json.Unmarshal(responseData, &apiResponse)
	if err != nil {
		rep.logger.Error("MarketingRemoteRepositoryImpl.FetchAll()", correlationID, "json.Unmarshal()", "Error", err)
		errres = err
		return
	}

	if apiResponse.Data != nil {
		result = v2marketinginfrastructureutilities.ConvertToMarketingReadList(apiResponse.Data.Data)
	} else {
		// errres = errors.New("Marketing Not Found")
		result = []v2marketingcoreentities.MarketingRead{}
		return
	}

	return
}

func (rep *MarketingRemoteRepositoryImpl) FetchByID(ctx context.Context, tenantCode string, id string) (result v2marketingcoreentities.Marketing, errres error) {
	// Use the global TracerProvider.
	tr := otel.Tracer("infrastructurerepository-MarketingRemoteRepositoryImpl")
	ctx, span := tr.Start(ctx, "FetchByID")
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
			rep.logger.Info("MarketingRemoteRepositoryImpl.FetchByID()", correlationID, "Panic Recover()", "Error", err)

			errres = fmt.Errorf("panic attact with reason %v ", err)
		}
	}()

	rep.logger.Info("MarketingRemoteRepositoryImpl.FetchByID()", correlationID, "FetchByID Param", "Param", id)

	url := infrastructureconfiguration.UrlMarketingServApi + "/v2/marketings" + id
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		rep.logger.Error("MarketingRemoteRepositoryImpl.FetchByID()", correlationID, "http.NewRequest()", "Error", err)

		errres = err

		return
	}

	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("X-SSO-TenantCode", infrastructureconfiguration.TenantCode)
	req.Header.Add("X-SSO-UserName", "asdasd")
	req.Header.Add("X-Real-IP", realIP)
	req.Header.Add("X-CORRELATION-ID", correlationID)

	response, err := http.DefaultClient.Do(req)
	if err != nil {
		rep.logger.Error("MarketingRemoteRepositoryImpl.FetchByID()", correlationID, "http.DefaultClient.Do()", "Error", err)

		errres = err

		return
	}
	responseData, err := ioutil.ReadAll(response.Body)
	if err != nil {
		rep.logger.Error("MarketingRemoteRepositoryImpl.FetchByID()", correlationID, "ioutil.ReadAll()", "Error", err)

		errres = err

		return
	}

	apiResponse := v2marketingapplicationresponse.MarketingResponseFind{}

	err = json.Unmarshal(responseData, &apiResponse)
	if err != nil {
		rep.logger.Error("MarketingRemoteRepositoryImpl.FetchByID()", correlationID, "json.Unmarshal()", "Error", err)

		errres = err

		return
	}

	if apiResponse.Data != nil {
		result = v2marketinginfrastructureutilities.ConvertToMarketing(*apiResponse.Data)
	} else {
		errres = errors.New("Marketing Not Found")
		return result, errres
	}

	return
}

func (rep *MarketingRemoteRepositoryImpl) FetchByCode(ctx context.Context, tenantCode string, code string) (result v2marketingcoreentities.Marketing, errres error) {
	// Use the global TracerProvider.
	tr := otel.Tracer("infrastructurerepository-MarketingRemoteRepositoryImpl")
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
			rep.logger.Info("MarketingRemoteRepositoryImpl.FetchAll()", correlationID, "Panic Recover()", "Error", err)

			errres = fmt.Errorf("panic attact with reason %v ", err)
		}
	}()

	url := infrastructureconfiguration.UrlMarketingServApi + "/v2/marketings" + "?filter=code:" + code + ":equals"
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		rep.logger.Error("MarketingRemoteRepositoryImpl.FetchAll()", correlationID, "http.NewRequest()", "Error", err)

		errres = err

		return
	}

	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("X-SSO-TenantCode", infrastructureconfiguration.TenantCode)
	req.Header.Add("X-SSO-UserName", "asdasd")
	req.Header.Add("X-Real-IP", realIP)
	req.Header.Add("X-CORRELATION-ID", correlationID)

	rep.logger.Info("MarketingRemoteRepositoryImpl.FetchAll()", correlationID, "Request", "Request", req)

	response, err := http.DefaultClient.Do(req)
	if err != nil {
		rep.logger.Error("MarketingRemoteRepositoryImpl.FetchAll()", correlationID, "http.DefaultClient.Do()", "Error", err)

		errres = err

		return
	}

	responseData, err := io.ReadAll(response.Body)
	if err != nil {
		rep.logger.Error("MarketingRemoteRepositoryImpl.FetchAll()", correlationID, "ioutil.ReadAll()", "Error", err)

		errres = err

		return
	}

	apiResponse := v2marketingapplicationresponse.ApiResponseSelect{}

	rep.logger.Info("MarketingRemoteRepositoryImpl.FetchAll()", correlationID, "Response Status", "Status", response.Status)

	rep.logger.Info("MarketingRemoteRepositoryImpl.FetchAll()", correlationID, "Response Header", "Header", response.Header)

	rep.logger.Info("MarketingRemoteRepositoryImpl.FetchAll()", correlationID, "Response Body", "Body", string(responseData))

	err = json.Unmarshal(responseData, &apiResponse)
	if err != nil {
		rep.logger.Error("MarketingRemoteRepositoryImpl.FetchAll()", correlationID, "json.Unmarshal()", "Error", err)
		errres = err
		return
	}

	if apiResponse.Data != nil && len(apiResponse.Data.Data) > 0 {
		marketing := apiResponse.Data.Data
		result.ID = infrastructureutilities.DecodeID(marketing[0].ID)
		result.Name = marketing[0].Name
		result.LevelID = marketing[0].LevelID
		result.NIK = marketing[0].NIK
		result.User = marketing[0].User
		result.UserID = marketing[0].UserID
		result.Code = marketing[0].Code
		result.SexID = marketing[0].SexID
		result.BirthOfDate = marketing[0].BirthOfDate
		result.MaritalStatusID = marketing[0].MaritalStatusID
		result.NationalityID = marketing[0].NationalityID
		result.MarketingTypeID = marketing[0].MarketingTypeID
		result.OccupationID = marketing[0].OccupationID
		result.TaxNumber = marketing[0].TaxNumber
		result.MothersMaidenName = marketing[0].MothersMaidenName
		result.Beneficiary = marketing[0].Beneficiary
		result.OfficeCode = marketing[0].OfficeCode
		result.TaxCategory = marketing[0].TaxCategory
		result.IDType = marketing[0].IDType
		result.IDNumber = marketing[0].IDNumber
		result.ExternalCode = marketing[0].ExternalCode
		result.IDIssuedDate = marketing[0].IDIssuedDate
		result.IDExpiredDate = marketing[0].IDExpiredDate
		result.Status = marketing[0].Status
		result.EffectiveDate = marketing[0].EffectiveDate
		result.Location = marketing[0].Location
		result.LocationCode = marketing[0].LocationCode
		result.JobTitle = marketing[0].JobTitle
		result.LocationBancas = marketing[0].LocationBancas
		result.LocationCodeBancas = marketing[0].LocationCodeBancas
		result.IsPPJ = marketing[0].IsPPJ
		result.IsUpdateStructure = marketing[0].IsUpdateStructure
		result.IsResign = marketing[0].IsResign

	} else {
		errres = applicationexception.GetErrorMessage(applicationexception.CODE_0902, nil)
		return
	}

	return
}
