package netkeiba

import (
	"os"
	"testing"
)

func TestParseRaceList(t *testing.T) {
	html, err := os.ReadFile("../../testdata/racelist.html")
	if err != nil {
		t.Fatal(err)
	}
	races, err := ParseRaceList(html, "20261101")
	if err != nil {
		t.Fatal(err)
	}
	if len(races) != 24 {
		t.Fatalf("got %d races, want 24", len(races))
	}
	var found bool
	for _, r := range races {
		if r.ID == "202605041111" {
			found = true
			if r.Venue != "Tokyo" || r.Name != "Tenno Sho (Autumn)" || r.Grade != "G1" ||
				r.StartAt != "15:40" || r.Surface != "Turf" || r.Distance != "2000m" || r.Runners != "17" {
				t.Errorf("unexpected Tenno Sho: %+v", r)
			}
		}
	}
	if !found {
		t.Error("Tenno Sho not found")
	}

	byID := map[string]Race{}
	for _, r := range races {
		byID[r.ID] = r
	}
	if r := byID["202608041104"]; r.Surface != "Jump" || r.Distance != "2910m" {
		t.Errorf("jump race: %+v", r)
	}
	if r := byID["202608041110"]; r.Grade != "" || r.Class != "3 Win" {
		t.Errorf("Koto Stakes grade/class: %+v", r)
	}
	if r := byID["202608041111"]; r.Grade != "L" || r.Class != "" {
		t.Errorf("Mahoroba Stakes grade/class: %+v", r)
	}
}

func TestParseEntries(t *testing.T) {
	html, err := os.ReadFile("../../testdata/shutuba.html")
	if err != nil {
		t.Fatal(err)
	}
	entries, err := ParseEntries(html)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 17 {
		t.Fatalf("got %d entries, want 17", len(entries))
	}
	var got *Entry
	for i := range entries {
		if entries[i].Number == "1" {
			got = &entries[i]
		}
	}
	if got == nil {
		t.Fatal("no entry with number 1")
	}
	want := Entry{
		Bracket: "1", Number: "1", HorseID: "2022105102", Horse: "Croix du Nord",
		SexAge: "4H", Weight: "58.0", Jockey: "C.Demuro", Trainer: "T.Saito", Stable: "Ritto",
	}
	if *got != want {
		t.Errorf("got %+v\nwant %+v", *got, want)
	}
}
