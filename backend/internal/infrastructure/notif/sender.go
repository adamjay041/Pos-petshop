package notif

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/petshot/pos-backend/internal/domain"
)

// NewSender memilih provider via env NOTIF_PROVIDER.
func NewSender(provider, apiKey string) domain.NotificationSender {
	switch provider {
	case "fonnte":
		return &FonnteSender{apiKey: apiKey, client: &http.Client{Timeout: 15 * time.Second}}
	default:
		return &LogSender{}
	}
}

// LogSender — dev/test: hanya log, tidak kirim WA sungguhan.
type LogSender struct{}

func (s *LogSender) Send(_ context.Context, msg domain.NotificationMessage) error {
	log.Printf("[NOTIF:log] to=%s template=%s payload=%v", msg.To, msg.Template, msg.Payload)
	return nil
}

// FonnteSender — WhatsApp via Fonnte API.
type FonnteSender struct {
	apiKey string
	client *http.Client
}

func renderTemplate(msg domain.NotificationMessage) string {
	p := msg.Payload
	get := func(k string) string {
		if v, ok := p[k].(string); ok {
			return v
		}
		return ""
	}
	when := get("scheduled_at")
	if t, err := time.Parse(time.RFC3339, when); err == nil {
		when = t.Format("02 Jan 2006 15:04")
	}
	switch msg.Template {
	case "appointment_confirmation":
		return fmt.Sprintf("Halo %s! 🐾\n\nAppointment grooming untuk %s sudah terjadwal:\n📅 %s\n✂️ %s\n\nTerima kasih telah memilih Petshot! 🐕",
			get("customer_name"), get("pet_name"), when, get("service_name"))
	case "appointment_reminder":
		return fmt.Sprintf("Halo %s! 🐾\n\nReminder: appointment grooming untuk %s besok:\n📅 %s\n✂️ %s\n\nSampai jumpa di Petshot! 🐕",
			get("customer_name"), get("pet_name"), when, get("service_name"))
	default:
		b, _ := json.Marshal(p)
		return string(b)
	}
}

func (s *FonnteSender) Send(ctx context.Context, msg domain.NotificationMessage) error {
	body, err := json.Marshal(map[string]string{
		"target":  msg.To,
		"message": renderTemplate(msg),
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.fonnte.com/send", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", s.apiKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("fonnte: status %d", resp.StatusCode)
	}
	return nil
}
