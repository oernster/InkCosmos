package application

import (
	"fmt"
	"slices"

	"inkcosmos/internal/domain/eclipses"
	"inkcosmos/internal/domain/planets"
	"inkcosmos/internal/domain/sky"
)

// EclipsesAt is where the eclipses stand: Only is 0 for all of them, else one
// more than the body chosen. From is the day the list starts on and Day that of
// the eclipse looked at, 0 for none.
type EclipsesAt struct{ Only, From, Day int }

// EclipsesPage is the list of eclipses (FR-180): Rows are all of those chosen,
// From being the first to show.
type EclipsesPage struct {
	Choices []Choice
	Rows    []EclipseRow
	From    int
	// Note says what the first shown is and which years are held.
	Note string
}

// EclipseRow is an eclipse on the list: At is its place in the catalogue.
type EclipseRow struct {
	At                     int
	Date, Kind, Body, Time string
	// Of is Body as it stands after the kind.
	Of    string
	Drawn Shadowed
}

// Shadowed is what is drawn of an eclipse at its greatest.
type Shadowed struct {
	Moon bool // the Moon in the Earth's shadow, else the Sun behind the Moon
	Kind eclipses.Kind
	// Size is how much is covered, as the domain has it.
	Size float64
	// Up is how far north of the shadow's middle the Moon is; Full and Part are
	// half the widths of the two shadows, all beside half the Moon's own width.
	Up, Full, Part float64
}

// EclipsePage is one eclipse (FR-181).
type EclipsePage struct {
	Date, Kind string
	Drawn      Shadowed
	Caption    string
	Facts      []Fact
	// Where are the parts of the world that see it; Warning is empty for the
	// Moon.
	Where   []string
	Warning string
	// Here says whether what is eclipsed is up at the reader's place, empty while
	// there is none (FR-182).
	Here string
	// Read is what the button that opens an article says.
	Read string
	Turning
}

const (
	eyes         = "Never look at the Sun without proper eclipse glasses."
	sunCaption   = "As seen where it is greatest."
	moonCaption  = "To scale: the Moon in the Earth's shadow."
	nextEclipse  = "Next one"
	allEclipses  = "All"
	universal    = " UT"
	greatestName = "Greatest at"
)

// eclipsesOf are the places of those an EclipsesAt's Only lets through.
func (d *Desk) eclipsesOf(only int) []int {
	if only == 0 {
		return d.Shadows.Of(eclipses.Bodies)
	}
	return d.Shadows.Of(eclipses.Body(only - 1))
}

// What the button that opens an article says of an eclipse with one of its own;
// of the rest, whose button opens general, by what is eclipsed.
// eclipseCredit is what NASA asks to stand with its tables, word for word.
const eclipseCredit = "Eclipse Predictions by Fred Espenak (NASA's GSFC)"

const readOne = "Read about it"

const readMany = "Read about eclipses"

var general = [eclipses.Bodies]string{"Solar eclipse", "Lunar eclipse"}

// whole names an eclipse.
func whole(e eclipses.Eclipse) string {
	return e.Kind.String() + " eclipse of " + called(e.Body.String())
}

// next is the place of the next eclipse to come.
func (d *Desk) next() int { return d.Shadows.Next(d.ports.Now()) }

func (d *Desk) usableEclipses(e EclipsesAt) EclipsesAt {
	if e.Only < 0 || e.Only > int(eclipses.Bodies) {
		e.Only = 0
	}
	if first, last := d.eclipseEnds(); e.From < first || e.From > last {
		e.From = d.Shadows.All[d.next()].Day()
	}
	if _, ok := d.Shadows.On(e.Day); !ok {
		e.Day = 0
	}
	return e
}

func (d *Desk) eclipseEnds() (first, last int) {
	return d.Shadows.All[0].Day(), d.Shadows.All[len(d.Shadows.All)-1].Day()
}

// firstShown is the row the list starts at: the first on or after its day, else
// the last there is.
func (d *Desk) firstShown(of []int) int {
	i := slices.IndexFunc(of, func(i int) bool { return d.Shadows.All[i].Day() >= d.page.Eclipses.From })
	if i < 0 {
		return len(of) - 1
	}
	return i
}

func (d *Desk) eclipsesFrom(row int) {
	of := d.eclipsesOf(d.page.Eclipses.Only)
	d.page.Eclipses.From = d.Shadows.All[of[min(max(0, row), len(of)-1)]].Day()
}

// Eclipses is the list.
func (d *Desk) Eclipses() EclipsesPage {
	at := d.page.Eclipses
	of := d.eclipsesOf(at.Only)
	p := EclipsesPage{From: d.firstShown(of)}
	for i, name := range []string{allEclipses, solTheSun, "The Moon"} {
		p.Choices = append(p.Choices, Choice{name, i == at.Only})
	}
	for _, i := range of {
		e := d.Shadows.All[i]
		p.Rows = append(p.Rows, EclipseRow{At: i, Date: dayOf(e.Date), Kind: e.Kind.String(), Body: e.Body.String(), Of: "of " + called(e.Body.String()), Time: clockOf(e.Second), Drawn: shadowed(e)})
	}
	first, last := d.Shadows.All[0].Date.Year, d.Shadows.All[len(d.Shadows.All)-1].Date.Year
	p.Note = fmt.Sprintf("%d to %d are listed.", first, last)
	if d.Shadows.All[of[p.From]].Day() == d.nextOf(of) {
		p.Note = "The next ones. " + p.Note
	}
	return p
}

// nextOf is the day of the next to come of some eclipses.
func (d *Desk) nextOf(of []int) int {
	i := max(0, slices.IndexFunc(of, func(i int) bool { return i >= d.next() }))
	return d.Shadows.All[of[i]].Day()
}

// clockOf writes a time of day in universal time to the nearest minute.
func clockOf(second int) string {
	const half, inDay = secondsPerMinute / 2, hoursPerDay * minutesPerHour
	minute := min((second+half)/secondsPerMinute, inDay-1)
	return fmt.Sprintf("%02d:%02d", minute/minutesPerHour, minute%minutesPerHour) + universal
}

// lasting writes how long something is: to the second under an hour where fine,
// else in hours and minutes.
func lasting(seconds int, fine bool) string {
	minutes, rest := seconds/secondsPerMinute, seconds%secondsPerMinute
	switch {
	case fine && minutes == 0:
		return fmt.Sprintf("%d s", rest)
	case fine:
		return fmt.Sprintf("%d min %d s", minutes, rest)
	}
	minutes = (seconds + secondsPerMinute/2) / secondsPerMinute
	if minutes < minutesPerHour {
		return fmt.Sprintf("%d min", minutes)
	}
	return fmt.Sprintf("%d h %d min", minutes/minutesPerHour, minutes%minutesPerHour)
}

func shadowed(e eclipses.Eclipse) Shadowed {
	s := Shadowed{Moon: e.Body == eclipses.Moon, Kind: e.Kind, Size: e.Size}
	if s.Moon {
		full, part := e.Shadows()
		s.Up, s.Full, s.Part = e.Gamma/eclipses.MoonWidth, full/eclipses.MoonWidth, part/eclipses.MoonWidth
	}
	return s
}

// EclipseShown is the eclipse looked at; false when there is none.
func (d *Desk) EclipseShown() (EclipsePage, bool) {
	at := d.page.Eclipses
	if at.Day == 0 {
		return EclipsePage{}, false
	}
	i, _ := d.Shadows.On(at.Day)
	e, of := d.Shadows.All[i], d.eclipsesOf(at.Only)
	p := EclipsePage{
		Date: dayOf(e.Date), Kind: whole(e), Drawn: shadowed(e), Caption: moonCaption, Read: readOne,
		Turning: turning(slices.Index(of, i), len(of)), Facts: append([]Fact{{Name: greatestName, Value: clockOf(e.Second)}}, howLong(e)...),
	}
	if !e.Told {
		p.Read = readMany
	}
	if e.Day() == d.nextOf(of) {
		p.Place = nextEclipse
	}
	days, eclipsed := e.Date.Days()+float64(e.Second)/(hoursPerDay*minutesPerHour*secondsPerMinute), sky.Sun
	if e.Body == eclipses.Moon {
		eclipsed = sky.Moon
	}
	p.Here = d.hereAt(eclipsed, days)
	if e.Body == eclipses.Moon {
		p.Where = parts("Seen from", e.Seen)
		return p, true
	}
	p.Caption, p.Warning = sunCaption, eyes
	p.Where = append(parts(e.Kind.String()+" in", e.Best), parts("Partial in", e.Seen)...)
	return p, true
}

// parts says which parts of the world see something; nothing where the tables
// name none.
func parts(how, where string) []string {
	if where == "" {
		return nil
	}
	return []string{how + ": " + where + "."}
}

// howLong is how much of an eclipse there is and for how long.
func howLong(e eclipses.Eclipse) (out []Fact) {
	add := func(name string, seconds int, fine bool) {
		if seconds > 0 {
			out = append(out, Fact{Name: name, Value: lasting(seconds, fine)})
		}
	}
	switch {
	case e.Body == eclipses.Moon && e.Kind == eclipses.Penumbral:
		add("In part shadow for", e.Outside, false)
	case e.Body == eclipses.Moon:
		add("Total for", e.Whole, false)
		name := "Partial for"
		if e.Whole > 0 {
			name = "Partial or total"
		}
		add(name, e.Inside, false)
	case e.Kind == eclipses.Partial:
		out = append(out, Fact{Name: "Covered at most", Value: figure(e.Size*percent, few) + "% of its width"})
	case e.Size < 1:
		add("A ring for", e.Longest, true)
	default:
		add("All covered for", e.Longest, true)
	}
	return out
}

const percent = 100

// eclipseArticle is the name of the article on the eclipse looked at, else of
// that on all of its body's; empty when none is looked at.
func (d *Desk) eclipseArticle() string {
	at := d.page.Eclipses
	if at.Day == 0 {
		return ""
	}
	i, _ := d.Shadows.On(at.Day)
	if e := d.Shadows.All[i]; !e.Told {
		return general[e.Body]
	}
	return ArticleOn(d.Shadows.All[i])
}

// ArticleOn is what Wikipedia calls its article on an eclipse.
func ArticleOn(e eclipses.Eclipse) string {
	month := monthNames[e.Date.Month-1]
	if e.Body == eclipses.Moon {
		return fmt.Sprintf("%s %d lunar eclipse", month, e.Date.Year)
	}
	return fmt.Sprintf("Solar eclipse of %s %d, %d", month, e.Date.Day, e.Date.Year)
}

// Of shows the eclipses of one body alone, 0 for all of them, from the same day.
func (d *Desk) Of(only int) { d.page.Eclipses.Only = only }

func (d *Desk) moveEclipses(n int) {
	at := &d.page.Eclipses
	i, _ := d.Shadows.On(at.Day)
	of := d.eclipsesOf(at.Only)
	if to := slices.Index(of, i) + n; at.Day != 0 && to >= 0 && to < len(of) {
		at.Day = d.Shadows.All[of[to]].Day()
	}
}

// leaveEclipse goes back to the list, which starts at the eclipse looked at.
func (d *Desk) leaveEclipse() {
	at := &d.page.Eclipses
	at.From, at.Day = at.Day, 0
}

func (d *Desk) heldEclipses() string {
	return fmt.Sprintf("Eclipses from %s to %s are held.", dayOf(d.Shadows.All[0].Date), dayOf(d.Shadows.All[len(d.Shadows.All)-1].Date))
}

// enterEclipses starts the list at a date entered.
func (d *Desk) enterEclipses(p Pad, date planets.Date) (Pad, bool) {
	first, last := d.eclipseEnds()
	switch day := int(date.Days()); {
	case !date.Real():
		return p.refused(notADate), false
	case day < first || day > last:
		return p.refused(d.heldEclipses()), false
	default:
		d.page.Eclipses.From = day
	}
	return p, true
}

// nameEclipses is what a bookmark of the eclipses shows.
func (d *Desk) nameEclipses(at EclipsesAt) string {
	if at.Day != 0 {
		i, _ := d.Shadows.On(at.Day)
		return whole(d.Shadows.All[i]) + ", " + shortDay(d.Shadows.All[i].Date)
	}
	i, _ := d.Shadows.On(at.From)
	return "From " + dayOf(d.Shadows.All[i].Date)
}
