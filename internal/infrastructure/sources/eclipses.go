package sources

import (
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
	"time"

	"inkcosmos/internal/domain/eclipses"
	"inkcosmos/internal/domain/planets"
)

// Tables are the pages of NASA's tables of the eclipses of one body: Centuries
// have the figures of each, Decades the parts of the world that see it. Letter is
// what the pages of a body are called by.
type Tables struct {
	Body               eclipses.Body
	Letter             string
	Centuries, Decades [][]byte
}

// EclipseTables are those of each body with no pages yet.
func EclipseTables() []Tables {
	return []Tables{{Body: eclipses.Sun, Letter: "S"}, {Body: eclipses.Moon, Letter: "L"}}
}

// What a row of the century tables holds after its number and date, by place.
// The first eight are the same for the Sun and the Moon.
const (
	clockAt = iota
	leadAt  // how far the tables' clock is ahead of universal time, in seconds
	_
	_
	kindAt
	_
	gammaAt
	sizeAt
)

const (
	solarFields = 11 // of an eclipse with no path; one with a path says how long
	longestAt   = 12

	lunarFields = 14
	outerAt     = sizeAt
	innerAt     = 8
	outsideAt   = 9
	insideAt    = 10
	wholeAt     = 11
)

// None is what the tables write where there is no figure.
const none = "-"

var (
	tag        = regexp.MustCompile(`<[^>]*>`)
	tableRow   = regexp.MustCompile(`(?s)<tr[^>]*>(.*?)</tr>`)
	tableCell  = regexp.MustCompile(`(?s)<td[^>]*>(.*?)</td>`)
	centuryRow = regexp.MustCompile(`^\d{5} (\d{4} \w{3} \d\d) (.*)$`)
	tableDate  = regexp.MustCompile(`^\d{4} \w{3} \d\d$`)
	howLong    = regexp.MustCompile(`^(\d+)m(\d+)s$`)
)

const (
	dateForm = "2006 Jan 02"
	timeForm = dateForm + " 15:04:05"
)

// plain is a piece of a page without its tags.
func plain(page string) string {
	return strings.Join(strings.Fields(html.UnescapeString(tag.ReplaceAllString(page, " "))), " ")
}

// ReadEclipses are the eclipses of some tables.
func ReadEclipses(from ...Tables) (all []eclipses.Eclipse, err error) {
	for _, t := range from {
		some, err := t.read()
		if err != nil {
			return nil, err
		}
		all = append(all, some...)
	}
	return all, nil
}

// read joins the tables' rows by their dates. Every eclipse must be in both.
func (from Tables) read() (all []eclipses.Eclipse, err error) {
	seen := map[string]string{}
	for _, page := range from.Decades {
		for _, row := range tableRow.FindAllSubmatch(page, -1) {
			cells := tableCell.FindAllSubmatch(row[1], -1)
			if len(cells) == 0 {
				continue
			}
			if date := plain(string(cells[0][1])); tableDate.MatchString(date) {
				seen[date] = plain(string(cells[len(cells)-1][1]))
			}
		}
	}
	for _, page := range from.Centuries {
		for _, line := range strings.Split(string(page), "\n") {
			row := centuryRow.FindStringSubmatch(plain(line))
			if row == nil {
				continue
			}
			where, ok := seen[row[1]]
			if !ok {
				return nil, fmt.Errorf("%w: no parts of the world for %s", ErrSource, row[1])
			}
			delete(seen, row[1])
			e, err := oneEclipse(from.Body, row[1], strings.Fields(row[2]))
			if err == nil {
				e.Seen, e.Best, err = regions(where)
			}
			if err != nil {
				return nil, fmt.Errorf("%w: %s: %w", ErrSource, row[1], err)
			}
			all = append(all, e)
		}
	}
	if len(seen) > 0 {
		return nil, fmt.Errorf("%w: %d eclipses with no figures", ErrSource, len(seen))
	}
	return all, nil
}

func oneEclipse(body eclipses.Body, date string, f []string) (e eclipses.Eclipse, err error) {
	least := solarFields
	if body == eclipses.Moon {
		least = lunarFields
	}
	if len(f) < least {
		return e, fmt.Errorf("%d figures", len(f))
	}
	number := func(at int) float64 {
		if f[at] == none {
			return 0
		}
		v, fault := strconv.ParseFloat(f[at], 64)
		if fault != nil && err == nil {
			err = fault
		}
		return v
	}
	at, fault := time.Parse(timeForm, date+" "+f[clockAt])
	if fault != nil {
		return e, fault
	}
	at = at.Add(-time.Duration(number(leadAt)) * time.Second)
	hour, minute, second := at.Clock()
	e = eclipses.Eclipse{
		Body: body, Date: planets.DateOf(at), Gamma: number(gammaAt), Size: number(sizeAt),
		Second: int((time.Duration(hour)*time.Hour + time.Duration(minute)*time.Minute + time.Duration(second)*time.Second) / time.Second),
	}
	kinds := map[byte]eclipses.Kind{'P': eclipses.Partial, 'T': eclipses.Total, 'A': eclipses.Annular, 'H': eclipses.Hybrid}
	if body == eclipses.Moon {
		kinds = map[byte]eclipses.Kind{'P': eclipses.Partial, 'T': eclipses.Total, 'N': eclipses.Penumbral}
		seconds := func(at int) int { return int(number(at) * float64(time.Minute/time.Second)) }
		e.Outer, e.Size = number(outerAt), number(innerAt)
		e.Outside, e.Inside, e.Whole = seconds(outsideAt), seconds(insideAt), seconds(wholeAt)
	} else if len(f) > longestAt {
		if m := howLong.FindStringSubmatch(f[longestAt]); m != nil {
			minutes, _ := strconv.Atoi(m[1]) // its pattern holds digits alone
			rest, _ := strconv.Atoi(m[2])
			e.Longest = int((time.Duration(minutes)*time.Minute + time.Duration(rest)*time.Second) / time.Second)
		}
	}
	kind, ok := kinds[f[kindAt][0]]
	if !ok {
		return e, fmt.Errorf("a kind of %q", f[kindAt])
	}
	e.Kind = kind
	return e, err
}
