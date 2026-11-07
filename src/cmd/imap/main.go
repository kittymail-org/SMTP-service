package main

import (
	"errors"
	"io"
	"kittymail.org/imap-smtp/internal/api"
	"kittymail.org/imap-smtp/internal/imap"
	"log"
)

func main() {
	api := api.NewClient("http://localhost:8081")
	server := imap.NewIMAPServer(api)

	log.Println("IMAP server listening on :1143")

	if err := server.ListenAndServe(":1143"); err != nil && !errors.Is(err, io.EOF) {
		log.Fatal(err)
	}
}
