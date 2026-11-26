package smtp

import (
	"log"
	"strconv"
	"time"

	"github.com/emersion/go-smtp"

	"kittymail.org/imap-smtp/internal/api"
	"kittymail.org/imap-smtp/internal/env"
)

type SMTPBackend struct {
	API *api.APIClient
}

func NewSMTPServer(api *api.APIClient) *smtp.Server {
	backend := &SMTPBackend{API: api}
	server := smtp.NewServer(backend)

	limit, err := strconv.Atoi(env.Get("SMTP_SCHEDULER_LIMIT", "50"))
	if err != nil {
		limit = 50
	}

	server.Addr = env.Get("SMTP_ADDRESS", "127.0.0.1:1025")
	server.MaxMessageBytes = 10 * 1024 * 1024
	server.MaxRecipients = 50
	server.AllowInsecureAuth = true

	go backend.StartScheduler(limit)

	return server
}

func (b *SMTPBackend) NewSession(c *smtp.Conn) (smtp.Session, error) {
	return NewSMTPSession(b.API), nil
}

func (b *SMTPBackend) StartScheduler(limit int) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	log.Println("Scheduler started")
	b.ProcessScheduledMessages(limit)

	for range ticker.C {
		b.ProcessScheduledMessages(limit)
	}
}

func (b *SMTPBackend) ProcessScheduledMessages(limit int) {
	messages, err := b.API.GetScheduledMessages(limit)

	if err != nil {
		log.Printf("Processing scheduled messages failed")
		return
	}

	for _, message := range messages {
		if message.ScheduledAt.After(time.Now()) {
			err := b.API.CreateMessage(message.From, message.To, message.Raw, message.Flags, nil)

			if err != nil {
				log.Printf("Creating replacement message returned error: %v", err)
				continue
			}

			err = b.API.DeleteMessage(int(message.ID))

			if err != nil {
				log.Printf("Deleting scheduled message returned error: %v", err)
				continue
			}
		}
	}
}
