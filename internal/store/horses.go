package store

import (
	"database/sql"
	"fmt"

	"github.com/julio/keibatrack/internal/netkeiba"
)

// horseColumns are added to the horses table after its first version
// (id, name). CREATE TABLE IF NOT EXISTS won't touch an existing table, so
// migrateHorses adds whatever is missing.
var horseColumns = []struct{ name, def string }{
	{"name_jp", "TEXT NOT NULL DEFAULT ''"},
	{"colour", "TEXT NOT NULL DEFAULT ''"},
	{"sex", "TEXT NOT NULL DEFAULT ''"},
	{"foaled", "TEXT NOT NULL DEFAULT ''"},
	{"sire", "TEXT NOT NULL DEFAULT ''"},
	{"sire_id", "TEXT NOT NULL DEFAULT ''"},
	{"dam", "TEXT NOT NULL DEFAULT ''"},
	{"dam_sire", "TEXT NOT NULL DEFAULT ''"},
	{"owner", "TEXT NOT NULL DEFAULT ''"},
	{"trainer", "TEXT NOT NULL DEFAULT ''"},
	{"stable", "TEXT NOT NULL DEFAULT ''"},
	{"breeder", "TEXT NOT NULL DEFAULT ''"},
	{"earnings", "TEXT NOT NULL DEFAULT ''"},
	{"major_win", "TEXT NOT NULL DEFAULT ''"},
	{"record", "TEXT NOT NULL DEFAULT ''"},
	{"fetched_at", "TEXT"}, // NULL until the profile has been fetched
}

func (s *Store) migrateHorses() error {
	rows, err := s.db.Query(`SELECT name FROM pragma_table_info('horses')`)
	if err != nil {
		return err
	}
	have := map[string]bool{}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			rows.Close()
			return err
		}
		have[n] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	for _, c := range horseColumns {
		if have[c.name] {
			continue
		}
		if _, err := s.db.Exec(fmt.Sprintf(`ALTER TABLE horses ADD COLUMN %s %s`, c.name, c.def)); err != nil {
			return err
		}
	}
	return nil
}

// UpsertHorse saves a fetched profile and stamps fetched_at.
func (s *Store) UpsertHorse(h netkeiba.Horse) error {
	_, err := s.db.Exec(`
		INSERT INTO horses (id, name, name_jp, colour, sex, foaled, sire, sire_id, dam, dam_sire,
			owner, trainer, stable, breeder, earnings, major_win, record, fetched_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(id) DO UPDATE SET
			name=excluded.name, name_jp=excluded.name_jp, colour=excluded.colour, sex=excluded.sex,
			foaled=excluded.foaled, sire=excluded.sire, sire_id=excluded.sire_id, dam=excluded.dam,
			dam_sire=excluded.dam_sire, owner=excluded.owner, trainer=excluded.trainer,
			stable=excluded.stable, breeder=excluded.breeder, earnings=excluded.earnings,
			major_win=excluded.major_win, record=excluded.record, fetched_at=CURRENT_TIMESTAMP`,
		h.ID, h.Name, h.NameJP, h.Colour, h.Sex, h.Foaled, h.Sire, h.SireID, h.Dam, h.DamSire,
		h.Owner, h.Trainer, h.Stable, h.Breeder, h.Earnings, h.MajorWin, h.Record)
	return err
}

// Horse returns a stored profile and whether it has been fetched yet.
// sql.ErrNoRows means the horse isn't known at all.
func (s *Store) Horse(id string) (h netkeiba.Horse, fetched bool, err error) {
	var fetchedAt sql.NullString
	err = s.db.QueryRow(`SELECT id, name, name_jp, colour, sex, foaled, sire, sire_id, dam, dam_sire,
		owner, trainer, stable, breeder, earnings, major_win, record, fetched_at
		FROM horses WHERE id = ?`, id).Scan(&h.ID, &h.Name, &h.NameJP, &h.Colour, &h.Sex, &h.Foaled,
		&h.Sire, &h.SireID, &h.Dam, &h.DamSire, &h.Owner, &h.Trainer, &h.Stable, &h.Breeder,
		&h.Earnings, &h.MajorWin, &h.Record, &fetchedAt)
	return h, fetchedAt.Valid, err
}

// HorsesToFetch returns IDs of horses entered in races on or after fromDate
// (YYYYMMDD) whose profile was never fetched or is older than maxAgeHours.
func (s *Store) HorsesToFetch(fromDate string, maxAgeHours int) ([]string, error) {
	rows, err := s.db.Query(`
		SELECT DISTINCT h.id
		FROM entries e
		JOIN races r  ON r.id = e.race_id
		JOIN horses h ON h.id = e.horse_id
		WHERE r.date >= ?
		  AND (h.fetched_at IS NULL OR h.fetched_at < datetime('now', ?))
		ORDER BY h.id`, fromDate, fmt.Sprintf("-%d hours", maxAgeHours))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// HorseRaces is one upcoming/stored entry of a horse, for the horse page.
type HorseRace struct {
	netkeiba.Race
	HorseNo, Jockey, Weight string // horse number, jockey and weight carried in that race
}

// RacesOfHorse returns the stored races a horse is entered in, newest first.
func (s *Store) RacesOfHorse(horseID string) ([]HorseRace, error) {
	rows, err := s.db.Query(`
		SELECT r.id, r.date, r.venue, r.number, r.name, r.grade, r.class, r.start_at, r.surface,
		       r.distance, r.runners, e.number, e.jockey, e.weight
		FROM entries e JOIN races r ON r.id = e.race_id
		WHERE e.horse_id = ? ORDER BY r.date DESC, r.id`, horseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []HorseRace
	for rows.Next() {
		var hr HorseRace
		var no int
		if err := rows.Scan(&hr.Race.ID, &hr.Race.Date, &hr.Race.Venue, &hr.Race.Number, &hr.Race.Name,
			&hr.Race.Grade, &hr.Race.Class, &hr.Race.StartAt, &hr.Race.Surface, &hr.Race.Distance,
			&hr.Race.Runners, &no, &hr.Jockey, &hr.Weight); err != nil {
			return nil, err
		}
		hr.HorseNo = fmt.Sprint(no)
		out = append(out, hr)
	}
	return out, rows.Err()
}
