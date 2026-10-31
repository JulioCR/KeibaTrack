package store

import (
	"strconv"

	"github.com/julio/keibatrack/internal/netkeiba"
)

// ReplaceEntries swaps a race's whole field for entries in one transaction,
// so withdrawn horses disappear on re-sync.
func (s *Store) ReplaceEntries(raceID string, entries []netkeiba.Entry) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM entries WHERE race_id = ?`, raceID); err != nil {
		return err
	}
	for _, e := range entries {
		n, err := strconv.Atoi(e.Number)
		if err != nil {
			continue // no horse number yet (field not final)
		}
		if e.HorseID != "" {
			if _, err := tx.Exec(`INSERT INTO horses (id, name) VALUES (?, ?)
				ON CONFLICT(id) DO UPDATE SET name = excluded.name`, e.HorseID, e.Horse); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(`INSERT INTO entries
			(race_id, number, bracket, horse_id, horse_name, sex_age, weight, jockey, trainer, stable, horse_wt, odds, popularity)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			raceID, n, e.Bracket, e.HorseID, e.Horse, e.SexAge, e.Weight, e.Jockey, e.Trainer,
			e.Stable, e.HorseWt, e.Odds, e.Popularity); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Entries returns a race's field ordered by horse number.
func (s *Store) Entries(raceID string) ([]netkeiba.Entry, error) {
	rows, err := s.db.Query(`SELECT bracket, number, horse_id, horse_name, sex_age, weight, jockey,
		trainer, stable, horse_wt, odds, popularity
		FROM entries WHERE race_id = ? ORDER BY number`, raceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []netkeiba.Entry
	for rows.Next() {
		var e netkeiba.Entry
		var n int
		if err := rows.Scan(&e.Bracket, &n, &e.HorseID, &e.Horse, &e.SexAge, &e.Weight, &e.Jockey,
			&e.Trainer, &e.Stable, &e.HorseWt, &e.Odds, &e.Popularity); err != nil {
			return nil, err
		}
		e.Number = strconv.Itoa(n)
		out = append(out, e)
	}
	return out, rows.Err()
}
