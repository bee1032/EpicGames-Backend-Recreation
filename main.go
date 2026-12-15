package main

import (
	"fmt"
	Caldera "fun2/Services/CalderaService/Launcher"
	nelly "fun2/Services/NellyService"
	"log"
	"net/http"

	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("Hosting on localhost:3551")

	if err := godotenv.Load(); err != nil {
		log.Fatal("Failed to load .env: ", err)
	}

	// Caldera Service - bee 1:05 AM 12/15/26
	Caldera.RegisterRACP()

	// Nelly Service - bee 1:05 AM 12/15/26
	nelly.RegisterReport()
	nelly.RegisterTask()

	http.ListenAndServe(":3551", nil)
}
