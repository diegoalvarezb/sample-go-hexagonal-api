package main

import (
	"fmt"
	"os"

	"bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/infrastructure/kernel"
)

func main() {
	if err := kernel.RunHTTPServer(); err != nil {
		fmt.Println("Error running server:", err)
		os.Exit(1)
	}
}
