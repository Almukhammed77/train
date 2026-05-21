package usecase

import (
	"context"
	"fmt"
	"time"

	"payment-service/internal/domain"

	"github.com/google/uuid"
)

// ══════════════════════════════════════════════
//  PAYMENT USE CASE
//  Ключевая логика: каждый 5-й платёж = ошибка
// ══════════════════════════════════════════════

type PaymentUseCase struct {
	repo      domain.PaymentRepository
	cache     domain.PaymentCache
	publisher domain.EventPublisher
}

func NewPaymentUseCase(
	repo domain.PaymentRepository,
	cache domain.PaymentCache,
	publisher domain.EventPublisher,
) *PaymentUseCase {
	return &PaymentUseCase{repo: repo, cache: cache, publisher: publisher}
}

// ProcessPayment — обрабатывает платёж.
// ★ КАЖДЫЙ 5-й платёж возвращает ошибку (симуляция банковского отказа).
func (uc *PaymentUseCase) ProcessPayment(ctx context.Context, orderID, userID string, amount float64, method domain.PaymentMethod) (*domain.Payment, error) {
	if amount <= 0 {
		return nil, domain.ErrInvalidAmount
	}

	// Атомарно инкрементируем глобальный счётчик в Redis
	count, err := uc.cache.IncrGlobalCounter(ctx)
	if err != nil {
		// Если Redis недоступен — fallback на БД
		count, err = uc.repo.GetGlobalCount(ctx)
		if err != nil {
			count = 1
		}
		count++
	}

	payment := &domain.Payment{
		ID:          uuid.New().String(),
		OrderID:     orderID,
		UserID:      userID,
		Amount:      amount,
		Method:      method,
		GlobalCount: count,
		CreatedAt:   time.Now(),
	}

	// ★ КЛЮЧЕВАЯ ЛОГИКА: каждый 5-й платёж = ошибка
	if domain.IsFailureDue(count) {
		payment.Status = domain.PaymentFailed
		payment.ErrorMessage = fmt.Sprintf(
			"Транзакция отклонена банком (платёж #%d). Попробуйте ещё раз или выберите другой способ оплаты.",
			count,
		)
		payment.TransactionNo = fmt.Sprintf("FAIL-%d-%s", count, uuid.New().String()[:8])

		if err := uc.repo.Create(ctx, payment); err != nil {
			return nil, fmt.Errorf("save failed payment: %w", err)
		}

		// Публикуем событие неудачного платежа → Notification Service отправит email
		_ = uc.publisher.Publish(ctx, domain.EventPaymentFailed, domain.PaymentFailedEvent{
			PaymentID: payment.ID,
			OrderID:   orderID,
			UserID:    userID,
			Reason:    payment.ErrorMessage,
			Count:     count,
			Time:      time.Now(),
		})

		return payment, domain.ErrPaymentFailed
	}

	// Успешный платёж
	payment.Status = domain.PaymentSuccess
	payment.TransactionNo = fmt.Sprintf("TXN-%d-%s", count, uuid.New().String()[:8])

	if err := uc.repo.Create(ctx, payment); err != nil {
		return nil, fmt.Errorf("save payment: %w", err)
	}

	// Кешируем
	_ = uc.cache.Set(ctx, cacheKey(payment.ID), payment, 1*time.Hour)

	// Публикуем событие успешного платежа → Order Service поменяет статус → Notification отправит тикет
	_ = uc.publisher.Publish(ctx, domain.EventPaymentSuccess, domain.PaymentSuccessEvent{
		PaymentID:     payment.ID,
		OrderID:       orderID,
		UserID:        userID,
		Amount:        amount,
		TransactionNo: payment.TransactionNo,
		Time:          time.Now(),
	})

	return payment, nil
}

// GetPayment — получить платёж по ID
func (uc *PaymentUseCase) GetPayment(ctx context.Context, paymentID string) (*domain.Payment, error) {
	if cached, err := uc.cache.Get(ctx, cacheKey(paymentID)); err == nil {
		return cached, nil
	}
	p, err := uc.repo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, domain.ErrPaymentNotFound
	}
	_ = uc.cache.Set(ctx, cacheKey(paymentID), p, 1*time.Hour)
	return p, nil
}

// GetHistory — история транзакций пользователя
func (uc *PaymentUseCase) GetHistory(ctx context.Context, userID string, limit, offset int) ([]*domain.Payment, int, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return uc.repo.GetByUserID(ctx, userID, limit, offset)
}

// RefundPayment — возврат средств
func (uc *PaymentUseCase) RefundPayment(ctx context.Context, paymentID, reason string) error {
	p, err := uc.repo.GetByID(ctx, paymentID)
	if err != nil {
		return domain.ErrPaymentNotFound
	}
	if p.Status == domain.PaymentRefunded {
		return domain.ErrAlreadyRefunded
	}
	if err := uc.repo.UpdateStatus(ctx, paymentID, domain.PaymentRefunded); err != nil {
		return err
	}
	_ = uc.cache.Delete(ctx, cacheKey(paymentID))
	_ = uc.publisher.Publish(ctx, domain.EventPaymentRefund, map[string]interface{}{
		"payment_id": paymentID,
		"order_id":   p.OrderID,
		"user_id":    p.UserID,
		"amount":     p.Amount,
		"reason":     reason,
	})
	return nil
}

func cacheKey(id string) string { return "payment:" + id }
