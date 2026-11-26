package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"kittymail.org/imap-smtp/internal/api"
	"kittymail.org/imap-smtp/internal/http"
)

func main() {
	client := api.NewAPIClient("127.0.0.1:8081")
	router := gin.Default()
	handlers := http.NewHandlers(client)
	handlers.Load(router)

	if err := router.Run(":8080"); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
