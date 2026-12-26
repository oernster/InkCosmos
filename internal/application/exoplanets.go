package application

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"inkcosmos/internal/domain/exoplanets"
)

// ExoplanetsPage is the catalogue at the end of a year.
type ExoplanetsPage struct {
	Heading Heading
	// BySize says which chart is showing: Dots, else Bars.
	BySize bool
	Bars   Bars
	Dots   Dots
	// Chosen names what the filter lets through, empty for everything.
	Chosen string
	// Title says how many were found in the year; Rows are they, From the first
	// of those to show; None is said when there are none.
	Title string
	Rows  []Row
	From  int
	None  string
}

// Bars is the chart of planets found each year (FR-060): Counts from the year
// First on, with the year marked and the top of the scale with its ticks.
type Bars struct {
	First, Year int
	Counts      []exoplanets.Count
	Top, Each   int
}

// Dots is the chart of width and orbit (FR-062), its places 0 to 1 along and
// up. Marks are the Earth and Jupiter.
type Dots struct {
	Scale Scale
	Dots  []Dot
	Marks []Mark
	// Said tells how many are drawn and how many are not.
	Said string
}

// Dot is a planet on the chart.
type Dot struct {
	X, Y float64
	Way  exoplanets.Way
}

// Mark is a planet of our own on it.
type Mark struct {
	Name string
	X, Y float64
}

// Scale is a chart's two axes, each over whole tens of times: their first and
// last powers of ten, with the ticks written along them.
type Scale struct {
	fromX, toX, fromY, toY float64
	Along, Up              []Tick
}

// Row is a line of a list. At is what it stands for; Removable rows carry a
// cross.
type Row struct {
	At          int
	Name, Under string
	Removable   bool
}

// The Earth and Jupiter by width in Earths and period in days: Jupiter's
// width at its equator beside the Earth's at its own.
var ours = []struct {
	name          string
	width, period float64
}{{"Earth", 1, daysPerYear}, {"Jupiter", 11.21, 4332.6}}

// measureScale fits the chart's axes to every planet that can be drawn on it.
func (d *Desk) measureScale() Scale {
	drawn, _ := d.Catalogue.Placed(d.Catalogue.Last, exoplanets.Filter{})
	// Our own two are always on it.
	leastX, mostX, leastY, mostY := ours[0].period, ours[1].period, ours[0].width, ours[1].width
	for _, i := range drawn {
		p := d.Catalogue.Planets[i]
		leastX, mostX = min(leastX, p.Period.Value), max(mostX, p.Period.Value)
		leastY, mostY = min(leastY, p.Width.Value), max(mostY, p.Width.Value)
	}
	s := Scale{
		fromX: math.Floor(math.Log10(leastX)), toX: math.Ceil(math.Log10(mostX)),
		fromY: math.Floor(math.Log10(leastY)), toY: math.Ceil(math.Log10(mostY)),
	}
	s.Along, s.Up = ticks(s.fromX, s.toX), ticks(s.fromY, s.toY)
	return s
}

// ticks are the powers of ten from one to another, thinned until no more than
// so many are left.
func ticks(from, to float64) []Tick {
	const atMost = 6
	step := math.Ceil((to - from) / atMost)
	var out []Tick
	for power := from; power <= to; power += step {
		out = append(out, Tick{large(math.Pow(10, power), few), (power - from) / (to - from)})
	}
	return out
}

// place is where a period and a width are on the chart.
func (s Scale) place(period, width float64) (x, y float64) {
	return (math.Log10(period) - s.fromX) / (s.toX - s.fromX), (math.Log10(width) - s.fromY) / (s.toY - s.fromY)
}

func (d *Desk) usableExoplanets(e ExoplanetsAt) ExoplanetsAt {
	if !d.Catalogue.Holds(e.Year) {
		return ExoplanetsAt{Year: d.Catalogue.Last}
	}
	e.Filter = e.Filter.Usable()
	if _, ok := d.Catalogue.Named(e.Planet); !ok {
		e.Planet = ""
	}
	e.From = max(0, e.From)
	return e
}

// moveExoplanets goes a year on, whatever is known of any one planet.
func (d *Desk) moveExoplanets(n int) { d.year(d.page.Exoplanets.Year + n) }

func (d *Desk) year(y int) {
	if d.Catalogue.Holds(y) {
		d.page.Exoplanets.Year, d.page.Exoplanets.From, d.page.Exoplanets.Planet = y, 0, ""
	}
}

// Year goes to a year of the catalogue.
func (d *Desk) Year(y int) {
	d.year(y)
	d.went()
}

// BySize shows the chart of width and orbit, else that of each year.
func (d *Desk) BySize(on bool) {
	d.page.Exoplanets.BySize = on
	d.went()
}

// From turns the list to the page starting at a row.
func (d *Desk) From(row int) {
	d.page.Exoplanets.From = max(0, row)
	d.went()
}

// Exoplanets is the exoplanets' page (FR-060 to FR-063).
func (d *Desk) Exoplanets() ExoplanetsPage {
	e, c := d.page.Exoplanets, d.Catalogue
	found := c.Found(e.Year, e.Filter)
	p := ExoplanetsPage{
		Heading: Heading{
			Big: strconv.Itoa(e.Year), Small: Count(len(c.Known(e.Year, e.Filter))) + " known by then",
			Earlier: c.Holds(e.Year - 1), Later: c.Holds(e.Year + 1),
		},
		BySize: e.BySize, Chosen: chosen(e.Filter),
		Title: fmt.Sprintf("%s found in %d", Count(len(found)), e.Year), From: min(e.From, max(0, len(found)-1)),
	}
	if e.BySize {
		p.Dots = d.dots(e)
	} else {
		p.Bars = d.bars(e)
	}
	for _, i := range found {
		p.Rows = append(p.Rows, d.row(i, d.away(i)))
	}
	if len(found) == 0 {
		p.None = fmt.Sprintf("No planet found in %d is listed", e.Year)
		if p.Chosen != "" {
			p.None += " among those chosen"
		}
		p.None += "."
	}
	return p
}

// bars are the counts with a scale of at most so many ticks above its foot.
func (d *Desk) bars(e ExoplanetsAt) Bars {
	const most = 5
	b := Bars{First: d.Catalogue.First, Year: e.Year, Counts: d.Catalogue.Years(e.Filter)}
	tallest := 1
	for _, n := range b.Counts {
		tallest = max(tallest, n.Total())
	}
	for ten := 1; b.Each == 0; ten *= 10 {
		for _, times := range []int{1, 2, 4, 5} {
			if b.Each == 0 && ten*times*most >= tallest {
				b.Each = ten * times
			}
		}
	}
	b.Top = (tallest + b.Each - 1) / b.Each * b.Each
	return b
}

func (d *Desk) dots(e ExoplanetsAt) Dots {
	drawn, without := d.Catalogue.Placed(e.Year, e.Filter)
	out := Dots{Scale: d.scale, Said: fmt.Sprintf("%s drawn; %s left out, their width or year not known.", Count(len(drawn)), Count(without))}
	for _, i := range drawn {
		p := d.Catalogue.Planets[i]
		x, y := d.scale.place(p.Period.Value, p.Width.Value)
		out.Dots = append(out.Dots, Dot{x, y, p.Way})
	}
	for _, o := range ours {
		x, y := d.scale.place(o.period, o.width)
		out.Marks = append(out.Marks, Mark{o.name, x, y})
	}
	return out
}

// away says how far a planet is.
func (d *Desk) away(i int) string {
	value, _ := measured(d.Catalogue.Planets[i].Distance, inLightYears)
	if value == NotKnown {
		return "distance " + NotKnown
	}
	return value + " away"
}

// row is a planet's line in a list: one that is disputed says so (FR-065).
func (d *Desk) row(i int, under string) Row {
	p := d.Catalogue.Planets[i]
	if p.Disputed {
		under = disputed + ", " + under
	}
	return Row{At: i, Name: p.Name, Under: under}
}

// Find are the planets typed finds (FR-066) and what is said when it finds none
// (FR-068).
func (d *Desk) Find(typed string) (rows []Row, none string) {
	for _, i := range d.Catalogue.Find(typed) {
		p := d.Catalogue.Planets[i]
		rows = append(rows, d.row(i, fmt.Sprintf("of %s, %d", p.Star, p.Year)))
	}
	if len(rows) == 0 && typed != "" {
		none = fmt.Sprintf("No planet or star has a word starting with %s.", typed)
	}
	return rows, none
}

// The parts of the filter in order (FR-067), as Group's place among them.
const (
	byWay = iota
	byWidth
	byDistance
)

// Group is one question of the filter: On is the answer chosen.
type Group struct {
	Title  string
	Labels []string
	On     int
}

// WayNames are how the charts name the ways of finding.
var WayNames = [exoplanets.Ways]string{"Transit", "Radial velocity", "Microlensing", "Imaging", "Other"}

// Choices are the filter's page: its questions and the words of the button that
// applies the answers; None stands in its place when no planet is like that.
type Choices struct {
	Groups      []Group
	Apply, None string
}

// Filter is what the charts and lists let through.
func (d *Desk) Filter() exoplanets.Filter { return d.page.Exoplanets.Filter }

// Choices are the filter's page with f chosen, which changes nothing until it
// is applied.
func (d *Desk) Choices(f exoplanets.Filter) Choices {
	c := Choices{Groups: groups(f)}
	switch n := len(d.Catalogue.Known(d.Catalogue.Last, f)); n {
	case 0:
		c.None = NoneLikeThat
	case 1:
		c.Apply = "Apply filter: shows 1 planet"
	default:
		c.Apply = fmt.Sprintf("Apply filter: shows %s planets", Count(n))
	}
	return c
}

func groups(f exoplanets.Filter) []Group {
	return []Group{
		byWay:   {"How it was found", append([]string{"Any way"}, WayNames[:]...), f.Way},
		byWidth: {"How wide it is, beside the Earth", []string{"Any width", "Under 1.5", "1.5 to 4", "Over 4"}, f.Width},
		byDistance: {"How far away it is, in light years", []string{
			"Any distance", fmt.Sprintf("Within %d", exoplanets.NearYears), fmt.Sprintf("Within %d", exoplanets.FarYears),
		}, f.Distance},
	}
}

// Answer is f with a question of the filter answered.
func Answer(f exoplanets.Filter, group, answer int) exoplanets.Filter {
	switch group {
	case byWay:
		f.Way = answer
	case byWidth:
		f.Width = answer
	case byDistance:
		f.Distance = answer
	}
	return f
}

// Only applies f and leaves the planet looked at, since what is chosen shows on
// the charts and lists.
func (d *Desk) Only(f exoplanets.Filter) {
	e := &d.page.Exoplanets
	e.Filter, e.From, e.Planet = f, 0, ""
	d.went()
}

// chosen names what a filter lets through.
func chosen(f exoplanets.Filter) string {
	var said []string
	if f.Way > 0 {
		said = append(said, "found by "+strings.ToLower(WayNames[f.Way-1]))
	}
	if f.Width > 0 {
		said = append(said, [exoplanets.WidthChoices]string{
			exoplanets.SmallWidth: "under 1.5 Earths wide", exoplanets.MiddleWidth: "1.5 to 4 Earths wide", exoplanets.LargeWidth: "over 4 Earths wide",
		}[f.Width])
	}
	if f.Distance > 0 {
		within := [exoplanets.DistanceChoices]int{exoplanets.Near: exoplanets.NearYears, exoplanets.Nearer: exoplanets.FarYears}[f.Distance]
		said = append(said, fmt.Sprintf("within %d light years", within))
	}
	if len(said) == 0 {
		return ""
	}
	return "Only those " + strings.Join(said, ", ")
}
