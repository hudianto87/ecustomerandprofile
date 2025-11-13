package applicationusecase

import (
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	"E-CustomerAndProfile-Service/pkg/insertRiskProfile/application/request"
	"E-CustomerAndProfile-Service/pkg/insertRiskProfile/application/response"
	"E-CustomerAndProfile-Service/pkg/insertRiskProfile/infrastructure/repository"
	"E-CustomerAndProfile-Service/pkg/insertRiskProfile/infrastructure/utils"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type esBlogUsecase struct{}

func NewEsBlogUsecase() repository.EsBlogRepository {
	return &esBlogUsecase{}
}

func (s *esBlogUsecase) EsBlogLog(req request.InsertRiskProfileRequest) response.EsBlogLogResponse {

	requestData := map[string]interface{}{
		"ChannelID":           req.ChannelID,
		"CIF":                 req.RiskProfile.Cif,
		"RRiskProfile":        req.RiskProfile,
		"ActionType":          req.ActionType,
		"SIDRequested":        req.SIDRequested,
		"IsInvestmentAckMF":   req.IsInvestmentAckMF,
		"IsInvestmentAckCorp": req.IsInvestmentAckCORP,
		"DateTime":            time.Now().Format("2006-01-02 15:04:05"),
	}

	var inputLog = map[string]interface{}{
		"audit_host":       req.ChannelID,
		"approval_notes":   "IN",
		"object_name":      "RiskProfileInsertUpdate",
		"action_type":      "I",
		"request_uuid":     uuid.New().String(),
		"new_value":        requestData,
		"audit_user":       req.ChannelID,
		"audit_begin_time": time.Now(),
		"audit_end_time":   time.Now(),
	}

	return response.EsBlogLogResponse{
		Data: inputLog,
	}

}

func (s *esBlogUsecase) InsertLog(ctx *fiber.Ctx, channelID string, req interface{}) error {

	url := infrastructureconfiguration.UrlAuditLogServApi + "/v1/audit"

	inputlLogs := req.(map[string]interface{})

	inputLogJSON, err := json.Marshal(inputlLogs)
	if err != nil {
		return fmt.Errorf("error when marshalling request body: %v", err)
	}

	request, err := http.NewRequest("POST", url, bytes.NewBuffer(inputLogJSON))
	if err != nil {
		return fmt.Errorf("error when creating request: %v", err)
	}

	utils.AddHeader(request.Header, channelID, ctx.IP())
	client := &http.Client{}
	resp, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("error when sending request: %v", err)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("error when reading response body: %v", err)
	}

	bodyString := string(bodyBytes)

	var bodyMap map[string]interface{}
	err = json.Unmarshal([]byte(bodyString), &bodyMap)
	if err != nil {
		return fmt.Errorf("error when unmarshalling external log response body: %v", err)
	}

	if bodyMap["status"] != "success" {
		return fmt.Errorf("error when sending request: %v", err)
	}

	return nil
}
