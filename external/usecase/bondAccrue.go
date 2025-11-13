package externalusecase

import (
	applicationservice "E-CustomerAndProfile-Service/application/service"
	"E-CustomerAndProfile-Service/external"
	externalrequest "E-CustomerAndProfile-Service/external/request"
	externalresponse "E-CustomerAndProfile-Service/external/response"
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"io"
	"net/http"
)

type BondAccrueUseCase struct {
	logger applicationservice.ILogger
}

func NewBondAccrueUseCase(
	logger applicationservice.ILogger,
) *BondAccrueUseCase {
	return &BondAccrueUseCase{
		logger: logger,
	}
}

func (usecase *BondAccrueUseCase) Execute(
	context context.Context,
	input externalrequest.BondAccrueInput,
) (
	output external.MSFormulaResponseBase[externalresponse.BondAccrueOutput],
	errorresult error,
) {
	uri := infrastructureconfiguration.FormularServiceRootURL + "/v1/ms-formula/dashboard/bond_accrue"

	body, err := json.Marshal(input)
	if err != nil {
		usecase.logger.Error("BondAccrueUseCase.Execute()", uuid.NewString(), "json.Marshal()", "Error", err)
		errorresult = err

		return
	}

	method := "POST"

	client := &http.Client{}
	req, err := http.NewRequest(method, uri, bytes.NewBuffer(body))
	if err != nil {
		usecase.logger.Error("BondAccrueUseCase.Execute()", "", "http.NewRequest()", "Error", err)
		errorresult = err

		return
	}

	req.Header.Add("Accept", "application/json")
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("Authorization", authorization)

	res, err := client.Do(req)
	if err != nil {
		usecase.logger.Error("BondAccrueUseCase.Execute()", "", "client.Do()", "Error", err)
		errorresult = err

		return
	}

	defer res.Body.Close()

	body, err = io.ReadAll(res.Body)
	if err != nil {
		usecase.logger.Error("BondAccrueUseCase.Execute()", "", "io.ReadAll()", "Error", err)
		errorresult = err

		return
	}

	if err := json.Unmarshal(body, &output); err != nil {
		usecase.logger.Error("BondAccrueUseCase.Execute()", "", "json.Unmarshal()", "Error", err)
		errorresult = err

		return
	}

	if res.StatusCode != http.StatusOK {
		usecase.logger.Error("BondAccrueUseCase.Execute()", "", "client.Do()", "Error", string(body))
		errorresult = errors.New("Failed to calculate bond accrue: " + res.Status)
	}

	return output, nil
}
