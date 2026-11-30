package store

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"

	"github.com/julio/keibatrack/internal/netkeiba"
)

type Store struct{ db *sql.DB }

const schema = `
CREATE TABLE IF NOT EXISTS races (
	id         TEXT PRIMARY KEY,
	date       TEXT NOT NULL,
	venue      TEXT NOT NULL,
	number     TEXT NOT NULL,
	name       TEXT NOT NULL,
	grade      TEXT NOT NULL DEFAULT '',
	class      TEXT NOT NULL DEFAULT '',
	start_at   TEXT NOT NULL DEFAULT '',
	surface    TEXT NOT NULL DEFAULT '',
	distance   TEXT NOT NULL DEFAULT '',
	runners    TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS races_date ON races(date);

CREATE TABLE IF NOT EXISTS horses (
	id   TEXT PRIMARY KEY,
	name TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS entries (
	race_id    TEXT NOT NULL REFERENCES races(id),
	number     INTEGER NOT NULL,
	bracket    TEXT NOT NULL DEFAULT '',
	horse_id   TEXT NOT NULL DEFAULT '',
	horse_name TEXT NOT NULL,
	sex_age    TEXT NOT NULL DEFAULT '',
	weight     TEXT NOT NULL DEFAULT '',
	jockey     TEXT NOT NULL DEFAULT '',
	trainer    TEXT NOT NULL DEFAULT '',
	stable     TEXT NOT NULL DEFAULT '',
	horse_wt   TEXT NOT NULL DEFAULT '',
	odds       TEXT NOT NULL DEFAULT '',
	popularity TEXT NOT NULL DEFAULT '',
	PRIMARY KEY (race_id, number)
);
`

// Open opens (creating if needed) the SQLite database at path.
func Open(path string) (*Store, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)", path)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	s := &Store{db: db}
	if err := s.migrateHorses(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

// UpsertRaces inserts or updates races in a single transaction.
func (s *Store) UpsertRaces(races []netkeiba.Race) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO races (id, date, venue, number, name, grade, class, start_at, surface, distance, runners)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			date=excluded.date, venue=excluded.venue, number=excluded.number, name=excluded.name,
			grade=excluded.grade, class=excluded.class, start_at=excluded.start_at,
			surface=excluded.surface, distance=excluded.distance, runners=excluded.runners,
			updated_at=CURRENT_TIMESTAMP`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, r := range races {
		if _, err := stmt.Exec(r.ID, r.Date, r.Venue, r.Number, r.Name, r.Grade, r.Class,
			r.StartAt, r.Surface, r.Distance, r.Runners); err != nil {
			return err
		}
	}
	return tx.Commit()
}

const raceCols = `id, date, venue, number, name, grade, class, start_at, surface, distance, runners`

func scanRace(sc interface{ Scan(...any) error }) (netkeiba.Race, error) {
	var r netkeiba.Race
	err := sc.Scan(&r.ID, &r.Date, &r.Venue, &r.Number, &r.Name, &r.Grade, &r.Class,
		&r.StartAt, &r.Surface, &r.Distance, &r.Runners)
	return r, err
}

// RacesByDate returns the day's races ordered by venue, then by race id.
func (s *Store) RacesByDate(date string) ([]netkeiba.Race, error) {
	rows, err := s.db.Query(`SELECT `+raceCols+` FROM races WHERE date = ? ORDER BY venue, id`, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var races []netkeiba.Race
	for rows.Next() {
		r, err := scanRace(rows)
		if err != nil {
			return nil, err
		}
		races = append(races, r)
	}
	return races, rows.Err()
}

// Race returns one race, or sql.ErrNoRows if unknown.
func (s *Store) Race(id string) (netkeiba.Race, error) {
	return scanRace(s.db.QueryRow(`SELECT `+raceCols+` FROM races WHERE id = ?`, id))
}

// Dates returns all stored race days, newest first.
func (s *Store) Dates() ([]string, error) {
	rows, err := s.db.Query(`SELECT DISTINCT date FROM races ORDER BY date DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var dates []string
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			return nil, err
		}
		dates = append(dates, d)
	}
	return dates, rows.Err()
}
