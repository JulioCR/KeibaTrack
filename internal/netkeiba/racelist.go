package netkeiba

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// Race is one entry of a day's race card.
type Race struct {
	ID       string // e.g. "202605041111"
	Date     string // YYYYMMDD
	Venue    string // e.g. "Tokyo"
	Number   string // e.g. "R11"
	Name     string
	Grade    string // "G1", "G2", "G3", "L" (listed) or ""
	Class    string // e.g. "2 Win", "3 Win" or ""
	StartAt  string // e.g. "15:40"
	Surface  string // "Turf", "Dirt" or "Jump"
	Distance string // e.g. "2000m"
	Runners  string // e.g. "17"
}

var venues = map[string]string{
	"01": "Sapporo", "02": "Hakodate", "03": "Fukushima", "04": "Niigata",
	"05": "Tokyo", "06": "Nakayama", "07": "Chukyo", "08": "Kyoto",
	"09": "Hanshin", "10": "Kokura",
}

var (
	raceIDRe = regexp.MustCompile(`race_id=(\d{12})`)
	courseRe = regexp.MustCompile(`^([TDJ])(\d+m)$`)
	gradeRe  = regexp.MustCompile(`^(J\.)?(G[123]|L)$`)
	timeRe   = regexp.MustCompile(`^\d{1,2}:\d{2}`)
	runnerRe = regexp.MustCompile(`(\d+)\s*Rnrs`)
)

func (c *Client) RaceList(date string) ([]Race, error) {
	body, err := c.Get("/race/race_list.html?kaisai_date="+date, "racelist_"+date+".html")
	if err != nil {
		return nil, err
	}
	return ParseRaceList(body, date)
}

// ParseRaceList extracts the races held on date (YYYYMMDD) from a race_list page.
// The page embeds several days at once, each in its own .RaceListDayWrap.
func ParseRaceList(html []byte, date string) ([]Race, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(html))
	if err != nil {
		return nil, err
	}

	var races []Race
	seen := map[string]bool{}

	doc.Find(".RaceListDayWrap").Each(func(_ int, day *goquery.Selection) {
		if d, _ := day.Find("ul.jyo_tab li").First().Attr("data-kaisaidate"); d != date {
			return
		}
		day.Find(".RaceListMainArea").Each(func(_ int, s *goquery.Selection) {
			href, _ := s.Find(".RaceList_Main_Box a").First().Attr("href")
			m := raceIDRe.FindStringSubmatch(href)
			if m == nil || seen[m[1]] {
				return
			}
			seen[m[1]] = true

			r := Race{
				ID:     m[1],
				Date:   date,
				Venue:  venues[m[1][4:6]],
				Number: strings.TrimSpace(s.Find(".Race_Num").Text()),
			}
			if r.Venue == "" {
				r.Venue = m[1][4:6]
			}

			name := s.Find("dt.Race_Name")
			// The site uses one icon for both graded races and class labels.
			if label := strings.TrimSpace(name.Find(".Icon_GradeType").Text()); gradeRe.MatchString(label) {
				r.Grade = label
			} else {
				r.Class = label
			}
			name.Find("span").Remove()
			r.Name = strings.TrimSpace(name.Text())

			data := s.Find("dd.Race_Data")
			text := strings.TrimSpace(data.Text())
			if t := timeRe.FindString(text); t != "" {
				r.StartAt = t
			}
			if m := runnerRe.FindStringSubmatch(text); m != nil {
				r.Runners = m[1]
			}
			data.Find("span").Each(func(_ int, sp *goquery.Selection) {
				if cm := courseRe.FindStringSubmatch(strings.TrimSpace(sp.Text())); cm != nil {
					r.Surface = map[string]string{"T": "Turf", "D": "Dirt", "J": "Jump"}[cm[1]]
					r.Distance = cm[2]
				}
			})
			races = append(races, r)
		})
	})

	if len(races) == 0 {
		return nil, fmt.Errorf("no races found for %s", date)
	}
	return races, nil
}
