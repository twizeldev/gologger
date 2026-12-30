package main

import (
	"log"
	"time"

	logger "github.com/twizeldev/gologger"
)

func main() {
	if err := logger.Init(logger.Config{
		Directory:       "logs",
		Level:           "DEBUG",
		Timezone:        "Europe/London",
		RetentionDays:   7,
		CleanupInterval: 6 * time.Hour,
	}); err != nil {
		log.Fatalf("initialise logger: %v", err)
	}
	defer func() {
		if err := logger.Close(); err != nil {
			log.Printf("close logger: %v", err)
		}
	}()

	logger.Debug("EXAMPLE", "Debugging details", "answer", 42)
	logger.Info("EXAMPLE", "Application started")
	logger.Success("EXAMPLE", "Operation completed")
	logger.Warn("EXAMPLE", "This is a warning")
	logger.Error("EXAMPLE", "Something went wrong")
}
