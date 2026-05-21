package domain

import (
	"context"
	"errors"
	"time"
)

// ══════════════════════════════════════════════
//  TRAIN SERVICE — DOMAIN
// ══════════════════════════════════════════════

var ErrRouteNotFound = errors.New("route not found")
var ErrSeatNotFound  = errors.New("seat not found")
var ErrSeatOccupied  = errors.New("seat already occupied")

// ─── Entities ─────────────────────────────────

type TrainType string
const (
	TrainTalgo TrainType = "talgo"
	TrainLux   TrainType = "lux"
	TrainCoupe TrainType = "coupe"
)

type SeatCategory string
const (
	CategoryStandard SeatCategory = "standard"
	CategoryDisabled SeatCategory = "disabled"  // для инвалидов
	CategoryWomen    SeatCategory = "women"     // женское купе
	CategoryFamily   SeatCategory = "family"    // семейное купе
)

type SeatClass string
const (
	ClassEconom SeatClass = "econom"
	ClassCoupe  SeatClass = "coupe"
	ClassLux    SeatClass = "lux"
)

type Station struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	City string `json:"city"`
	Code string `json:"code"`
}

type RouteStop struct {
	Station       Station `json:"station"`
	ArrivalTime   string  `json:"arrival_time"`
	DepartureTime string  `json:"departure_time"`
	StopOrder     int     `json:"stop_order"`
}

type Price struct {
	Econom float64 `json:"econom"`
	Coupe  float64 `json:"coupe"`
	Lux    float64 `json:"lux"`
}

type Train struct {
	ID       string    `json:"id"`
	Number   string    `json:"number"`
	Name     string    `json:"name"`
	Type     TrainType `json:"type"`
	Amenities []string  `json:"amenities"` // wifi, conditioner, bio_toilet, restaurant, charging
}

type Route struct {
	ID             string      `json:"id"`
	Train          Train       `json:"train"`
	Origin         Station     `json:"origin"`
	Destination    Station     `json:"destination"`
	Stops          []RouteStop `json:"stops"`
	DepartureAt    time.Time   `json:"departure_at"`
	ArrivalAt      time.Time   `json:"arrival_at"`
	DurationMin    int         `json:"duration_min"`
	Prices         Price       `json:"prices"`
	AvailableSeats int         `json:"available_seats"`
}

type Seat struct {
	ID         string       `json:"id"`
	CarID      string       `json:"car_id"`
	RouteID    string       `json:"route_id"`
	CarNumber  int          `json:"car_number"`
	SeatNumber int          `json:"seat_number"`
	Class      SeatClass    `json:"class"`
	Category   SeatCategory `json:"category"`
	IsOccupied bool         `json:"is_occupied"`
	Price      float64      `json:"price"`
	Position   string       `json:"position"` // upper | lower | side
}

type Car struct {
	ID        string    `json:"id"`
	RouteID   string    `json:"route_id"`
	Number    int       `json:"number"`
	Class     SeatClass `json:"class"`
	Seats     []Seat    `json:"seats"`
	Amenities []string  `json:"amenities"`
}

// ─── Repository Interface ─────────────────────

type TrainRepository interface {
	SearchRoutes(ctx context.Context, fromID, toID, date string, passengers int) ([]*Route, error)
	GetRouteByID(ctx context.Context, routeID string) (*Route, error)
	GetCarsByRoute(ctx context.Context, routeID string) ([]*Car, error)
	GetAllStations(ctx context.Context) ([]*Station, error)
	OccupySeat(ctx context.Context, seatID string) error
	ReleaseSeat(ctx context.Context, seatID string) error
	GetSeatsByRoute(ctx context.Context, routeID string) ([]*Seat, error)
	// ★ ДОБАВЛЕНО: Seed — заполняет вагоны и места если пустая БД
	SeedSeatsIfEmpty(ctx context.Context) error
}
