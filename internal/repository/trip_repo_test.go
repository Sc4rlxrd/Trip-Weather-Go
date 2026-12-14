package repository

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/model"
)

func newTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	return db
}

func insertUser(t *testing.T, db *sql.DB, email string) int64 {
	t.Helper()
	res, err := db.Exec(`INSERT INTO users (email, password_hash, role, created_at)
		VALUES (?, 'x', 'USER', '2026-01-01T00:00:00Z')`, email)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	return id
}

func sampleTrip(userID int64) model.Trip {
	d := func(s string) time.Time { v, _ := time.Parse(time.DateOnly, s); return v }
	return model.Trip{
		UserID: userID, Destination: "Angra dos Reis, RJ", City: "Angra dos Reis",
		State: "Rio de Janeiro", Country: "Brasil", Latitude: -23.0, Longitude: -44.3,
		StartDate: d("2026-09-25"), EndDate: d("2026-09-27"), DepartureTime: "22:00",
		Status: model.ForecastPartial,
		Forecasts: []model.DailyForecast{
			{Date: d("2026-09-25"), WeatherCode: 61, TempMax: 28.5, PrecipProbMax: 80},
		},
	}
}

func TestMigrateIsIdempotent(t *testing.T) {
	db := newTestDB(t)
	if err := Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Errorf("schema_migrations = %d linhas, want 2", n)
	}
}

func TestTripRepoIsolatesUsers(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)
	repo := NewTripRepo(db)
	alice, bob := insertUser(t, db, "alice@x.com"), insertUser(t, db, "bob@x.com")

	trip := sampleTrip(alice)
	if err := repo.Create(ctx, &trip); err != nil {
		t.Fatal(err)
	}

	got, err := repo.ListByUser(ctx, alice)
	if err != nil || len(got) != 1 {
		t.Fatalf("alice: len=%d err=%v", len(got), err)
	}
	if len(got[0].Forecasts) != 1 || got[0].Forecasts[0].TempMax != 28.5 {
		t.Errorf("forecasts = %+v", got[0].Forecasts)
	}

	if other, _ := repo.ListByUser(ctx, bob); len(other) != 0 {
		t.Errorf("bob viu %d viagens de outro usuário", len(other))
	}
	if err := repo.Delete(ctx, bob, trip.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("bob deletando viagem da alice: err = %v, want ErrNotFound", err)
	}
}

func TestTripRepoDeleteCascadesForecasts(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)
	repo := NewTripRepo(db)
	alice := insertUser(t, db, "alice@x.com")

	trip := sampleTrip(alice)
	if err := repo.Create(ctx, &trip); err != nil {
		t.Fatal(err)
	}
	if err := repo.Delete(ctx, alice, trip.ID); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM daily_forecasts`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Errorf("sobraram %d previsões órfãs (foreign_keys está ligado?)", n)
	}
}

func TestTripRepoDeleteAllByUser(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)
	repo := NewTripRepo(db)
	alice, bob := insertUser(t, db, "alice@x.com"), insertUser(t, db, "bob@x.com")

	for range 2 {
		trip := sampleTrip(alice)
		if err := repo.Create(ctx, &trip); err != nil {
			t.Fatal(err)
		}
	}
	bobTrip := sampleTrip(bob)
	if err := repo.Create(ctx, &bobTrip); err != nil {
		t.Fatal(err)
	}

	n, err := repo.DeleteAllByUser(ctx, alice)
	if err != nil || n != 2 {
		t.Fatalf("n = %d, err = %v, want 2", n, err)
	}
	if got, _ := repo.ListByUser(ctx, alice); len(got) != 0 {
		t.Errorf("alice ainda tem %d viagens", len(got))
	}
	if got, _ := repo.ListByUser(ctx, bob); len(got) != 1 {
		t.Errorf("bob deveria manter 1 viagem, tem %d", len(got))
	}
}

func TestTripRepoListActive(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)
	repo := NewTripRepo(db)
	alice, bob := insertUser(t, db, "alice@x.com"), insertUser(t, db, "bob@x.com")
	d := func(s string) time.Time { v, _ := time.Parse(time.DateOnly, s); return v }

	ended := sampleTrip(alice)
	ended.StartDate, ended.EndDate, ended.Forecasts = d("2026-01-01"), d("2026-01-03"), nil
	active := sampleTrip(bob) // 25/09 a 27/09
	for _, tr := range []*model.Trip{&ended, &active} {
		if err := repo.Create(ctx, tr); err != nil {
			t.Fatal(err)
		}
	}

	got, err := repo.ListActive(ctx, d("2026-09-26"))
	if err != nil || len(got) != 1 {
		t.Fatalf("len = %d, err = %v, want 1", len(got), err)
	}
	if got[0].UserID != bob || len(got[0].Forecasts) != 1 {
		t.Errorf("trip = %+v", got[0])
	}
}
