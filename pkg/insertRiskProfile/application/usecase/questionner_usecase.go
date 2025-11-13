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
	"log"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type questionnerUsecase struct{}

func NewQuestionnerUsecase() repository.QuestionnerRepository {
	return &questionnerUsecase{}
}

func (s *questionnerUsecase) InquiryGetAnswer(ctx *fiber.Ctx, channelID string) response.GetAnswerResponse {
	url := infrastructureconfiguration.UrlMasterServApi +
		"/v2/questionanswers?filter=data_status:Active:equals|investor_type:Individu:equals|is_active:true:equals"
	return s.doRequest(ctx, channelID, url)
}

func (s *questionnerUsecase) InquiryGetAnswerById(ctx *fiber.Ctx, channelID, ID string) response.GetAnswerResponse {
	url := infrastructureconfiguration.UrlMasterServApi + "/v2/questionanswers/" + ID
	return s.doRequest(ctx, channelID, url)
}

func (s *questionnerUsecase) InquiryGetAnswerBySeqNo(ctx *fiber.Ctx, channelID, ID string, QuestionNo int, InvestorType string) response.GetAnswerResponse {
	url := fmt.Sprintf("%s/v2/questionanswers/%s?filter=seq_no:%d:equals|investor_type:%s:equals",
		infrastructureconfiguration.UrlMasterServApi, ID, QuestionNo, InvestorType)
	return s.doRequest(ctx, channelID, url)
}

func (s *questionnerUsecase) doRequest(ctx *fiber.Ctx, channelID string, url string) response.GetAnswerResponse {
	log.Printf("[Questionner] Start request: URL=%s, ChannelID=%s, IP=%s", url, channelID, ctx.IP())

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return newErrorResponse("failed to create request", err)
	}

	utils.AddHeader(req.Header, channelID, ctx.IP())

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return newErrorResponse("failed to call master-service API", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return newErrorResponse("failed to read response body", err)
	}

	bodyStr := string(bodyBytes)
	log.Printf("[Questionner] Response status: %d %s", resp.StatusCode, resp.Status)

	if resp.StatusCode != http.StatusOK {
		// tangani respons error (plain text atau JSON error)
		var errResp map[string]any
		if err := json.Unmarshal(bodyBytes, &errResp); err == nil {
			msg := fmt.Sprintf("%v", errResp["message"])
			if msg == "<nil>" {
				msg = bodyStr
			}
			return response.GetAnswerResponse{Error: fmt.Sprintf("API returned error: %s (%d)", msg, resp.StatusCode)}
		}
		return response.GetAnswerResponse{Error: fmt.Sprintf("non-JSON error response (%d): %s", resp.StatusCode, bodyStr)}
	}

	var jsonBody map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &jsonBody); err != nil {
		log.Printf("[Questionner] Non-JSON response: %s", truncate(bodyStr, 300))
		return response.GetAnswerResponse{Error: fmt.Sprintf("invalid JSON response: %s", truncate(bodyStr, 300))}
	}

	data, ok := jsonBody["data"]
	if !ok {
		return response.GetAnswerResponse{Error: "response missing 'data' field"}
	}

	log.Printf("[Questionner] Success: received %T", data)
	return response.GetAnswerResponse{Data: data}
}

func convertToInsertAnswerQuestionnaireRequest(input []interface{}) []request.InsertAnswerQuestionnaireRequest {
	var result []request.InsertAnswerQuestionnaireRequest
	for _, item := range input {
		itemMap := item.(map[string]interface{})
		result = append(result, request.InsertAnswerQuestionnaireRequest{
			QuestionText: func() string {
				if itemMap["question_text"] == nil {
					return ""
				}
				return itemMap["question_text"].(string)
			}(),
			QuestionTitle: func() string {
				if itemMap["question_title"] == nil {
					return ""
				}
				return itemMap["question_title"].(string)
			}(),
			SeqNo: func() int {
				if itemMap["seq_no"] == nil {
					return 0
				}
				return int(itemMap["seq_no"].(float64))
			}(),
			Status: func() string {
				if itemMap["status"] == nil {
					return ""
				}
				return itemMap["status"].(string)
			}(),
			Remarks: func() string {
				if itemMap["remarks"] == nil {
					return ""
				}
				return itemMap["remarks"].(string)
			}(),
			CustomerType: func() string {
				if itemMap["customer_type"] == nil {
					return ""
				}
				return itemMap["customer_type"].(string)
			}(),
			Details: convertToInsertAnswerQuestionnaireDetailRequest(itemMap["details"].([]interface{})),
		})
	}
	return result
}

func convertToInsertAnswerQuestionnaireDetailRequest(input []interface{}) []request.InsertAnswerQuestionnaireDetailRequest {
	var result []request.InsertAnswerQuestionnaireDetailRequest
	for _, item := range input {
		itemMap := item.(map[string]interface{})
		result = append(result, request.InsertAnswerQuestionnaireDetailRequest{
			No: func() int {
				if itemMap["no"] == nil {
					return 0
				}
				return int(itemMap["no"].(float64))
			}(),
			AnswerText: func() string {
				if itemMap["answer_text"] == nil {
					return ""
				}
				return itemMap["answer_text"].(string)
			}(),
			Status: func() string {
				if itemMap["status"] == nil {
					return ""
				}
				return itemMap["status"].(string)
			}(),
			Value: func() int {
				if itemMap["value"] == nil {
					return 0
				}

				return int(itemMap["value"].(float64))
			}(),
			Remarks: func() string {
				if itemMap["remarks"] == nil {
					return ""
				}
				return itemMap["remarks"].(string)
			}(),
		})
	}
	return result
}

func (s *questionnerUsecase) InsertAnswer(ctx *fiber.Ctx, channelID string, refProfileQuestion interface{}, InvestorType string) response.GetAnswerResponse {

	url := infrastructureconfiguration.UrlMasterServApi + "/v2/questionanswers"

	inputAnswer := request.InsertAnswerRequest{
		GroupProfileID: refProfileQuestion.(map[string]interface{})["group_profile_id"].(string),
		GroupCode:      refProfileQuestion.(map[string]interface{})["group_code"].(string),
		GroupName:      refProfileQuestion.(map[string]interface{})["group_name"].(string),
		IsActive:       refProfileQuestion.(map[string]interface{})["is_active"].(bool),
		Remarks:        refProfileQuestion.(map[string]interface{})["remarks"].(string),
		InvestorType:   refProfileQuestion.(map[string]interface{})["investor_type"].(string),
		Questionary:    convertToInsertAnswerQuestionnaireRequest(refProfileQuestion.(map[string]interface{})["questionnaire"].([]interface{})),
	}

	inputAnswerJSON, err := json.Marshal(inputAnswer)
	if err != nil {
		return response.GetAnswerResponse{
			Error: fmt.Sprintf("error when marshalling input answer: %v", err),
		}
	}

	request, err := http.NewRequest("POST", url, bytes.NewBuffer(inputAnswerJSON))
	if err != nil {
		return response.GetAnswerResponse{
			Error: fmt.Sprintf("error when creating request: %v", err),
		}
	}

	utils.AddHeader(request.Header, channelID, ctx.IP())
	client := &http.Client{}
	resp, err := client.Do(request)
	if err != nil {
		return response.GetAnswerResponse{
			Error: fmt.Sprintf("error when calling customer api: %v", err),
		}
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return response.GetAnswerResponse{
			Error: fmt.Sprintf("error when reading response body: %v", err),
		}
	}

	bodyString := string(bodyBytes)

	var bodyMap map[string]interface{}
	err = json.Unmarshal([]byte(bodyString), &bodyMap)
	if err != nil {
		return response.GetAnswerResponse{
			Error: fmt.Sprintf("error when unmarshalling insert qna response body: %v", err),
		}
	}

	return response.GetAnswerResponse{
		Data: "listData",
	}
}

func newErrorResponse(msg string, err error) response.GetAnswerResponse {
	fullMsg := fmt.Sprintf("%s: %v", msg, err)
	log.Println("[Questionner][Error]", fullMsg)
	return response.GetAnswerResponse{Error: fullMsg}
}
