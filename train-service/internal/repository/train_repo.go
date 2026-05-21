package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"train-service/internal/domain"

	"github.com/google/uuid"
	"github.com/lib/pq"
	_ "github.com/lib/pq"
)

// ══════════════════════════════════════════════
//  TRAIN REPOSITORY — PostgreSQL
// ══════════════════════════════════════════════

type postgresTrainRepo struct {
	db *sql.DB
}

func NewPostgresTrainRepo(db *sql.DB) domain.TrainRepository {
	return &postgresTrainRepo{db: db}
}

func (r *postgresTrainRepo) GetAllStations(ctx context.Context) ([]*domain.Station, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, city, code FROM stations ORDER BY city`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var stations []*domain.Station
	for rows.Next() {
		s := &domain.Station{}
		if err := rows.Scan(&s.ID, &s.Name, &s.City, &s.Code); err != nil {
			return nil, err
		}
		stations = append(stations, s)
	}
	return stations, rows.Err()
}

func (r *postgresTrainRepo) SearchRoutes(ctx context.Context, fromID, toID, date string, passengers int) ([]*domain.Route, error) {
	// Парсим дату или берём сегодня
	var targetDate time.Time
	if date != "" {
		var err error
		targetDate, err = time.Parse("2006-01-02", date)
		if err != nil {
			targetDate = time.Now()
		}
	} else {
		targetDate = time.Now()
	}

	startOfDay := time.Date(targetDate.Year(), targetDate.Month(), targetDate.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.Add(24 * time.Hour)

	query := `
		SELECT r.id, r.departure_at, r.arrival_at, r.duration_min,
		       r.price_econom, r.price_coupe, r.price_lux,
		       t.id, t.number, t.name, t.type, t.amenities,
		       os.id, os.name, os.city, os.code,
		       ds.id, ds.name, ds.city, ds.code,
		       (SELECT COUNT(*) FROM seats s WHERE s.route_id = r.id AND s.is_occupied = false) as available
		FROM routes r
		JOIN trains t ON t.id = r.train_id
		JOIN stations os ON os.id = r.origin_id
		JOIN stations ds ON ds.id = r.destination_id
		WHERE r.origin_id = $1 AND r.destination_id = $2
		  AND r.departure_at >= $3 AND r.departure_at < $4
		ORDER BY r.departure_at`

	rows, err := r.db.QueryContext(ctx, query, fromID, toID, startOfDay, endOfDay)
	if err != nil {
		return nil, fmt.Errorf("search routes: %w", err)
	}
	defer rows.Close()

	var routes []*domain.Route
	for rows.Next() {
		rt := &domain.Route{}
		var amenities pq.StringArray
		err := rows.Scan(
			&rt.ID, &rt.DepartureAt, &rt.ArrivalAt, &rt.DurationMin,
			&rt.Prices.Econom, &rt.Prices.Coupe, &rt.Prices.Lux,
			&rt.Train.ID, &rt.Train.Number, &rt.Train.Name, &rt.Train.Type, &amenities,
			&rt.Origin.ID, &rt.Origin.Name, &rt.Origin.City, &rt.Origin.Code,
			&rt.Destination.ID, &rt.Destination.Name, &rt.Destination.City, &rt.Destination.Code,
			&rt.AvailableSeats,
		)
		if err != nil {
			return nil, err
		}
		rt.Train.Amenities = []string(amenities)
		rt.Stops, _ = r.getStops(ctx, rt.ID)
		routes = append(routes, rt)
	}
	return routes, rows.Err()
}

func (r *postgresTrainRepo) GetRouteByID(ctx context.Context, routeID string) (*domain.Route, error) {
	query := `
		SELECT r.id, r.departure_at, r.arrival_at, r.duration_min,
		       r.price_econom, r.price_coupe, r.price_lux,
		       t.id, t.number, t.name, t.type, t.amenities,
		       os.id, os.name, os.city, os.code,
		       ds.id, ds.name, ds.city, ds.code,
		       (SELECT COUNT(*) FROM seats s WHERE s.route_id = r.id AND s.is_occupied = false)
		FROM routes r
		JOIN trains t ON t.id = r.train_id
		JOIN stations os ON os.id = r.origin_id
		JOIN stations ds ON ds.id = r.destination_id
		WHERE r.id = $1`

	rt := &domain.Route{}
	var amenities pq.StringArray
	err := r.db.QueryRowContext(ctx, query, routeID).Scan(
		&rt.ID, &rt.DepartureAt, &rt.ArrivalAt, &rt.DurationMin,
		&rt.Prices.Econom, &rt.Prices.Coupe, &rt.Prices.Lux,
		&rt.Train.ID, &rt.Train.Number, &rt.Train.Name, &rt.Train.Type, &amenities,
		&rt.Origin.ID, &rt.Origin.Name, &rt.Origin.City, &rt.Origin.Code,
		&rt.Destination.ID, &rt.Destination.Name, &rt.Destination.City, &rt.Destination.Code,
		&rt.AvailableSeats,
	)
	if err == sql.ErrNoRows {
		return nil, domain.ErrRouteNotFound
	}
	if err != nil {
		return nil, err
	}
	rt.Train.Amenities = []string(amenities)
	rt.Stops, _ = r.getStops(ctx, rt.ID)
	return rt, nil
}

func (r *postgresTrainRepo) GetCarsByRoute(ctx context.Context, routeID string) ([]*domain.Car, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, route_id, number, class, amenities FROM cars WHERE route_id=$1 ORDER BY number`,
		routeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cars []*domain.Car
	for rows.Next() {
		c := &domain.Car{}
		var amenities pq.StringArray
		if err := rows.Scan(&c.ID, &c.RouteID, &c.Number, &c.Class, &amenities); err != nil {
			return nil, err
		}
		c.Amenities = []string(amenities)
		c.Seats, _ = r.getSeatsByCar(ctx, c.ID)
		cars = append(cars, c)
	}
	return cars, rows.Err()
}

func (r *postgresTrainRepo) GetSeatsByRoute(ctx context.Context, routeID string) ([]*domain.Seat, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, car_id, route_id, car_number, seat_number, class, category, is_occupied, price, position
		 FROM seats WHERE route_id=$1 ORDER BY car_number, seat_number`,
		routeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanSeats(rows)
}

func (r *postgresTrainRepo) OccupySeat(ctx context.Context, seatID string) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE seats SET is_occupied=true WHERE id=$1 AND is_occupied=false`, seatID)
	if err != nil {
		return err
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return domain.ErrSeatOccupied
	}
	return nil
}

func (r *postgresTrainRepo) ReleaseSeat(ctx context.Context, seatID string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE seats SET is_occupied=false WHERE id=$1`, seatID)
	return err
}

// ★ SeedSeatsIfEmpty — создаёт вагоны и места при первом запуске
func (r *postgresTrainRepo) SeedSeatsIfEmpty(ctx context.Context) error {
	var count int
	r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM cars`).Scan(&count)
	if count > 0 {
		return nil // уже заполнено
	}

	// Получаем все маршруты
	rows, err := r.db.QueryContext(ctx, `SELECT id, train_id, price_econom, price_coupe, price_lux FROM routes`)
	if err != nil {
		return err
	}
	defer rows.Close()

	type routeInfo struct {
		ID, TrainID            string
		PriceEconom, PriceCoupe, PriceLux float64
	}

	var routesList []routeInfo
	for rows.Next() {
		var ri routeInfo
		rows.Scan(&ri.ID, &ri.TrainID, &ri.PriceEconom, &ri.PriceCoupe, &ri.PriceLux)
		routesList = append(routesList, ri)
	}

	for _, rt := range routesList {
		// Купейные вагоны (3 вагона, 36 мест каждый, по 4 в купе)
		for carNum := 1; carNum <= 3; carNum++ {
			carID := uuid.New().String()
			carClass := domain.ClassCoupe

			// Последний вагон — люкс (если маршрут с люксом)
			if carNum == 3 && rt.PriceLux > 0 {
				carClass = domain.ClassLux
			}

			amenities := []string{"conditioner", "bio_toilet"}
			if strings.Contains(rt.TrainID, "t001") || strings.Contains(rt.TrainID, "t004") {
				amenities = append(amenities, "wifi", "charging")
			}

			_, err := r.db.ExecContext(ctx,
				`INSERT INTO cars (id, route_id, number, class, amenities) VALUES ($1,$2,$3,$4,$5)`,
				carID, rt.ID, carNum, string(carClass), pq.Array(amenities))
			if err != nil {
				return fmt.Errorf("insert car: %w", err)
			}

			// Места: 9 купе × 4 места = 36 мест
			for compartment := 1; compartment <= 9; compartment++ {
				// Определяем категорию купе
				category := domain.CategoryStandard
				if compartment == 1 {
					category = domain.CategoryDisabled
				} else if compartment == 2 && carNum == 2 {
					category = domain.CategoryWomen
				} else if compartment == 3 && carNum == 3 {
					category = domain.CategoryFamily
				}

				for seatInComp := 1; seatInComp <= 4; seatInComp++ {
					seatNum := (compartment-1)*4 + seatInComp
					position := "lower"
					if seatInComp == 2 || seatInComp == 4 {
						position = "upper"
					}

					price := rt.PriceCoupe
					if carClass == domain.ClassLux {
						price = rt.PriceLux
					}

					seatID := uuid.New().String()
					_, err := r.db.ExecContext(ctx,
						`INSERT INTO seats (id, car_id, route_id, car_number, seat_number, class, category, is_occupied, price, position)
						 VALUES ($1,$2,$3,$4,$5,$6,$7,false,$8,$9)`,
						seatID, carID, rt.ID, carNum, seatNum,
						string(carClass), string(category), price, position)
					if err != nil {
						return fmt.Errorf("insert seat: %w", err)
					}
				}
			}
		}
	}
	return nil
}

// ─── Helpers ──────────────────────────────────

func (r *postgresTrainRepo) getStops(ctx context.Context, routeID string) ([]domain.RouteStop, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT s.id, s.name, s.city, s.code,
		       COALESCE(rs.arrival_time::text, ''), COALESCE(rs.departure_time::text, ''), rs.stop_order
		FROM route_stops rs
		JOIN stations s ON s.id = rs.station_id
		WHERE rs.route_id = $1 ORDER BY rs.stop_order`, routeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var stops []domain.RouteStop
	for rows.Next() {
		var stop domain.RouteStop
		rows.Scan(&stop.Station.ID, &stop.Station.Name, &stop.Station.City, &stop.Station.Code,
			&stop.ArrivalTime, &stop.DepartureTime, &stop.StopOrder)
		stops = append(stops, stop)
	}
	return stops, nil
}

func (r *postgresTrainRepo) getSeatsByCar(ctx context.Context, carID string) ([]domain.Seat, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, car_id, route_id, car_number, seat_number, class, category, is_occupied, price, position
		 FROM seats WHERE car_id=$1 ORDER BY seat_number`, carID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	seats, err := scanSeats(rows)
	if err != nil {
		return nil, err
	}
	result := make([]domain.Seat, len(seats))
	for i, s := range seats {
		result[i] = *s
	}
	return result, nil
}

func scanSeats(rows *sql.Rows) ([]*domain.Seat, error) {
	var seats []*domain.Seat
	for rows.Next() {
		s := &domain.Seat{}
		var class, category string
		if err := rows.Scan(&s.ID, &s.CarID, &s.RouteID, &s.CarNumber, &s.SeatNumber,
			&class, &category, &s.IsOccupied, &s.Price, &s.Position); err != nil {
			return nil, err
		}
		s.Class = domain.SeatClass(class)
		s.Category = domain.SeatCategory(category)
		seats = append(seats, s)
	}
	return seats, rows.Err()
}
