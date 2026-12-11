package main

import "github.com/Nurlan270/task-tracker-go/email-service/internal/app"

func main() {
	application := app.New()

	application.Run()
}
