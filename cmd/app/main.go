package main

import (
	"log"
	"os"

	"github.com/Shemistan/agen-router/internal/app/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Printf("application error: %v", err)
		os.Exit(1)
	}
}
