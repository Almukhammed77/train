package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"order-service/internal/domain"
	"order-service/internal/usecase"
)

// ─── Mocks ────────────────────────────────────

type mockOrderRepo struct {
	orders map[string]*domain.Order
}

func newMockOrderRepo() *mockOrderRepo {
	return &mockOrderRepo{orders: make(map[string]*domain.Order)}
}
func (m *mockOrderRepo) Create(_ context.Context, o *domain.Order) error {
	m.orders[o.ID] = o; return nil
}
func (m *mockOrderRepo) GetByID(_ context.Context, id string) (*domain.Order, error) {
	if o, ok := m.orders[id]; ok { return o, nil }
	return nil, domain.ErrOrderNotFound
}
func (m *mockOrderRepo) GetByUserID(_ context.Context, uid string) ([]*domain.Order, error) {
	var result []*domain.Order
	for _, o := range m.orders { if o.UserID == uid { result = append(result, o) } }
	return result, nil
}
func (m *mockOrderRepo) UpdateStatus(_ context.Context, id string, s domain.OrderStatus) error {
	if o, ok := m.orders[id]; ok { o.Status = s; return nil }
	return domain.ErrOrderNotFound
}
func (m *mockOrderRepo) Delete(_ context.Context, id string) error {
	delete(m.orders, id); return nil
}

type mockOrderCache struct{ store map[string]*domain.Order }
func newMockOrderCache() *mockOrderCache { return &mockOrderCache{store: make(map[string]*domain.Order)} }
func (c *mockOrderCache) Set(_ context.Context, k string, o *domain.Order, _ time.Duration) error { c.store[k] = o; return nil }
func (c *mockOrderCache) Get(_ context.Context, k string) (*domain.Order, error) {
	if o, ok := c.store[k]; ok { return o, nil }
	return nil, errors.New("miss")
}
func (c *mockOrderCache) Delete(_ context.Context, k string) error { delete(c.store, k); return nil }

type mockOrderPublisher struct{ published []string }
func (p *mockOrderPublisher) Publish(_ context.Context, subject string, _ interface{}) error {
	p.published = append(p.published, subject); return nil
}

// ─── Tests ────────────────────────────────────

func newOrderUC() (*usecase.OrderUseCase, *mockOrderRepo, *mockOrderCache, *mockOrderPublisher) {
	repo := newMockOrderRepo()
	cache := newMockOrderCache()
	pub := &mockOrderPublisher{}
	return usecase.NewOrderUseCase(repo, cache, pub), repo, cache, pub
}

// TestCreateOrder_Success
func TestCreateOrder_Success(t *testing.T) {
	uc, repo, cache, pub := newOrderUC()
	ctx := context.Background()

	items := []domain.TicketItem{
		{SeatID: "s1", Passenger: domain.Passenger{Email: "test@test.kz"}, Price: 5800},
		{SeatID: "s2", Passenger: domain.Passenger{Email: "test@test.kz"}, Price: 5800},
	}

	order, err := uc.CreateOrder(ctx, "user1", "route1", items)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if order.ID == "" {
		t.Error("order ID should not be empty")
	}
	if order.TotalAmount != 11600 {
		t.Errorf("expected total 11600, got %v", order.TotalAmount)
	}
	if order.Status != domain.StatusPending {
		t.Errorf("expected status pending, got %v", order.Status)
	}
	// Проверяем что сохранилось в репо
	if _, ok := repo.orders[order.ID]; !ok {
		t.Error("order not saved to repo")
	}
	// Проверяем кеш
	if _, ok := cache.store["order:"+order.ID]; !ok {
		t.Error("order not cached")
	}
	// Проверяем событие
	if len(pub.published) == 0 || pub.published[0] != domain.EventOrderCreated {
		t.Errorf("expected event %s, got %v", domain.EventOrderCreated, pub.published)
	}
}

// TestCreateOrder_MaxTickets — нельзя купить больше 4 билетов
func TestCreateOrder_MaxTickets(t *testing.T) {
	uc, _, _, _ := newOrderUC()
	ctx := context.Background()

	items := make([]domain.TicketItem, 5)
	for i := range items {
		items[i] = domain.TicketItem{SeatID: "s", Price: 100}
	}

	_, err := uc.CreateOrder(ctx, "user1", "route1", items)
	if err != domain.ErrOrderMaxTickets {
		t.Errorf("expected ErrOrderMaxTickets, got %v", err)
	}
}

// TestCreateOrder_EmptyItems
func TestCreateOrder_EmptyItems(t *testing.T) {
	uc, _, _, _ := newOrderUC()
	_, err := uc.CreateOrder(context.Background(), "user1", "route1", []domain.TicketItem{})
	if err != domain.ErrOrderMaxTickets {
		t.Errorf("expected ErrOrderMaxTickets for empty items, got %v", err)
	}
}

// TestGetOrder_CacheHit — должен вернуть из кеша
func TestGetOrder_CacheHit(t *testing.T) {
	uc, _, cache, _ := newOrderUC()
	ctx := context.Background()

	cached := &domain.Order{ID: "o1", UserID: "u1", Status: domain.StatusPaid}
	cache.store["order:o1"] = cached

	order, err := uc.GetOrder(ctx, "o1")
	if err != nil { t.Fatalf("unexpected: %v", err) }
	if order.Status != domain.StatusPaid {
		t.Errorf("expected paid from cache, got %v", order.Status)
	}
}

// TestCancelOrder_AlreadyPaid
func TestCancelOrder_AlreadyPaid(t *testing.T) {
	uc, repo, _, _ := newOrderUC()
	ctx := context.Background()

	repo.orders["o1"] = &domain.Order{
		ID: "o1", UserID: "u1",
		Status: domain.StatusPaid,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}

	err := uc.CancelOrder(ctx, "o1", "u1")
	if err != domain.ErrOrderAlreadyPaid {
		t.Errorf("expected ErrOrderAlreadyPaid, got %v", err)
	}
}

// TestCancelOrder_WrongUser
func TestCancelOrder_WrongUser(t *testing.T) {
	uc, repo, _, _ := newOrderUC()
	ctx := context.Background()

	repo.orders["o1"] = &domain.Order{
		ID: "o1", UserID: "u1",
		Status: domain.StatusPending,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}

	err := uc.CancelOrder(ctx, "o1", "u2") // другой пользователь
	if err != domain.ErrUnauthorized {
		t.Errorf("expected ErrUnauthorized, got %v", err)
	}
}

// TestMarkAsPaid
func TestMarkAsPaid(t *testing.T) {
	uc, repo, _, _ := newOrderUC()
	ctx := context.Background()

	repo.orders["o1"] = &domain.Order{
		ID: "o1", UserID: "u1",
		Status: domain.StatusPending,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}

	err := uc.MarkAsPaid(ctx, "o1")
	if err != nil { t.Fatalf("unexpected: %v", err) }
	if repo.orders["o1"].Status != domain.StatusPaid {
		t.Errorf("expected paid status, got %v", repo.orders["o1"].Status)
	}
}
