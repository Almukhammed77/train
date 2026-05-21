package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"payment-service/internal/domain"
	"payment-service/internal/usecase"
)

// ══════════════════════════════════════════════
//  UNIT TESTS — Payment Service
// ══════════════════════════════════════════════

// ─── Mocks ────────────────────────────────────

type mockPaymentRepo struct {
	payments map[string]*domain.Payment
	count    int
}

func newMockRepo() *mockPaymentRepo {
	return &mockPaymentRepo{payments: make(map[string]*domain.Payment)}
}

func (m *mockPaymentRepo) Create(_ context.Context, p *domain.Payment) error {
	m.count++
	m.payments[p.ID] = p
	return nil
}
func (m *mockPaymentRepo) GetByID(_ context.Context, id string) (*domain.Payment, error) {
	if p, ok := m.payments[id]; ok {
		return p, nil
	}
	return nil, domain.ErrPaymentNotFound
}
func (m *mockPaymentRepo) GetByUserID(_ context.Context, _ string, limit, offset int) ([]*domain.Payment, int, error) {
	return nil, 0, nil
}
func (m *mockPaymentRepo) UpdateStatus(_ context.Context, id string, status domain.PaymentStatus) error {
	if p, ok := m.payments[id]; ok {
		p.Status = status
		return nil
	}
	return domain.ErrPaymentNotFound
}
func (m *mockPaymentRepo) GetGlobalCount(_ context.Context) (int, error) {
	return m.count, nil
}

type mockPaymentCache struct {
	counter int
	store   map[string]*domain.Payment
}

func newMockCache() *mockPaymentCache {
	return &mockPaymentCache{store: make(map[string]*domain.Payment)}
}
func (c *mockPaymentCache) IncrGlobalCounter(_ context.Context) (int, error) {
	c.counter++
	return c.counter, nil
}
func (c *mockPaymentCache) Set(_ context.Context, key string, p *domain.Payment, _ time.Duration) error {
	c.store[key] = p
	return nil
}
func (c *mockPaymentCache) Get(_ context.Context, key string) (*domain.Payment, error) {
	if p, ok := c.store[key]; ok {
		return p, nil
	}
	return nil, errors.New("not found")
}
func (c *mockPaymentCache) Delete(_ context.Context, key string) error {
	delete(c.store, key)
	return nil
}

type mockPublisher struct {
	events []struct{ subject string; data interface{} }
}

func (p *mockPublisher) Publish(_ context.Context, subject string, data interface{}) error {
	p.events = append(p.events, struct{ subject string; data interface{} }{subject, data})
	return nil
}

// ─── Tests ────────────────────────────────────

func newUC() (*usecase.PaymentUseCase, *mockPaymentRepo, *mockPaymentCache, *mockPublisher) {
	repo := newMockRepo()
	cache := newMockCache()
	pub := &mockPublisher{}
	uc := usecase.NewPaymentUseCase(repo, cache, pub)
	return uc, repo, cache, pub
}

// TestEveryFifthPaymentFails — каждый 5-й платёж должен вернуть ошибку
func TestEveryFifthPaymentFails(t *testing.T) {
	uc, _, cache, _ := newUC()
	ctx := context.Background()

	results := make([]error, 10)
	for i := 0; i < 10; i++ {
		_, err := uc.ProcessPayment(ctx, "order-"+string(rune('A'+i)), "user1", 5000, domain.MethodCard)
		results[i] = err
	}

	// Платежи 1,2,3,4 — успех; 5 — ошибка; 6,7,8,9 — успех; 10 — ошибка
	for i, err := range results {
		count := i + 1
		if domain.IsFailureDue(count) {
			if err != domain.ErrPaymentFailed {
				t.Errorf("payment #%d: expected ErrPaymentFailed, got %v", count, err)
			}
		} else {
			if err != nil {
				t.Errorf("payment #%d: expected success, got %v", count, err)
			}
		}
	}

	// Счётчик должен быть 10
	if cache.counter != 10 {
		t.Errorf("expected counter=10, got %d", cache.counter)
	}
}

// TestIsFailureDue — unit тест функции IsFailureDue
func TestIsFailureDue(t *testing.T) {
	cases := []struct {
		count    int
		expected bool
	}{
		{0, false},
		{1, false},
		{4, false},
		{5, true},   // 5-й = ошибка
		{6, false},
		{9, false},
		{10, true},  // 10-й = ошибка
		{15, true},  // 15-й = ошибка
		{20, true},  // 20-й = ошибка
	}

	for _, tc := range cases {
		result := domain.IsFailureDue(tc.count)
		if result != tc.expected {
			t.Errorf("IsFailureDue(%d) = %v, want %v", tc.count, result, tc.expected)
		}
	}
}

// TestProcessPaymentInvalidAmount
func TestProcessPaymentInvalidAmount(t *testing.T) {
	uc, _, _, _ := newUC()
	ctx := context.Background()

	_, err := uc.ProcessPayment(ctx, "order1", "user1", -100, domain.MethodCard)
	if err != domain.ErrInvalidAmount {
		t.Errorf("expected ErrInvalidAmount, got %v", err)
	}

	_, err = uc.ProcessPayment(ctx, "order1", "user1", 0, domain.MethodCard)
	if err != domain.ErrInvalidAmount {
		t.Errorf("expected ErrInvalidAmount for 0, got %v", err)
	}
}

// TestPaymentPublishesSuccessEvent — при успешном платеже публикуется событие
func TestPaymentPublishesSuccessEvent(t *testing.T) {
	uc, _, _, pub := newUC()
	ctx := context.Background()

	_, err := uc.ProcessPayment(ctx, "order1", "user1", 5000, domain.MethodKaspi)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(pub.events) == 0 {
		t.Fatal("expected at least 1 event to be published")
	}
	if pub.events[0].subject != domain.EventPaymentSuccess {
		t.Errorf("expected event %s, got %s", domain.EventPaymentSuccess, pub.events[0].subject)
	}
}

// TestPaymentPublishesFailedEvent — при каждом 5-м платеже публикуется событие ошибки
func TestPaymentPublishesFailedEvent(t *testing.T) {
	uc, _, cache, pub := newUC()
	ctx := context.Background()

	// Делаем 4 успешных
	cache.counter = 4
	_, err := uc.ProcessPayment(ctx, "order5", "user1", 5000, domain.MethodCard)
	if err != domain.ErrPaymentFailed {
		t.Fatalf("expected ErrPaymentFailed, got %v", err)
	}

	found := false
	for _, e := range pub.events {
		if e.subject == domain.EventPaymentFailed {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected payment.failed event to be published")
	}
}

// TestRefundAlreadyRefunded
func TestRefundAlreadyRefunded(t *testing.T) {
	uc, repo, _, _ := newUC()
	ctx := context.Background()

	// Создаём уже возвращённый платёж
	repo.payments["p1"] = &domain.Payment{
		ID: "p1", OrderID: "o1", UserID: "u1",
		Status: domain.PaymentRefunded, Amount: 1000,
	}

	err := uc.RefundPayment(ctx, "p1", "duplicate refund")
	if err != domain.ErrAlreadyRefunded {
		t.Errorf("expected ErrAlreadyRefunded, got %v", err)
	}
}
