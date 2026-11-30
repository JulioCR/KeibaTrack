package web

import (
	"strings"
	"time"

	"github.com/julio/keibatrack/internal/netkeiba"
)

// raceView is a race plus the presentation hints templates need.
type raceView struct {
	netkeiba.Race
	GradeClass   string // "g1", "g2", "g3", "l" or ""
	SurfaceClass string // "turf", "dirt", "jump" or ""
	State        string // "past", "next" or "" (only set when viewing today)
}

type venueGroup struct {
	Name  string
	Races []raceView
}

type dateChip struct {
	Date, Weekday, Day, Month string
	Active                    bool
}

type dayPage struct {
	Date     string
	Dates    []dateChip
	Featured *raceView
	Venues   []venueGroup
}

type racePage struct {
	raceView
	Entries []netkeiba.Entry
}

type horsePage struct {
	netkeiba.Horse
	Fetched bool // false until `keiba sync-horses` has pulled the profile
	Races   []horseRaceView
}

// horseRaceView is a race a horse is entered in, with its number, jockey and weight there.
type horseRaceView struct {
	raceView
	HorseNo, Jockey, Weight string
}

var gradeRank = map[string]int{"g1": 4, "g2": 3, "g3": 2, "l": 1}

func newRaceView(r netkeiba.Race) raceView {
	return raceView{
		Race:         r,
		GradeClass:   strings.ToLower(strings.TrimPrefix(r.Grade, "J.")),
		SurfaceClass: strings.ToLower(r.Surface),
	}
}

// buildDayPage groups races by venue (input is ordered by venue, then id),
// picks the featured race, and, when date is today in JST, marks past/next races.
func buildDayPage(date string, races []netkeiba.Race, allDates []string, now time.Time) dayPage {
	page := dayPage{Date: date}

	views := make([]raceView, len(races))
	for i, r := range races {
		views[i] = newRaceView(r)
	}
	markStates(views, date, now)

	for i := range views {
		v := views[i]
		if n := len(page.Venues); n == 0 || page.Venues[n-1].Name != v.Venue {
			page.Venues = append(page.Venues, venueGroup{Name: v.Venue})
		}
		g := &page.Venues[len(page.Venues)-1]
		g.Races = append(g.Races, v)

		// Featured: highest grade; on ties the later (bigger) race of the day.
		if rank := gradeRank[v.GradeClass]; rank > 0 {
			if page.Featured == nil || rank > gradeRank[page.Featured.GradeClass] ||
				(rank == gradeRank[page.Featured.GradeClass] && v.StartAt > page.Featured.StartAt) {
				f := v
				page.Featured = &f
			}
		}
	}

	if len(allDates) > 1 {
		for i := len(allDates) - 1; i >= 0; i-- { // allDates is newest first; show oldest first
			d := allDates[i]
			chip := dateChip{Date: d, Active: d == date}
			if t, err := time.Parse("20060102", d); err == nil {
				chip.Weekday, chip.Day, chip.Month = t.Format("Mon"), t.Format("2"), t.Format("Jan")
			}
			page.Dates = append(page.Dates, chip)
		}
	}
	return page
}

// markStates flags races that have started as "past" and the soonest upcoming ones as "next".
func markStates(views []raceView, date string, now time.Time) {
	now = now.In(jst)
	if date != now.Format("20060102") {
		return
	}
	var nextAt string
	for i := range views {
		start, err := time.ParseInLocation("20060102 15:04", date+" "+views[i].StartAt, jst)
		if err != nil {
			continue
		}
		if now.After(start) {
			views[i].State = "past"
		} else if nextAt == "" || views[i].StartAt < nextAt {
			nextAt = views[i].StartAt
		}
	}
	for i := range views {
		if views[i].State == "" && views[i].StartAt == nextAt {
			views[i].State = "next"
		}
	}
}

// sexAge turns netkeiba's "4H" style codes into "4yo horse".
func sexAge(s string) string {
	if len(s) < 2 {
		return s
	}
	kinds := map[byte]string{'H': "horse", 'M': "mare", 'C': "colt", 'F': "filly", 'G': "gelding"}
	kind, ok := kinds[s[len(s)-1]]
	if !ok {
		return s
	}
	return s[:len(s)-1] + "yo " + kind
}
