package infrastructureutilities

import "strings"

func ParseRequiredFieldsResponse(errMessage string) string {
	errors := strings.Split(errMessage, "\n")
	var errDetails []string

	for _, validationErr := range errors {
		if strings.Contains(validationErr, "Error:Field validation") {
			start := strings.Index(validationErr, "Error:Field validation for '") + len("Error:Field validation for '")
			end := strings.Index(validationErr, "' failed")
			if start > 0 && end > 0 {
				field := validationErr[start:end]
				errDetails = append(errDetails, field)
			}

		}
	}

	return strings.Join(errDetails, ", ") + " is required"
}
