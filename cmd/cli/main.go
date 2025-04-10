package main

import (
	"fmt"
	"os"

	"github.com/user/boilerplate-api-go/internal/core/infrastructure/kernel"
)

func main() {
	if err := kernel.StartCLI(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
