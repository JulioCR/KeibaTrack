package netkeiba

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

var horseIDRe = regexp.MustCompile(`horse_id=(\d+)`)

// Entry is one horse in a race's field (shutuba).
type Entry struct {
	Bracket    string // BK
	Number     string // PP (post position / horse number)
	HorseID    string
	Horse      string
	SexAge     string // e.g. "4H" (horse), "3F" (filly), "5G" (gelding)
	Weight     string // weight carried, kg
	Jockey     string
	Trainer    string
	Stable     string // e.g. "Ritto" / "Miho"
	HorseWt    string // body weight, only after declaration
	Odds       string // empty until odds are published
	Popularity string
}

func (c *Client) Entries(raceID string) ([]Entry, error) {
	body, err := c.Get("/race/shutuba.html?race_id="+raceID, "shutuba_"+raceID+".html")
	if err != nil {
		return nil, err
	}
	return ParseEntries(body)
}

func ParseEntries(html []byte) ([]Entry, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(html))
	if err != nil {
		return nil, err
	}

	var entries []Entry
	doc.Find("tr.HorseList").Each(func(_ int, tr *goquery.Selection) {
		tds := tr.Find("td")
		e := Entry{
			Bracket:    text(tds.Eq(0)),
			Number:     text(tds.Eq(1)),
			SexAge:     text(tr.Find("dd.Age")),
			Weight:     text(tds.Eq(5)),
			Jockey:     text(tds.Eq(6)),
			HorseWt:    text(tr.Find("td.Weight")),
			Odds:       placeholder(text(tr.Find("td.Popular"))),
			Popularity: placeholder(text(tr.Find("td.Fav"))),
		}

		link := tr.Find("td.Horse_Info dt.Horse a[data-url]").First()
		e.Horse = strings.TrimSpace(strings.ReplaceAll(link.Clone().Children().Remove().End().Text(), " ", " "))
		if u, ok := link.Attr("data-url"); ok {
			if m := horseIDRe.FindStringSubmatch(u); m != nil {
				e.HorseID = m[1]
			}
		}

		trainer := tds.Eq(7).Clone()
		e.Stable = text(trainer.Find("span"))
		trainer.Find("span").Remove()
		e.Trainer = text(trainer)

		entries = append(entries, e)
	})

	if len(entries) == 0 {
		return nil, fmt.Errorf("no entries found")
	}
	return entries, nil
}

func text(s *goquery.Selection) string { return strings.TrimSpace(s.Text()) }

// placeholder turns the site's "not yet available" markers into "".
func placeholder(s string) string {
	if strings.Trim(s, "-.* ") == "" {
		return ""
	}
	return s
}
