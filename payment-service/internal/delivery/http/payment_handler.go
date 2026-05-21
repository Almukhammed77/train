package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"payment-service/internal/domain"
	"payment-service/internal/usecase"

	"github.com/gorilla/mux"
)

// ══════════════════════════════════════════════
//  PAYMENT SERVICE — HTTP Delivery
// ══════════════════════════════════════════════

type PaymentHandler struct {
	uc *usecase.PaymentUseCase
}

func NewPaymentHandler(uc *usecase.PaymentUseCase) *PaymentHandler {
	return &PaymentHandler{uc: uc}
}

func (h *PaymentHandler) Register(r *mux.Router) {
	r.HandleFunc("/payments/process",    h.ProcessPayment).Methods("POST", "OPTIONS")
	r.HandleFunc("/payments/history",    h.GetHistory).Methods("GET", "OPTIONS")
	r.HandleFunc("/payments/{id}",       h.GetPayment).Methods("GET", "OPTIONS")
	r.HandleFunc("/payments/{id}/refund",h.RefundPayment).Methods("POST", "OPTIONS")
}

// POST /payments/process
func (h *PaymentHandler) ProcessPayment(w http.ResponseWriter, r *http.Request) {
	var req struct {
		OrderID string `json:"order_id"`
		Amount  float64 `json:"amount"`
		Method  string  `json:"method"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonErr(w, "invalid body", 400)
		return
	}

	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		jsonErr(w, "unauthorized", 401)
		return
	}

	method := domain.PaymentMethod(req.Method)
	if method == "" {
		method = domain.MethodCard
	}

	payment, err := h.uc.ProcessPayment(r.Context(), req.OrderID, userID, req.Amount, method)
	if err == domain.ErrPaymentFailed {
		// Каждый 5-й платёж — возвращаем 402 с деталями
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(402)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success":        false,
			"status":         "failed",
			"payment_id":     payment.ID,
			"transaction_no": payment.TransactionNo,
			"error":          payment.ErrorMessage,
			"payment_count":  payment.GlobalCount,
		})
		return
	}
	if err != nil {
		jsonErr(w, err.Error(), 500)
		return
	}

	jsonOK(w, map[string]interface{}{
		"success":        true,
		"status":         "success",
		"payment_id":     payment.ID,
		"transaction_no": payment.TransactionNo,
		"amount":         payment.Amount,
		"payment_count":  payment.GlobalCount,
	})
}

// GET /payments/:id
func (h *PaymentHandler) GetPayment(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	p, err := h.uc.GetPayment(r.Context(), id)
	if err != nil {
		jsonErr(w, err.Error(), 404)
		return
	}
	jsonOK(w, p)
}

// GET /payments/history?limit=20&offset=0
func (h *PaymentHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		jsonErr(w, "unauthorized", 401)
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if limit == 0 {
		limit = 20
	}

	payments, total, err := h.uc.GetHistory(r.Context(), userID, limit, offset)
	if err != nil {
		jsonErr(w, err.Error(), 500)
		return
	}
	if payments == nil {
		payments = []*domain.Payment{}
	}
	jsonOK(w, map[string]interface{}{"payments": payments, "total": total})
}

// POST /payments/:id/refund
func (h *PaymentHandler) RefundPayment(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var req struct {
		Reason string `json:"reason"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	if err := h.uc.RefundPayment(r.Context(), id, req.Reason); err != nil {
		jsonErr(w, err.Error(), 400)
		return
	}
	jsonOK(w, map[string]bool{"success": true})
}

func jsonOK(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func jsonErr(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]interface{}{"error": msg, "success": false})
}
