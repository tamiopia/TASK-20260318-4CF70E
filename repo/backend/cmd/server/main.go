package main

import (
	"context"
	"log"

	"github.com/yoni/pharma-compliance-platform/internal/app"
	"github.com/yoni/pharma-compliance-platform/internal/config"
)

func main() {
	cfg := config.Load()

	runtime, err := app.Bootstrap(context.Background(), cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer runtime.DB.Close()

	log.Printf("starting server on %s", cfg.Address())
	if err := runtime.Server.Run(cfg.Address()); err != nil {
		log.Fatal(err)
	}
}
