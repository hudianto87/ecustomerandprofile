package applicationusecase

import (
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	"E-CustomerAndProfile-Service/pkg/insertRiskProfileSFT/application/response"
	"E-CustomerAndProfile-Service/pkg/insertRiskProfileSFT/infrastructure/repository"
	"E-CustomerAndProfile-Service/pkg/insertRiskProfileSFT/infrastructure/utils"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type marketingUsecase struct{}

func NewMarketingUsecase() repository.MarketingRepository {
	return &marketingUsecase{}
}

func (s *marketingUsecase) InquiryMarketing(ctx *fiber.Ctx, channelID string, CIF string, salesCode string) response.MarketingResponse {
	url := infrastructureconfiguration.UrlMarketingServApi + "/v2/marketings?filter=code:" + utils.ToUpperCase(salesCode) + ":equals"

	log.Printf("[INFO] InquiryMarketing - Start | CIF=%s | SalesCode=%s | URL=%s", CIF, salesCode, url)

	request, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Printf("[ERROR] InquiryMarketing - CreateRequest | Error=%v", err)
		return response.MarketingResponse{
			Error: fmt.Sprintf("error when creating request: %v", err),
		}
	}

	utils.AddHeader(request.Header, channelID, ctx.IP())
	log.Printf("[DEBUG] InquiryMarketing - Headers=%v", request.Header)

	client := &http.Client{}
	resp, err := client.Do(request)
	if err != nil {
		log.Printf("[ERROR] InquiryMarketing - client.Do() | Error=%v", err)
		return response.MarketingResponse{
			Error: fmt.Sprintf("error when calling marketing API: %v", err),
		}
	}
	defer resp.Body.Close()

	log.Printf("[INFO] InquiryMarketing - Response received | StatusCode=%d", resp.StatusCode)

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("[ERROR] InquiryMarketing - ReadAll | Error=%v", err)
		return response.MarketingResponse{
			Error: fmt.Sprintf("error when reading response body: %v", err),
		}
	}

	bodyString := string(bodyBytes)
	log.Printf("[DEBUG] InquiryMarketing - RawResponse=%s", truncateString(bodyString, 1000))

	var bodyMap map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &bodyMap); err != nil {
		log.Printf("[ERROR] InquiryMarketing - Unmarshal | Error=%v | Body=%s", err, truncateString(bodyString, 300))
		return response.MarketingResponse{
			Error: fmt.Sprintf("error when unmarshalling response body: %v", err),
		}
	}

	data, ok := bodyMap["data"].(map[string]interface{})
	if !ok {
		log.Printf("[ERROR] InquiryMarketing - Missing 'data' field | Body=%v", bodyMap)
		return response.MarketingResponse{
			Error: "invalid response structure: missing 'data' field",
		}
	}

	listMarketing, ok := data["list"].([]interface{})
	if !ok {
		log.Printf("[ERROR] InquiryMarketing - Invalid 'list' type | data=%v", data)
		return response.MarketingResponse{
			Error: "invalid data type for 'list' field",
		}
	}

	log.Printf("[INFO] InquiryMarketing - Success | Count=%d", len(listMarketing))

	return response.MarketingResponse{
		Data: listMarketing,
	}
}

func truncateString(s string, max int) string {
	if len(s) > max {
		return s[:max] + "...(truncated)"
	}
	return s
}
