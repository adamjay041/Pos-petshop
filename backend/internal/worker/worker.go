// Package worker menjalankan background job: kirim outbox WA, enqueue reminder H-1,
// dan expire membership yang lewat masa berlaku.
package worker

import (
	"context"
	"log"
	"time"

	"github.com/petshot/pos-backend/internal/domain"
	"github.com/petshot/pos-backend/internal/usecase"
)

type Worker struct {
	outboxRepo domain.OutboxRepository
	memberRepo domain.CustomerMembershipRepository
	apptUC     *usecase.AppointmentUsecase
	sender     domain.NotificationSender
}

func New(o domain.OutboxRepository, m domain.CustomerMembershipRepository, a *usecase.AppointmentUsecase, s domain.NotificationSender) *Worker {
	return &Worker{outboxRepo: o, memberRepo: m, apptUC: a, sender: s}
}

func (w *Worker) Start(ctx context.Context) {
	go w.loop(ctx, 30*time.Second, w.processOutbox)
	go w.loop(ctx, 30*time.Minute, w.enqueueReminders)
	go w.loop(ctx, 1*time.Hour, w.expireMemberships)
}

func (w *Worker) loop(ctx context.Context, interval time.Duration, fn func(ctx context.Context)) {
	fn(ctx)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			fn(ctx)
		}
	}
}

func (w *Worker) processOutbox(ctx context.Context) {
	msgs, err := w.outboxRepo.FetchPending(ctx, 20)
	if err != nil {
		log.Printf("[worker] fetch outbox: %v", err)
		return
	}
	for _, m := range msgs {
		err := w.sender.Send(ctx, domain.NotificationMessage{To: m.Recipient, Template: m.Template, Payload: m.Payload})
		if err != nil {
			log.Printf("[worker] send notif %s: %v", m.ID, err)
			_ = w.outboxRepo.MarkFailed(ctx, m.ID, m.Attempts+1, err.Error())
			continue
		}
		_ = w.outboxRepo.MarkSent(ctx, m.ID)
	}
}

func (w *Worker) enqueueReminders(ctx context.Context) {
	n, err := w.apptUC.EnqueueDueReminders(ctx)
	if err != nil {
		log.Printf("[worker] enqueue reminders: %v", err)
		return
	}
	if n > 0 {
		log.Printf("[worker] enqueued %d appointment reminders", n)
	}
}

func (w *Worker) expireMemberships(ctx context.Context) {
	n, err := w.memberRepo.ExpireOverdue(ctx)
	if err != nil {
		log.Printf("[worker] expire memberships: %v", err)
		return
	}
	if n > 0 {
		log.Printf("[worker] expired %d memberships", n)
	}
}
