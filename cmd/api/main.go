package main

import (
	"fmt"

	"github.com/joho/godotenv"
	"github.com/nicolasgmp/payment-api/internal/app"
)

func main() {
	if err := godotenv.Load(); err != nil {
		fmt.Println(err)
	}

	err := app.Run()
	if err != nil {
		fmt.Println(err)
	}
}
