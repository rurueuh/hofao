package main

import (
	_ "github.com/rurueuh/hofaoAPI/docs"
	"github.com/rurueuh/hofaoAPI/internal/app"
)

// @title           Hofao
// @version         1.0
// @description     API du projet Hofao

// @securityDefinitions.apikey AuthToken
// @in                         header
// @name                       Authorization

// @host      localhost:8080
// @BasePath  /api/v1
func main() {
	// gin.SetMode(gin.ReleaseMode)

	application := app.New()
	if err := application.Run(); err != nil {
		panic(err)
	}
}
