package main

import (
	"chatty/internal/app"
	"chatty/pkg/config"
	"log"
)

func init() {
	err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	err := app.Run()
	if err != nil {
		log.Fatal(err)
	}
}
