package main

import (
	"github.com/user/boilerplate-api-go/internal/core/infrastructure/kernel"
	"github.com/user/boilerplate-api-go/internal/core/infrastructure/logger"
)

func main() {
	log := logger.New()

	if err := kernel.StartHTTPServer(log); err != nil {
		log.Fatalf("Error al ejecutar el servidor: %v", err)
	}
}
