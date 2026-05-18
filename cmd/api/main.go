package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("error loading .env")
	}

	mux := http.NewServeMux()

	// routes
	_ = mux

	port := os.Getenv("APP_PORT")
	log.Printf("server running on port: %s",port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}
