package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	http2 "github.com/valms/cep-weather/http"
)

func main() {
	err := godotenv.Load()

	if err != nil {
		fmt.Printf(" error")
	}

	http.HandleFunc("/", http2.HandleRequest)

	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}
	fmt.Printf("Listening on port %s\n", port)

	http.ListenAndServe(":"+port, nil)
}
