package main

import (
	"fmt"
	"os"
	"tr-api/internal/app"
)

func main() {
	err := app.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "server shutdown: %v", err)
	}
}
