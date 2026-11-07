package main

import (
	"log"

	"kittymail.org/imap-smtp/internal/api"
	"kittymail.org/imap-smtp/internal/smtp"
)

func main() {
	api := api.NewClient("http://localhost:8081")
	server := smtp.NewSMTPServer(api)

	log.Println("SMTP server listening on :1025")

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
