package infrastructureutilities

import (
	applicationmodel "E-CustomerAndProfile-Service/application/model"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
)

func CallAPI(method, url string, auditInfo applicationmodel.AuditInfo, body interface{}, isNeedMoreHeader bool, token string) (data []byte, isSuccess bool, errMessage string, errCode int) {
	fmt.Println("========== Start Call API ==========")
	var requestBody io.Reader

	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, true, err.Error(), http.StatusInternalServerError
		}
		requestBody = bytes.NewBuffer(jsonBody)
	}
	slog.Info("call api", "url", url)

	req, err := http.NewRequest(method, url, requestBody)
	if err != nil {
		fmt.Println("err req call api : ", err)
		return nil, false, err.Error(), http.StatusInternalServerError
	}

	AddToRequest(req, auditInfo)

	if isNeedMoreHeader {
		req.Header.Set("X-SSO-Roles", "1")
		req.Header.Set("X-SSO-TokenID", "1")
		req.Header.Set("X-SSO-Branch", "")
		req.Header.Set("X-SSO-Email", "")
	}

	if token != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("http error call api : ", err)
		return nil, false, err.Error(), http.StatusServiceUnavailable
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("error read body call api : ", err)
		return nil, false, err.Error(), http.StatusInternalServerError
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		slog.Warn("request not success", "url", url)
		return respBody, true, "not success", resp.StatusCode
	}

	fmt.Println("========== Finish Call API ==========")

	return respBody, true, "", http.StatusOK
}
