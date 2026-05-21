package usecase

import (
	"context"
	"fmt"
	"time"

	"order-service/internal/domain"

	"github.com/google/uuid"
)

// ══════════════════════════════════════════════
//  USE CASE LAYER — чистая бизнес-логика.
//  Зависит только от domain интерфейсов.
// ══════════════════════════════════════════════

type OrderUseCase struct {
	repo      domain.OrderRepository
	cache     domain.OrderCache
	publisher domain.EventPublisher
}

func NewOrderUseCase(
	repo domain.OrderRepository,
	cache domain.OrderCache,
	publisher domain.EventPublisher,
) *OrderUseCase {
	return &OrderUseCase{repo: repo, cache: cache, publisher: publisher}
}

// CreateOrder — создаёт новый заказ (максимум 4 билета)
func (uc *OrderUseCase) CreateOrder(ctx context.Context, userID, routeID string, items []domain.TicketItem) (*domain.Order, error) {
	// Бизнес-правило: не более 4 билетов за раз
	if len(items) == 0 || len(items) > 4 {
		return nil, domain.ErrOrderMaxTickets
	}

	// Считаем итог
	total := 0.0
	for _, item := range items {
		total += item.Price
	}

	order := &domain.Order{
		ID:          uuid.New().String(),
		UserID:      userID,
		RouteID:     routeID,
		Items:       items,
		TotalAmount: total,
		Status:      domain.StatusPending,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Сохраняем в БД
	if err := uc.repo.Create(ctx, order); err != nil {
		return nil, fmt.Errorf("create order: %w", err)
	}

	// Кешируем
	_ = uc.cache.Set(ctx, cacheKey(order.ID), order, 30*time.Minute)

	// Публикуем событие в NATS → Notification Service подхватит и отправит email
	email := ""
	phone := ""
	if len(items) > 0 {
		email = items[0].Passenger.Email
		phone = items[0].Passenger.Phone
	}
	_ = uc.publisher.Publish(ctx, domain.EventOrderCreated, domain.OrderCreatedEvent{
		OrderID: order.ID,
		UserID:  userID,
		RouteID: routeID,
		Total:   total,
		Email:   email,
		Phone:   phone,
		Time:    time.Now(),
	})

	return order, nil
}

// GetOrder — получает заказ (сначала из кеша, потом из БД)
func (uc *OrderUseCase) GetOrder(ctx context.Context, orderID string) (*domain.Order, error) {
	// Проверяем кеш
	if cached, err := uc.cache.Get(ctx, cacheKey(orderID)); err == nil {
		return cached, nil
	}

	order, err := uc.repo.GetByID(ctx, orderID)
	if err != nil {
		return nil, domain.ErrOrderNotFound
	}

	// Обновляем кеш
	_ = uc.cache.Set(ctx, cacheKey(orderID), order, 30*time.Minute)
	return order, nil
}

// GetUserOrders — все заказы пользователя
func (uc *OrderUseCase) GetUserOrders(ctx context.Context, userID string) ([]*domain.Order, error) {
	return uc.repo.GetByUserID(ctx, userID)
}

// CancelOrder — отменяет заказ (только если ещё не оплачен)
func (uc *OrderUseCase) CancelOrder(ctx context.Context, orderID, userID string) error {
	order, err := uc.repo.GetByID(ctx, orderID)
	if err != nil {
		return domain.ErrOrderNotFound
	}
	if order.UserID != userID {
		return domain.ErrUnauthorized
	}
	if order.Status == domain.StatusPaid {
		return domain.ErrOrderAlreadyPaid
	}

	if err := uc.repo.UpdateStatus(ctx, orderID, domain.StatusCancelled); err != nil {
		return err
	}

	// Инвалидируем кеш
	_ = uc.cache.Delete(ctx, cacheKey(orderID))

	// Публикуем событие отмены
	_ = uc.publisher.Publish(ctx, domain.EventOrderCancelled, domain.OrderCancelledEvent{
		OrderID: orderID,
		UserID:  userID,
		Time:    time.Now(),
	})

	return nil
}

// MarkAsPaid — вызывается из Payment Service через NATS после успешной оплаты
func (uc *OrderUseCase) MarkAsPaid(ctx context.Context, orderID string) error {
	if err := uc.repo.UpdateStatus(ctx, orderID, domain.StatusPaid); err != nil {
		return err
	}
	_ = uc.cache.Delete(ctx, cacheKey(orderID))
	return nil
}

func cacheKey(id string) string {
	return "order:" + id
}
