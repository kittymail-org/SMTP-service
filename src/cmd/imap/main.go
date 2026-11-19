package main

import (
	"errors"
	"io"
	"log"
	"strings"

	"kittymail.org/imap-smtp/internal/api"
	"kittymail.org/imap-smtp/internal/env"
	"kittymail.org/imap-smtp/internal/imap"
)

func main() {
	api := api.NewAPIClient(strings.TrimRight(env.Get("API_URL", "http://127.0.0.1:8081"), "/"))
	server := imap.NewIMAPServer(api)

	port := env.Get("IMAP_PORT", ":1143")

	log.Printf("IMAP server listening on %v", port)

	if err := server.ListenAndServe(port); err != nil && !errors.Is(err, io.EOF) {
		log.Fatal(err)
	}
}
