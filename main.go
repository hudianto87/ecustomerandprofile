package main

import (
	"E-CustomerAndProfile-Service/infrastructure"
	infrastructureservice "E-CustomerAndProfile-Service/infrastructure/service"
)

// @title Data Master Api
// @version 1.0
// @description This is Api for province microservice.
// @termsOfService http://swagger.io/terms/

// @contact.name Praisindo Api Support
// @contact.url https://praisindo.com/contact-us/
// @contact.email info@praisindo.com

// @license.name Praisindo
// @license.url https://praisindo.com/contact-us/

// @securityDefinitions.apikey  Bearer
// @in header
// @name Authorization

// @BasePath /datamasterserv/api
// @schemes https
func main() {
	infrastructure.Initialize()
	infrastructureservice.Register()
	infrastructure.InitializeRoute()
	infrastructure.Listen()
	defer infrastructure.CloseAll(infrastructure.CTX)
}
