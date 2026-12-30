// Package demo runs the narrated scenarios against two wired-up mail domains.
package demo

import (
	"net/http"
	"time"

	"prototypes/23-email-service/internal/domain"
	"prototypes/23-email-service/internal/queue"
	"prototypes/23-email-service/internal/repository"
	"prototypes/23-email-service/internal/service"
	"prototypes/23-email-service/internal/smtp"
)

// Node is everything one mail domain runs.
type Node struct {
	Mail   *service.Mail
	Store  *repository.MailStore
	Blobs  *repository.FileBlobs
	Index  *repository.InvertedIndex
	Queue  *queue.Queue[domain.Outbound]
	SMTP   *smtp.Server
	Client *smtp.Client
}

type World struct {
	Dir         string
	Alpha, Beta *Node
	Handler     http.Handler
	Policy      queue.Policy
}

// Settle waits for queued mail and indexing to finish.
func (w *World) Settle() {
	for w.Alpha.Queue.Depth()+w.Beta.Queue.Depth() > 0 {
		time.Sleep(5 * time.Millisecond)
	}
	w.Alpha.Mail.Search.WaitIdle()
	w.Beta.Mail.Search.WaitIdle()
}
