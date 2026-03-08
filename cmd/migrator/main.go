package main

import (
	"log"
	"os"

	"github.com/Shemistan/agen-router/internal/app/migrator"
)

func main() {
	if err := migrator.Run(); err != nil {
		log.Printf("migrator error: %v", err)
		os.Exit(1)
	}
}
