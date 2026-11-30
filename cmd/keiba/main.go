package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"sort"
	"time"

	"github.com/julio/keibatrack/internal/netkeiba"
	"github.com/julio/keibatrack/internal/store"
	"github.com/julio/keibatrack/internal/web"
)

const usage = `usage:
  keiba races [YYYYMMDD]    list the day's races (default 20261101)
  keiba sync [YYYYMMDD]     fetch the day's races into the database
  keiba sync-horses         fetch profiles of horses racing today or later
  keiba serve [addr]       run the website (default 127.0.0.1:8080)
  keiba entries <race_id>   list the field for a race`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	client := netkeiba.NewClient(".cache")

	var err error
	switch os.Args[1] {
	case "races":
		date := "20261101"
		if len(os.Args) > 2 {
			date = os.Args[2]
		}
		err = printRaces(client, date)
	case "sync":
		date := "20261101"
		if len(os.Args) > 2 {
			date = os.Args[2]
		}
		err = syncDay(client, date)
	case "sync-horses":
		err = syncHorses(client)
	case "serve":
		addr := "127.0.0.1:8080"
		if len(os.Args) > 2 {
			addr = os.Args[2]
		}
		err = serve(addr)
	case "entries":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, usage)
			os.Exit(2)
		}
		err = printEntries(client, os.Args[2])
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func dbPath() string {
	if p := os.Getenv("KEIBA_DB"); p != "" {
		return p
	}
	return "keiba.db"
}

func syncDay(client *netkeiba.Client, date string) error {
	races, err := client.RaceList(date)
	if err != nil {
		return err
	}
	st, err := store.Open(dbPath())
	if err != nil {
		return err
	}
	defer st.Close()
	if err := st.UpsertRaces(races); err != nil {
		return err
	}
	fmt.Printf("saved %d races for %s to %s\n", len(races), date, dbPath())

	// A failing race page shouldn't abort the whole day.
	var failed int
	for _, r := range races {
		entries, err := client.Entries(r.ID)
		if err == nil {
			err = st.ReplaceEntries(r.ID, entries)
		}
		if err != nil {
			failed++
			fmt.Fprintf(os.Stderr, "  %s %s %s: %v\n", r.Venue, r.Number, r.ID, err)
			continue
		}
		fmt.Printf("  %-6s %-4s %2d horses\n", r.Venue, r.Number, len(entries))
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d races failed", failed, len(races))
	}
	return nil
}

// syncHorses fetches profiles only for horses entered in races from today (JST)
// on, and skips profiles fetched within the last day.
func syncHorses(client *netkeiba.Client) error {
	st, err := store.Open(dbPath())
	if err != nil {
		return err
	}
	defer st.Close()

	today := time.Now().In(time.FixedZone("JST", 9*60*60)).Format("20060102")
	ids, err := st.HorsesToFetch(today, 24)
	if err != nil {
		return err
	}
	fmt.Printf("%d horses to fetch (races from %s)\n", len(ids), today)

	var failed int
	for i, id := range ids {
		h, err := client.Horse(id)
		if err == nil {
			err = st.UpsertHorse(h)
		}
		if err != nil {
			failed++
			fmt.Fprintf(os.Stderr, "  %s: %v\n", id, err)
			continue
		}
		fmt.Printf("  [%d/%d] %s (%s x %s)\n", i+1, len(ids), h.Name, h.Sire, h.Dam)
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d horses failed", failed, len(ids))
	}
	return nil
}

func serve(addr string) error {
	st, err := store.Open(dbPath())
	if err != nil {
		return err
	}
	defer st.Close()
	srv, err := web.New(st)
	if err != nil {
		return err
	}
	log.Printf("listening on http://%s", addr)
	return http.ListenAndServe(addr, srv.Handler())
}

func printRaces(client *netkeiba.Client, date string) error {
	races, err := client.RaceList(date)
	if err != nil {
		return err
	}

	// Group by venue, keeping races in numeric order within each.
	byVenue := map[string][]netkeiba.Race{}
	for _, r := range races {
		byVenue[r.Venue] = append(byVenue[r.Venue], r)
	}
	var names []string
	for v := range byVenue {
		names = append(names, v)
	}
	sort.Strings(names)

	fmt.Printf("Races on %s\n", date)
	for _, v := range names {
		rs := byVenue[v]
		sort.Slice(rs, func(i, j int) bool { return rs[i].ID < rs[j].ID })
		fmt.Printf("\n== %s ==\n", v)
		for _, r := range rs {
			fmt.Printf("%-4s %-5s %-6s %-5s %-28s %-3s %s runners  [%s]\n",
				r.Number, r.StartAt, r.Surface, r.Distance, r.Name, r.Grade, r.Runners, r.ID)
		}
	}
	return nil
}

func printEntries(client *netkeiba.Client, raceID string) error {
	entries, err := client.Entries(raceID)
	if err != nil {
		return err
	}
	sort.Slice(entries, func(i, j int) bool { return atoi(entries[i].Number) < atoi(entries[j].Number) })

	fmt.Printf("Race %s: %d entries\n\n", raceID, len(entries))
	fmt.Printf("%-3s %-3s %-24s %-4s %-5s %-14s %-12s %-8s %s\n",
		"BK", "No", "Horse", "S/A", "Wgt", "Jockey", "Trainer", "Stable", "Odds")
	for _, e := range entries {
		fmt.Printf("%-3s %-3s %-24s %-4s %-5s %-14s %-12s %-8s %s\n",
			e.Bracket, e.Number, e.Horse, e.SexAge, e.Weight, e.Jockey, e.Trainer, e.Stable, orDash(e.Odds))
	}
	return nil
}

func atoi(s string) int {
	n := 0
	fmt.Sscanf(s, "%d", &n)
	return n
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
