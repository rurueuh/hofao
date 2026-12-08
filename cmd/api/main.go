package main

import (
	"log"

	_ "github.com/rurueuh/hofao/docs"
	"github.com/rurueuh/hofao/internal/app"
)

// @title           Hofao
// @version         1.0
// @description     Hofao project API

// @securityDefinitions.apikey AuthToken
// @in                         header
// @name                       Authorization

// @host      localhost:8080
// @BasePath  /api/v1
func main() {
	// gin.SetMode(gin.ReleaseMode)

	application, err := app.New()
	if err != nil {
		log.Fatal(err)
	}
	if err := application.Run(); err != nil {
		log.Fatal(err)
	}
}
