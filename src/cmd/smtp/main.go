package main

import (
	"log"
	"strings"

	"kittymail.org/imap-smtp/internal/api"
	"kittymail.org/imap-smtp/internal/env"
	"kittymail.org/imap-smtp/internal/smtp"
)

func main() {
	api := api.NewAPIClient(strings.TrimRight(env.Get("API_URL", "http://127.0.0.1:8081"), "/"))
	server := smtp.NewSMTPServer(api)

	log.Printf("SMTP server listening on %v", server.Addr)

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
