package main

import (
	"fmt"
	"os"
	"tr-api/internal/app"
	_ "tr-api/pkg/docs"
)

// @title			Projects management app API
// @version		1.0
// @description	This is a sample production server.
// @host			localhost:8090
// @BasePath		/api
func main() {
	err := app.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "server shutdown: %v", err)
	}
}
