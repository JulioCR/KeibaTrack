package netkeiba

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// Horse is a horse's profile: facts that don't change from race to race.
type Horse struct {
	ID       string
	Name     string
	NameJP   string
	Colour   string
	Sex      string
	Foaled   string // e.g. "21 MAR 2022"
	Sire     string
	SireID   string
	Dam      string
	DamSire  string
	Owner    string
	Trainer  string
	Stable   string // "Ritto" / "Miho"
	Breeder  string
	Earnings string // JRA earnings as shown, e.g. "¥1,334.95 mil"
	MajorWin string
	Record   string // as shown, e.g. "7 Wins /11 Starts [11-7-2-0]"
}

var horseHrefIDRe = regexp.MustCompile(`/db/horse/([0-9a-zA-Z]+)/?`)

func (c *Client) Horse(id string) (Horse, error) {
	body, err := c.Get("/db/horse/"+id+"/", "horse_"+id+".html")
	if err != nil {
		return Horse{}, err
	}
	h, err := ParseHorse(body)
	if err != nil {
		return Horse{}, fmt.Errorf("horse %s: %w", id, err)
	}
	h.ID = id
	return h, nil
}

// ParseHorse extracts the profile from a /db/horse/{id}/ page. ID is not on the
// page body, so callers set it.
func ParseHorse(html []byte) (Horse, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(html))
	if err != nil {
		return Horse{}, err
	}

	var h Horse
	header := doc.Find("section.ProfileHeader").First()
	h.Name = text(header.Find("h1").First())
	if h.Name == "" {
		return Horse{}, fmt.Errorf("no horse name found")
	}

	// Header spans: Japanese name (linked), colour, sex, then status labels.
	var plain []string
	header.Find(".Data > span").Each(func(_ int, s *goquery.Selection) {
		if s.HasClass("label") {
			return
		}
		if s.Find("a").Length() > 0 {
			h.NameJP = text(s)
			return
		}
		plain = append(plain, text(s))
	})
	if len(plain) > 0 {
		h.Colour = plain[0]
	}
	if len(plain) > 1 {
		h.Sex = plain[1]
	}

	// Profile table: label (th) -> value (td).
	doc.Find("#DetailTable tr").Each(func(_ int, tr *goquery.Selection) {
		th, td := text(tr.Find("th")), tr.Find("td")
		switch {
		case tr.Find("th.Sire").Length() > 0:
			h.Sire = text(td.Find("a").First())
			if href, ok := td.Find("a").First().Attr("href"); ok {
				if m := horseHrefIDRe.FindStringSubmatch(href); m != nil {
					h.SireID = m[1]
				}
			}
		case tr.Find("th.Dam").Length() > 0:
			h.Dam = text(td.Find("a").First())
			h.DamSire = text(td.Find("p a").First())
		case th == "Owner":
			h.Owner = text(td)
		case th == "Trainer":
			cell := td.Clone()
			h.Stable = text(cell.Find("span"))
			cell.Find("span").Remove()
			h.Trainer = text(cell)
		case th == "Breeder":
			h.Breeder = text(td)
		case th == "Earnings (JRA)":
			h.Earnings = text(td)
		case th == "Major Win":
			h.MajorWin = text(td)
		case th == "Foaled":
			h.Foaled = text(td)
		}
	})

	h.Record = text(doc.Find(".ResultsDetail td").First())
	h.Record = strings.Join(strings.Fields(h.Record), " ")
	return h, nil
}
