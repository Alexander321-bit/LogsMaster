package main

import (
	"errors"
	"log"
	"os"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/application"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/infrastructure"
)

func main() {
	err := application.ProcessActions(os.Args[1:])
	if err != nil {
		log.Println("failed:", err.Error())
		var usageErr *infrastructure.UsageError
		if errors.As(err, &usageErr) {
			os.Exit(2)
		}
		os.Exit(1)
	}
	os.Exit(0)
}
