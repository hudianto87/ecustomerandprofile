package riskprofileinfrastructureutilities

func IsError(isSuccess bool, msg string) bool {
	return (msg != "" && isSuccess) || !isSuccess
}
