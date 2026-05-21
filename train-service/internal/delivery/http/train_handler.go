package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"train-service/internal/domain"

	"github.com/gorilla/mux"
)

// ══════════════════════════════════════════════
//  TRAIN SERVICE — HTTP Delivery
//  REST API для API Gateway
// ══════════════════════════════════════════════

type TrainHandler struct {
	repo domain.TrainRepository
}

func NewTrainHandler(repo domain.TrainRepository) *TrainHandler {
	return &TrainHandler{repo: repo}
}

func (h *TrainHandler) Register(r *mux.Router) {
	r.HandleFunc("/trains/routes/search", h.SearchRoutes).Methods("GET", "OPTIONS")
	r.HandleFunc("/trains/routes/{id}", h.GetRoute).Methods("GET", "OPTIONS")
	r.HandleFunc("/trains/routes/{id}/cars", h.GetCars).Methods("GET", "OPTIONS")
	r.HandleFunc("/trains/routes/{id}/seats", h.GetSeats).Methods("GET", "OPTIONS")
	r.HandleFunc("/trains/stations", h.GetStations).Methods("GET", "OPTIONS")
	// ★ ДОБАВЛЕНО: занять / освободить место (вызывается из order-service)
	r.HandleFunc("/trains/seats/{id}/occupy", h.OccupySeat).Methods("POST", "OPTIONS")
	r.HandleFunc("/trains/seats/{id}/release", h.ReleaseSeat).Methods("POST", "OPTIONS")
}

// GET /trains/routes/search?from=ast&to=alm&date=2024-05-15&passengers=2
func (h *TrainHandler) SearchRoutes(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	from := q.Get("from")
	to := q.Get("to")
	date := q.Get("date")
	passengers, _ := strconv.Atoi(q.Get("passengers"))
	if passengers == 0 {
		passengers = 1
	}

	if from == "" || to == "" {
		jsonError(w, "from and to are required", 400)
		return
	}

	routes, err := h.repo.SearchRoutes(r.Context(), from, to, date, passengers)
	if err != nil {
		jsonError(w, err.Error(), 500)
		return
	}
	if routes == nil {
		routes = []*domain.Route{}
	}
	jsonOK(w, map[string]interface{}{"routes": routes, "count": len(routes)})
}

// GET /trains/routes/:id
func (h *TrainHandler) GetRoute(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	route, err := h.repo.GetRouteByID(r.Context(), id)
	if err != nil {
		jsonError(w, err.Error(), 404)
		return
	}
	jsonOK(w, route)
}

// GET /trains/routes/:id/cars
func (h *TrainHandler) GetCars(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	cars, err := h.repo.GetCarsByRoute(r.Context(), id)
	if err != nil {
		jsonError(w, err.Error(), 500)
		return
	}
	if cars == nil {
		cars = []*domain.Car{}
	}
	jsonOK(w, map[string]interface{}{"cars": cars})
}

// GET /trains/routes/:id/seats
func (h *TrainHandler) GetSeats(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	seats, err := h.repo.GetSeatsByRoute(r.Context(), id)
	if err != nil {
		jsonError(w, err.Error(), 500)
		return
	}
	if seats == nil {
		seats = []*domain.Seat{}
	}
	jsonOK(w, map[string]interface{}{"seats": seats})
}

// GET /trains/stations
func (h *TrainHandler) GetStations(w http.ResponseWriter, r *http.Request) {
	stations, err := h.repo.GetAllStations(r.Context())
	if err != nil {
		jsonError(w, err.Error(), 500)
		return
	}
	jsonOK(w, map[string]interface{}{"stations": stations})
}

// POST /trains/seats/:id/occupy
func (h *TrainHandler) OccupySeat(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	if err := h.repo.OccupySeat(r.Context(), id); err != nil {
		jsonError(w, err.Error(), 409)
		return
	}
	jsonOK(w, map[string]bool{"success": true})
}

// POST /trains/seats/:id/release
func (h *TrainHandler) ReleaseSeat(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	if err := h.repo.ReleaseSeat(r.Context(), id); err != nil {
		jsonError(w, err.Error(), 500)
		return
	}
	jsonOK(w, map[string]bool{"success": true})
}

func jsonOK(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func jsonError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]interface{}{"error": msg, "success": false})
}
