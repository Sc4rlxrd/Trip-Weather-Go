package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/model"
)

var ErrNotFound = errors.New("repository: not found")

type TripRepo struct{ db *sql.DB }

func NewTripRepo(db *sql.DB) *TripRepo { return &TripRepo{db: db} }

const tripColumns = `id, user_id, destination, city, state, country,
	latitude, longitude, start_date, end_date, departure_time, status`

func (r *TripRepo) Create(ctx context.Context, t *model.Trip) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `INSERT INTO trips
		(user_id, destination, city, state, country, latitude, longitude,
		 start_date, end_date, departure_time, status, created_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
		t.UserID, t.Destination, t.City, t.State, t.Country, t.Latitude, t.Longitude,
		t.StartDate.Format(time.DateOnly), t.EndDate.Format(time.DateOnly),
		t.DepartureTime, string(t.Status), time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("insert trip: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	if err := insertForecasts(ctx, tx, id, t.Forecasts); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	t.ID = id
	return nil
}

func (r *TripRepo) ListByUser(ctx context.Context, userID int64) ([]model.Trip, error) {
	return r.list(ctx, `user_id = ?`, userID)
}

// ListActive devolve as viagens que ainda não terminaram, de todos os usuários (uso do scheduler).
func (r *TripRepo) ListActive(ctx context.Context, today time.Time) ([]model.Trip, error) {
	return r.list(ctx, `end_date >= ?`, today.Format(time.DateOnly))
}

// list carrega viagens e previsões em duas queries. `where` é sempre uma constante
// interna, nunca entrada do usuário; o valor vai por parâmetro.
func (r *TripRepo) list(ctx context.Context, where string, arg any) ([]model.Trip, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+tripColumns+` FROM trips WHERE `+where+` ORDER BY start_date, id`, arg)
	if err != nil {
		return nil, err
	}
	trips, err := scanTrips(rows) // fecha rows antes da próxima query
	if err != nil || len(trips) == 0 {
		return trips, err
	}

	frows, err := r.db.QueryContext(ctx, `SELECT trip_id, date, weather_code, temp_max, temp_min,
		precip_prob_max, precip_sum, wind_speed_max, wind_gusts_max
		FROM daily_forecasts
		WHERE trip_id IN (SELECT id FROM trips WHERE `+where+`)
		ORDER BY trip_id, date`, arg)
	if err != nil {
		return nil, err
	}
	defer frows.Close()

	byID := make(map[int64]*model.Trip, len(trips))
	for i := range trips {
		byID[trips[i].ID] = &trips[i]
	}
	for frows.Next() {
		var tripID int64
		var date string
		var f model.DailyForecast
		if err := frows.Scan(&tripID, &date, &f.WeatherCode, &f.TempMax, &f.TempMin,
			&f.PrecipProbMax, &f.PrecipSum, &f.WindSpeedMax, &f.WindGustsMax); err != nil {
			return nil, err
		}
		if f.Date, err = time.Parse(time.DateOnly, date); err != nil {
			return nil, err
		}
		if t := byID[tripID]; t != nil {
			t.Forecasts = append(t.Forecasts, f)
		}
	}
	return trips, frows.Err()
}

// Delete só remove se a viagem for do usuário; senão devolve ErrNotFound (o handler responde 404).
func (r *TripRepo) Delete(ctx context.Context, userID, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM trips WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// ReplaceForecasts é o caminho do scheduler: atua por tripID, sem filtro de usuário.
func (r *TripRepo) ReplaceForecasts(ctx context.Context, tripID int64,
	status model.ForecastStatus, forecasts []model.DailyForecast) error {

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `UPDATE trips SET status = ? WHERE id = ?`, string(status), tripID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM daily_forecasts WHERE trip_id = ?`, tripID); err != nil {
		return err
	}
	if err := insertForecasts(ctx, tx, tripID, forecasts); err != nil {
		return err
	}
	return tx.Commit()
}

func insertForecasts(ctx context.Context, tx *sql.Tx, tripID int64, forecasts []model.DailyForecast) error {
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO daily_forecasts
		(trip_id, date, weather_code, temp_max, temp_min, precip_prob_max,
		 precip_sum, wind_speed_max, wind_gusts_max) VALUES (?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, f := range forecasts {
		if _, err := stmt.ExecContext(ctx, tripID, f.Date.Format(time.DateOnly), f.WeatherCode,
			f.TempMax, f.TempMin, f.PrecipProbMax, f.PrecipSum, f.WindSpeedMax, f.WindGustsMax); err != nil {
			return fmt.Errorf("insert forecast %s: %w", f.Date.Format(time.DateOnly), err)
		}
	}
	return nil
}

func scanTrips(rows *sql.Rows) ([]model.Trip, error) {
	defer rows.Close()
	var trips []model.Trip
	for rows.Next() {
		var t model.Trip
		var start, end, status string
		if err := rows.Scan(&t.ID, &t.UserID, &t.Destination, &t.City, &t.State, &t.Country,
			&t.Latitude, &t.Longitude, &start, &end, &t.DepartureTime, &status); err != nil {
			return nil, err
		}
		var err error
		if t.StartDate, err = time.Parse(time.DateOnly, start); err != nil {
			return nil, err
		}
		if t.EndDate, err = time.Parse(time.DateOnly, end); err != nil {
			return nil, err
		}
		t.Status = model.ForecastStatus(status)
		trips = append(trips, t)
	}
	return trips, rows.Err()
}

// DeleteAllByUser é ação de admin: remove todas as viagens do usuário e devolve quantas eram.
func (r *TripRepo) DeleteAllByUser(ctx context.Context, userID int64) (int64, error) {
	res, err := r.db.ExecContext(ctx, `DELETE FROM trips WHERE user_id = ?`, userID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (r *TripRepo) CountByUser(ctx context.Context, userID int64) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM trips WHERE user_id = ?`, userID).Scan(&n)
	return n, err
}
