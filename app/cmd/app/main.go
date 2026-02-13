package main

import (
	"log"

	"github.com/mixer-sys/production-service/internal/app"
	"github.com/mixer-sys/production-service/internal/config"
	"github.com/mixer-sys/production-service/internal/pkg/logging"
)

func main() {

	log.Print("config initializing")
	cfg := config.GetConfig()

	log.Print("logger initializing")
	logging.Init(cfg.AppConfig.LogLevel)
	logger := logging.GetLogger()

	a, err := app.NewApp(cfg, logger)
	if err != nil {
		logger.Fatal(err)
	}

	logger.Println("Running Application")
	a.Run()
}
