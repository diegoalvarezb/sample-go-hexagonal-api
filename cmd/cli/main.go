package main

import (
	"fmt"
	"os"

	"bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/infrastructure/kernel"
)

func main() {
	if err := kernel.RunCLIServer(); err != nil {
		fmt.Println("Error running CLI server:", err)
		os.Exit(1)
	}
}
