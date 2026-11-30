package web

import (
	"database/sql"
	"embed"
	"errors"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"time"

	"github.com/julio/keibatrack/internal/store"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed static
var staticFS embed.FS

var jst = time.FixedZone("JST", 9*60*60)

type Server struct {
	store *store.Store
	tmpl  *template.Template
}

func New(s *store.Store) (*Server, error) {
	funcs := template.FuncMap{
		"longDate": func(d string) string {
			t, err := time.Parse("20060102", d)
			if err != nil {
				return d
			}
			return t.Format("Mon 2 Jan 2006")
		},
		"sexAge": sexAge,
	}
	tmpl, err := template.New("").Funcs(funcs).ParseFS(templateFS, "templates/*.html")
	if err != nil {
		return nil, err
	}
	return &Server{store: s, tmpl: tmpl}, nil
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	static, _ := fs.Sub(staticFS, "static")
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(static)))
	mux.HandleFunc("GET /{$}", s.home)
	mux.HandleFunc("GET /day/{date}", s.day)
	mux.HandleFunc("GET /race/{id}", s.race)
	mux.HandleFunc("GET /horse/{id}", s.horse)
	return mux
}

// home redirects to the next race day (today or later, in JST), or the latest stored day.
func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	dates, err := s.store.Dates()
	if err != nil {
		s.fail(w, err)
		return
	}
	if len(dates) == 0 {
		s.render(w, "empty.html", nil)
		return
	}
	today := time.Now().In(jst).Format("20060102")
	pick := dates[0]          // newest
	for _, d := range dates { // newest first, so the last d >= today is the nearest upcoming one
		if d >= today {
			pick = d
		}
	}
	http.Redirect(w, r, "/day/"+pick, http.StatusFound)
}

func (s *Server) day(w http.ResponseWriter, r *http.Request) {
	date := r.PathValue("date")
	races, err := s.store.RacesByDate(date)
	if err != nil {
		s.fail(w, err)
		return
	}
	if len(races) == 0 {
		http.NotFound(w, r)
		return
	}

	dates, err := s.store.Dates()
	if err != nil {
		s.fail(w, err)
		return
	}
	s.render(w, "day.html", buildDayPage(date, races, dates, time.Now()))
}

func (s *Server) race(w http.ResponseWriter, r *http.Request) {
	race, err := s.store.Race(r.PathValue("id"))
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	entries, err := s.store.Entries(race.ID)
	if err != nil {
		s.fail(w, err)
		return
	}
	s.render(w, "race.html", racePage{raceView: newRaceView(race), Entries: entries})
}

func (s *Server) horse(w http.ResponseWriter, r *http.Request) {
	h, fetched, err := s.store.Horse(r.PathValue("id"))
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	races, err := s.store.RacesOfHorse(h.ID)
	if err != nil {
		s.fail(w, err)
		return
	}
	page := horsePage{Horse: h, Fetched: fetched}
	for _, hr := range races {
		page.Races = append(page.Races, horseRaceView{
			raceView: newRaceView(hr.Race), HorseNo: hr.HorseNo, Jockey: hr.Jockey, Weight: hr.Weight,
		})
	}
	s.render(w, "horse.html", page)
}

func (s *Server) render(w http.ResponseWriter, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tmpl.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("render %s: %v", name, err)
	}
}

func (s *Server) fail(w http.ResponseWriter, err error) {
	log.Printf("error: %v", err)
	http.Error(w, "internal error", http.StatusInternalServerError)
}
