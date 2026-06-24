package main

import (
	"log"

	"go.uber.org/fx"
)

func main() {
	log.Println("Starting Lifecycle Hook@")
	fx.New().Run()
}
