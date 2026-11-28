CREATE TABLE trips (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id        INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    destination    TEXT NOT NULL,
    city           TEXT NOT NULL DEFAULT '',
    state          TEXT NOT NULL DEFAULT '',
    country        TEXT NOT NULL DEFAULT '',
    latitude       REAL NOT NULL,
    longitude      REAL NOT NULL,
    start_date     TEXT NOT NULL,
    end_date       TEXT NOT NULL,
    departure_time TEXT NOT NULL,
    status         TEXT NOT NULL,
    created_at     TEXT NOT NULL
);
CREATE INDEX idx_trips_user_id ON trips(user_id);

CREATE TABLE daily_forecasts (
    trip_id         INTEGER NOT NULL REFERENCES trips(id) ON DELETE CASCADE,
    date            TEXT NOT NULL,
    weather_code    INTEGER NOT NULL,
    temp_max        REAL NOT NULL,
    temp_min        REAL NOT NULL,
    precip_prob_max INTEGER NOT NULL,
    precip_sum      REAL NOT NULL,
    wind_speed_max  REAL NOT NULL,
    wind_gusts_max  REAL NOT NULL,
    PRIMARY KEY (trip_id, date)
);