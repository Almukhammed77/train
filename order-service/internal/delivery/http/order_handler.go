package http

import (
	"encoding/json"
	"net/http"

	"order-service/internal/domain"
	"order-service/internal/usecase"

	"github.com/gorilla/mux"
)

type OrderHandler struct { uc *usecase.OrderUseCase }

func NewOrderHandler(uc *usecase.OrderUseCase) *OrderHandler { return &OrderHandler{uc: uc} }

func (h *OrderHandler) Register(r *mux.Router) {
	r.HandleFunc("/orders/create",  h.CreateOrder).Methods("POST","OPTIONS")
	r.HandleFunc("/orders/my",      h.GetUserOrders).Methods("GET","OPTIONS")
	r.HandleFunc("/orders/{id}",    h.GetOrder).Methods("GET","OPTIONS")
	r.HandleFunc("/orders/{id}/cancel", h.CancelOrder).Methods("POST","OPTIONS")
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" { jsonErr(w, "unauthorized", 401); return }

	var req struct {
		RouteID string `json:"route_id"`
		Items   []struct {
			SeatID    string          `json:"seat_id"`
			Price     float64         `json:"price"`
			Passenger domain.Passenger `json:"passenger"`
		} `json:"items"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonErr(w, "invalid body", 400); return
	}

	items := make([]domain.TicketItem, len(req.Items))
	for i, it := range req.Items {
		items[i] = domain.TicketItem{SeatID: it.SeatID, Price: it.Price, Passenger: it.Passenger}
	}

	order, err := h.uc.CreateOrder(r.Context(), userID, req.RouteID, items)
	if err != nil { jsonErr(w, err.Error(), 400); return }
	jsonOK(w, map[string]interface{}{
		"success": true, "order_id": order.ID, "total": order.TotalAmount,
	})
}

func (h *OrderHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	o, err := h.uc.GetOrder(r.Context(), id)
	if err != nil { jsonErr(w, err.Error(), 404); return }
	jsonOK(w, o)
}

func (h *OrderHandler) GetUserOrders(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" { jsonErr(w, "unauthorized", 401); return }
	orders, err := h.uc.GetUserOrders(r.Context(), userID)
	if err != nil { jsonErr(w, err.Error(), 500); return }
	if orders == nil { orders = []*domain.Order{} }
	jsonOK(w, map[string]interface{}{"orders": orders})
}

func (h *OrderHandler) CancelOrder(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	userID := r.Header.Get("X-User-ID")
	if err := h.uc.CancelOrder(r.Context(), id, userID); err != nil {
		jsonErr(w, err.Error(), 400); return
	}
	jsonOK(w, map[string]bool{"success": true})
}

func jsonOK(w http.ResponseWriter, d interface{}) {
	w.Header().Set("Content-Type","application/json"); json.NewEncoder(w).Encode(d)
}
func jsonErr(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type","application/json"); w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]interface{}{"error":msg,"success":false})
}
