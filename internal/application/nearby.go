package application

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"inkcosmos/internal/domain/stars"
)

// NearbyAt is where the nearby stars stand: Far is the place of the distance
// among those offered, Steps how many steps of the arrows from today and Star the
// one told about. A Zoomed map is drawn larger about that star.
type NearbyAt struct {
	Far, Steps int
	Star       string
	Zoomed     bool
}

// The arrows move the stars by stepYears, up to mostSteps either side of today
// (FR-103).
const (
	stepYears = 1000
	mostSteps = 20
)

// dim and bright, in Suns, are where a star's dot grows.
const (
	dim    = 0.1
	bright = 2
)

// What the page of the nearby stars says.
const (
	starsTitle    = "Which star?"
	distanceName  = "Distance"
	typeName      = "Type"
	arrowsMove    = "arrows move 1,000 years"
	starsOverlap  = "Where stars overlap, a tap lists them all."
	zoomNames     = "Zoom in for every name. "
	zoomedOn      = "A tap on a star moves the map to it."
	motionUnknown = "%s has no speed listed, so it is not drawn."
	starTooFar    = "%s is further away than this map goes."
	starTooFaint  = "%s is too faint for this map."
	// SeenName is how bright a star looks from here; SeenShort is that where
	// there is less room.
	SeenName  = "Magnitude from here"
	SeenShort = "Magnitude"
	// KeyNote explains the key's letters, Centre the way the map faces.
	KeyNote = "From B, the hottest, to M, then LTY: brown dwarfs. D: white dwarf. ?: not listed."
	Centre  = "↑ centre of the Galaxy"
)

// NearbyPage is the map (FR-100, FR-104) with one star told about (FR-101).
type NearbyPage struct {
	Heading Heading
	Reaches []Choice
	// Rings are the circles about Sol by their light years; Reach is how far the
	// map goes and Larger how many times larger than that it is drawn, Sol being
	// at SolAcross and SolDown.
	Reach, Larger      float64
	SolAcross, SolDown float64
	Rings              []float64
	Stars              []MapStar
	Chosen             *MapStar // nil when it is not on the map
	Key                []SortCount
	// Names are those to write, the ones that matter most first. EveryName says
	// that each has its place, by a line to its star where it must; else those are
	// written that there is room for beside theirs.
	Names     []MapName
	EveryName bool
	// Zooms says that the map can be drawn larger and Zoomed that it is.
	Zooms, Zoomed bool

	Name, Words string
	Facts       []Fact
	Reads       bool // whether there is an article
	Listed      string
	Note        string
}

// SortCount is a sort of star with how many of it are on the map.
type SortCount struct {
	Sort  stars.Sort
	Count string
}

// spot is a star of the map: its place among all and in space.
type spot struct {
	i  int
	at stars.Vec
}

// mapped are the stars on a map, the brightest first; listed is how many there
// are however faint and left how many are not there as nobody knows where they
// went.
type mapped struct {
	spots        []spot
	listed, left int
}

func (n NearbyAt) years() float64 { return float64(n.Steps * stepYears) }

func (d *Desk) usableNearby(n NearbyAt) NearbyAt {
	if n.Far < 0 || n.Far >= len(reaches) {
		n.Far = 0
	}
	n.Steps = min(max(n.Steps, -mostSteps), mostSteps)
	n.Zoomed = n.Zoomed && reaches[n.Far].zoom > 0
	if _, ok := d.Stars.Named(n.Star); !ok {
		on := d.mapped(NearbyAt{}).spots
		first := slices.MinFunc(on, func(a, b spot) int { return cmp.Compare(a.i, b.i) })
		n.Star = d.Stars.All[first.i].Name // of all, those that seem brightest come first
	}
	return n
}

func (d *Desk) mapped(n NearbyAt) (m mapped) {
	r := reaches[n.Far]
	for _, i := range d.Stars.Neighbours {
		s := d.Stars.All[i]
		at, far, ok := s.After(n.years())
		switch {
		case ok && far <= r.far:
			m.listed++
			if s.Light >= r.least {
				m.spots = append(m.spots, spot{i, at})
			}
		case !ok && s.Away <= r.far && s.Light >= r.least:
			m.left++
		}
	}
	slices.SortStableFunc(m.spots, func(a, b spot) int { return cmp.Compare(d.Stars.All[b.i].Light, d.Stars.All[a.i].Light) })
	return m
}

// absent says why a star is not on the map; empty when it is.
func (d *Desk) absent(s stars.Star, n NearbyAt) string {
	r := reaches[n.Far]
	_, far, ok := s.After(n.years())
	switch {
	case !ok:
		return fmt.Sprintf(motionUnknown, s.Name)
	case far > r.far:
		return fmt.Sprintf(starTooFar, s.Name)
	case s.Light < r.least:
		return fmt.Sprintf(starTooFaint, s.Name)
	}
	return ""
}

// Nearby is the map of the nearby stars.
func (d *Desk) Nearby() NearbyPage {
	at := d.page.Nearby
	r, m := reaches[at.Far], d.mapped(at)
	p := NearbyPage{Heading: Heading{Big: capital(moved(at.Steps)), Small: arrowsMove, Earlier: at.Steps > -mostSteps, Later: at.Steps < mostSteps}}
	for i, o := range reaches {
		p.Reaches = append(p.Reaches, Choice{of(Count(int(o.far)), "light year"), i == at.Far})
	}
	d.drawMap(&p, at, m)
	p.Listed = m.said(r)
	d.tellStar(&p, at)
	return p
}

// said counts the stars on a map and owns to those missing (FR-104).
func (m mapped) said(r reach) string {
	out := fmt.Sprintf("%s are listed this near. The list is not complete: faint stars are missing.", of(Count(m.listed), "star"))
	if r.least > 0 {
		out = fmt.Sprintf("%s of the %s listed: a tenth as bright as Sol or more. The list is not complete.", Count(len(m.spots)), of(Count(m.listed), "star"))
	}
	if m.left > 0 {
		out += fmt.Sprintf(" Left out, as their speed is not listed: %s.", Count(m.left))
	}
	return out
}

// tellStar puts what is told of the star chosen on the page.
func (d *Desk) tellStar(p *NearbyPage, at NearbyAt) {
	i, _ := d.Stars.Named(at.Star)
	s, told := d.Stars.All[i], d.passage()
	_, short := s.Sort()
	_, far, ok := s.After(at.years())
	away, seen := NotKnown, NotKnown
	if ok {
		away = lightYears(far)
	}
	if ok && s.Lit() {
		seen = magnitude(s.Dimmed(far))
	}
	light := NotKnown
	if s.Lit() {
		light = suns(s.Light, few)
	}
	p.Name, p.Words, p.Reads = s.Full(), told.Text(), told.Article != ""
	p.Facts = []Fact{{Name: distanceName, Value: away}, {Name: typeName, Value: cmp.Or(short, NotKnown)}, {Name: SeenName, Value: seen}, {Name: lightName, Value: light}}
	p.Note = starsOverlap
	if p.Zoomed {
		p.Note = zoomedOn
	} else if p.Zooms {
		p.Note = zoomNames + p.Note
	}
	p.Note = cmp.Or(d.absent(s, at), p.Note)
}

func lightYears(v float64) string {
	if v >= million {
		return of(large(v, few), "light year")
	}
	return of(figure(v, few), "light year")
}

func magnitude(v float64) string {
	const places = 2
	return strings.Replace(strconv.FormatFloat(v, 'f', places, 64), "-", "−", 1)
}

// moved says when the map shows, some steps from today.
func moved(steps int) string {
	years := Count(max(steps, -steps)*stepYears) + " years"
	switch {
	case steps > 0:
		return "in " + years
	case steps < 0:
		return years + " ago"
	}
	return "Today"
}

// capital starts words with a capital letter.
func capital(words string) string { return strings.ToUpper(words[:1]) + words[1:] }

func (d *Desk) moveNearby(n int) {
	at := &d.page.Nearby
	at.Steps += n
	*at = d.usableNearby(*at)
}

// Reach shows the stars, else the galaxies, out to the distance in a place of
// those offered.
func (d *Desk) Reach(i int) {
	if d.page.Subject == Galaxies {
		d.reachGalaxies(i)
		return
	}
	at := &d.page.Nearby
	at.Far, at.Zoomed = i, false
}

// Which is the list of the stars touched, to choose one from.
func (d *Desk) Which(touched []int) Search {
	return Search{Title: starsTitle, Rows: d.starRows(touched)}
}

func (d *Desk) starRows(of []int) (rows []Row) {
	for _, i := range of {
		s := d.Stars.All[i]
		under := lightYears(s.Away)
		if _, short := s.Sort(); short != "" {
			under += ", type " + short
		}
		if s.Also != "" {
			under += ", " + s.Also
		}
		rows = append(rows, Row{At: i, Name: s.Full(), Under: under})
	}
	return rows
}

// lookStar tells about a star, on the map it is on or the first of the others
// that has it.
func (d *Desk) lookStar(i int) {
	at := &d.page.Nearby
	s := d.Stars.All[i]
	at.Star = s.Name
	for far := 0; far < len(reaches) && d.absent(s, *at) != ""; far++ {
		if on := (NearbyAt{Far: far, Steps: at.Steps}); d.absent(s, on) == "" {
			at.Far, at.Zoomed = far, false
		}
	}
}

// nameNearby is what a bookmark of the nearby stars shows.
func nameNearby(at NearbyAt) string {
	if at.Steps == 0 {
		return at.Star
	}
	return at.Star + ", " + moved(at.Steps)
}
