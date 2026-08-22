package main

import (
	"example.com/trailsignal/internal/app"
	"example.com/trailsignal/internal/httpapi"
	"log"
	"net/http"
	"os"
)

func main() {
	path := os.Getenv("TRAILSIGNAL_STORE")
	if path == "" {
		path = "trailsignal.json"
	}
	a, err := app.New(path)
	if err != nil {
		log.Fatal(err)
	}
	server := httpapi.New(a)
	log.Fatal(http.ListenAndServe(":18080", server))
}
