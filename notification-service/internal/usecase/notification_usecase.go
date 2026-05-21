package usecase

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"net/smtp"
	"os"
	"time"

	"github.com/google/uuid"
	"notification-service/internal/domain"
)

type NotificationType string

const (
	NotifOrderCreated   NotificationType = "order_created"
	NotifPaymentSuccess NotificationType = "payment_success"
	NotifPaymentFailed  NotificationType = "payment_failed"
	NotifTicketReady    NotificationType = "ticket_ready"
	NotifOrderCancelled NotificationType = "order_cancelled"
)

type SMTPConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

func LoadSMTPConfig() SMTPConfig {
	return SMTPConfig{
		Host:     getEnv("SMTP_HOST", "smtp.gmail.com"),
		Port:     getEnv("SMTP_PORT", "587"),
		Username: getEnv("SMTP_USER", "noreply@traintickets.kz"),
		Password: getEnv("SMTP_PASS", ""),
		From:     getEnv("SMTP_FROM", "Train Tickets KZ <noreply@traintickets.kz>"),
	}
}

type NotificationRepository interface {
	Save(ctx context.Context, n *domain.Notification) error
	GetByUserID(ctx context.Context, userID string) ([]*domain.Notification, error)
	MarkAsRead(ctx context.Context, id string) error
}

type NotificationUseCase struct {
	smtp SMTPConfig
	repo NotificationRepository
}

func NewNotificationUseCase(smtp SMTPConfig, repo NotificationRepository) *NotificationUseCase {
	return &NotificationUseCase{smtp: smtp, repo: repo}
}

func (uc *NotificationUseCase) Send(ctx context.Context, userID, orderID, email string, notifType NotificationType) (*domain.Notification, error) {
	subject, body := buildEmailContent(notifType, orderID)
	n := &domain.Notification{
		ID:      uuid.New().String(),
		UserID:  userID,
		OrderID: orderID,
		Type:    domain.NotificationType(notifType),
		Channel: "email",
		Message: subject,
		SentAt:  time.Now(),
	}
	go func() {
		if err := uc.sendEmail(email, subject, body); err != nil {
			log.Printf("[notification] email error to %s: %v", email, err)
		}
	}()
	if err := uc.repo.Save(ctx, n); err != nil {
		log.Printf("[notification] save error: %v", err)
	}
	return n, nil
}

func (uc *NotificationUseCase) GetNotifications(ctx context.Context, userID string) ([]*domain.Notification, error) {
	return uc.repo.GetByUserID(ctx, userID)
}

func (uc *NotificationUseCase) MarkAsRead(ctx context.Context, id string) error {
	return uc.repo.MarkAsRead(ctx, id)
}

func (uc *NotificationUseCase) sendEmail(to, subject, body string) error {
	if uc.smtp.Password == "" {
		log.Printf("[smtp] SMTP_PASS not set, skipping. Subject: %s -> %s", subject, to)
		return nil
	}
	auth := smtp.PlainAuth("", uc.smtp.Username, uc.smtp.Password, uc.smtp.Host)
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-version: 1.0\r\nContent-Type: text/html; charset=\"UTF-8\"\r\n\r\n%s",
		uc.smtp.From, to, subject, body)
	addr := uc.smtp.Host + ":" + uc.smtp.Port
	tlsConfig := &tls.Config{ServerName: uc.smtp.Host}
	conn, err := tls.Dial("tcp", addr, tlsConfig)
	if err != nil {
		return smtp.SendMail(addr, auth, uc.smtp.Username, []string{to}, []byte(msg))
	}
	defer conn.Close()
	client, err := smtp.NewClient(conn, uc.smtp.Host)
	if err != nil { return err }
	if err = client.Auth(auth); err != nil { return err }
	if err = client.Mail(uc.smtp.Username); err != nil { return err }
	if err = client.Rcpt(to); err != nil { return err }
	w, err := client.Data()
	if err != nil { return err }
	_, err = w.Write([]byte(msg))
	if err != nil { return err }
	return w.Close()
}

func buildEmailContent(notifType NotificationType, orderID string) (subject, body string) {
	shortID := orderID
	if len(orderID) > 8 { shortID = orderID[:8] }
	switch notifType {
	case NotifOrderCreated:
		subject = fmt.Sprintf("Заказ #%s создан — Train Tickets KZ", shortID)
		body = fmt.Sprintf("<h2>Заказ создан</h2><p>Номер заказа: <strong>%s</strong></p>", orderID)
	case NotifPaymentSuccess:
		subject = fmt.Sprintf("Билет оплачен #%s — Train Tickets KZ", shortID)
		body = fmt.Sprintf("<h2>Оплата прошла успешно</h2><p>Заказ <strong>%s</strong> оплачен.</p>", orderID)
	case NotifPaymentFailed:
		subject = fmt.Sprintf("Ошибка оплаты #%s — Train Tickets KZ", shortID)
		body = fmt.Sprintf("<h2>Платёж не прошёл</h2><p>Заказ <strong>%s</strong>. Проверьте данные карты.</p>", orderID)
	case NotifOrderCancelled:
		subject = fmt.Sprintf("Заказ #%s отменён", shortID)
		body = fmt.Sprintf("<h2>Заказ отменён</h2><p>Заказ <strong>%s</strong> был отменён.</p>", orderID)
	default:
		subject = "Уведомление — Train Tickets KZ"
		body = fmt.Sprintf("<h2>Уведомление</h2><p>%s</p>", orderID)
	}
	return
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" { return v }
	return fallback
}
