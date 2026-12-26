// Package application is what the atlas does: what each subject's page shows and
// every way the reader changes it, the pads and lists opened over them and the
// words they say. It reaches the disk and the clock only through its ports.
package application

import (
	"fmt"
	"slices"
	"time"

	"remarkablepro-common/application/logging"

	"inkcosmos/internal/domain/cosmos"
	"inkcosmos/internal/domain/exoplanets"
	"inkcosmos/internal/domain/nebulae"
	"inkcosmos/internal/domain/passage"
	"inkcosmos/internal/domain/planets"
)

// Logger is where failures go.
type Logger = logging.Logger

// Subject is a part of the atlas with a page of its own. What is kept has its
// number, so a new one goes at the end.
type Subject int

const (
	// Front is the front page, which is no subject.
	Front Subject = iota
	History
	Solar
	Exoplanets
	Nebulae
	subjects
)

// Subjects are those with a tile on the front page (FR-001).
var Subjects = []Subject{History, Solar, Exoplanets, Nebulae}

// HistoryAt is where the cosmic history stands: Also is the second time
// compared, 0 for none.
type HistoryAt struct{ Time, Also float64 }

// SolarAt is where the Solar System stands: Also is the second date compared,
// the zero one for none.
type SolarAt struct {
	Date, Also planets.Date
	View       planets.View
	Planet     planets.Body
	Step       planets.Step
}

// ExoplanetsAt is where the exoplanets stand: From is the first planet of the
// list's page and Planet the one looked at, empty for none.
type ExoplanetsAt struct {
	Year   int
	BySize bool
	From   int
	Filter exoplanets.Filter
	Planet string
}

// Page is what is showing with where every subject was last left. A bookmark is
// one with its own subject's place alone.
type Page struct {
	Subject    Subject
	History    HistoryAt
	Solar      SolarAt
	Exoplanets ExoplanetsAt
	Nebulae    NebulaeAt
}

// alone is p with nothing of the subjects not showing.
func (p Page) alone() Page {
	one := Page{Subject: p.Subject}
	switch p.Subject {
	case History:
		one.History = p.History
	case Solar:
		one.Solar = p.Solar
	case Exoplanets:
		one.Exoplanets = p.Exoplanets
		one.Exoplanets.From = 0
	case Nebulae:
		one.Nebulae = p.Nebulae
	}
	return one
}

// State is what the atlas remembers when it is closed.
type State struct {
	Page      Page
	Bookmarks []Page
}

// Store keeps the state.
type Store interface {
	// Read is the state kept; the zero one when there is none.
	Read() (State, error)
	Write(State) error
}

// Sources are what the pages show: the model, the planets' positions, the
// catalogue, the nebulae and the words.
type Sources struct {
	Model     *cosmos.Model
	System    *planets.System
	Catalogue *exoplanets.Catalogue
	Atlas     *nebulae.Atlas
	Book      passage.Book
}

// Ports are the desk's ways out.
type Ports struct {
	Store Store
	Log   Logger
	Now   func() time.Time
}

// Desk is what is showing. Only the run loop uses it.
type Desk struct {
	Sources
	ports  Ports
	events []cosmos.Event
	charts Charts
	scale  Scale
	page   Page
	marks  []Page
}

// Open is the desk as it was left (FR-009). A state that cannot be read is
// logged and starts afresh.
func Open(from Sources, ports Ports) *Desk {
	st, err := ports.Store.Read()
	if err != nil {
		ports.Log.Printf("the last page: %v", err)
	}
	d := &Desk{Sources: from, ports: ports, events: from.Model.Events()}
	d.charts, d.scale = d.drawCharts(), d.measureScale()
	d.page = d.usable(st.Page)
	for _, m := range st.Bookmarks {
		if m.Subject > Front && m.Subject < subjects {
			d.marks = append(d.marks, d.usable(m).alone())
		}
	}
	return d
}

// usable is p with whatever does not hold replaced by where its subject opens
// the first time.
func (d *Desk) usable(p Page) Page {
	if p.Subject < Front || p.Subject >= subjects {
		p.Subject = Front
	}
	p.History, p.Solar, p.Exoplanets = d.usableHistory(p.History), d.usableSolar(p.Solar), d.usableExoplanets(p.Exoplanets)
	p.Nebulae = d.usableNebulae(p.Nebulae)
	return p
}

// save keeps the desk as it is, logging a failure.
func (d *Desk) save() error {
	err := d.ports.Store.Write(State{Page: d.page, Bookmarks: d.marks})
	if err != nil {
		d.ports.Log.Printf("keeping the page: %v", err)
	}
	return err
}

// went keeps the page reached. Losing where the reader was is told in the log
// alone: nothing they made is lost.
func (d *Desk) went() { _ = d.save() }

// Subject is the subject showing.
func (d *Desk) Subject() Subject { return d.page.Subject }

// Show goes to a subject as it was last left (FR-001).
func (d *Desk) Show(s Subject) {
	d.page.Subject = s
	d.went()
}

// Move answers the arrows by the time or the nebula shown: n is -1 for earlier
// and 1 for later. It stays where there is nothing further.
func (d *Desk) Move(n int) {
	switch d.page.Subject {
	case History:
		d.moveHistory(n)
	case Solar:
		d.moveSolar(n)
	case Exoplanets:
		d.moveExoplanets(n)
	case Nebulae:
		d.moveNebulae(n)
	}
	d.went()
}

// Comparing reports whether two times are showing.
func (d *Desk) Comparing() bool {
	return d.page.Subject == History && d.page.History.Also != 0 ||
		d.page.Subject == Solar && d.page.Solar.Also != planets.Date{}
}

// Alone goes back from two times to the first given.
func (d *Desk) Alone() {
	d.page.History.Also = 0
	d.page.Solar.Also = planets.Date{}
	d.went()
}

// Article is the title of the article about what is showing; empty when there
// is none.
func (d *Desk) Article() string { return d.passage().Article }

func (d *Desk) passage() passage.Passage {
	switch d.page.Subject {
	case History:
		return d.Book.Events[d.eventShown().Key]
	case Solar:
		return d.Book.Planets[d.page.Solar.Planet.String()]
	case Nebulae:
		if i, ok := d.Atlas.Named(d.page.Nebulae.Nebula); ok {
			return d.Atlas.All[i].Passage
		}
	}
	return passage.Passage{}
}

// Look opens the planet or the nebula in a place of its catalogue; Leave goes
// back to the list.
func (d *Desk) Look(i int) {
	if d.page.Subject == Nebulae {
		d.lookNebula(i)
	} else {
		d.lookPlanet(i)
	}
	d.went()
}

func (d *Desk) Leave() {
	if d.page.Subject == Nebulae {
		d.page.Nebulae.Nebula = ""
	} else {
		d.page.Exoplanets.Planet = ""
	}
	d.went()
}

// From turns a list or the gallery to the page starting at a row.
func (d *Desk) From(row int) {
	if d.page.Subject == Nebulae {
		d.page.Nebulae.From = row
	} else {
		d.page.Exoplanets.From = max(0, row)
	}
	d.went()
}

// Search is what a search shows: a row for each thing found; None is said in
// their place when there are none.
type Search struct {
	Title, Typed string
	Rows         []Row
	None         string
}

// Find searches the subject showing for a word starting with typed (FR-066,
// FR-068, FR-113).
func (d *Desk) Find(typed string) Search {
	s, none := Search{Title: findPlanet, Typed: typed}, "No planet or star has a word starting with %s."
	if d.page.Subject == Nebulae {
		s.Title, none = findNebula, "No nebula has a word starting with %s."
		s.Rows = d.findNebulae(typed)
	} else {
		s.Rows = d.findPlanets(typed)
	}
	if len(s.Rows) == 0 && typed != "" {
		s.None = fmt.Sprintf(none, typed)
	}
	return s
}

// Keep bookmarks the page showing (FR-006) and says what came of it (FR-007).
func (d *Desk) Keep() string {
	before, mark := d.marks, d.page.alone()
	d.marks = append([]Page{mark}, slices.DeleteFunc(slices.Clone(d.marks), func(m Page) bool { return m == mark })...)
	if d.save() != nil {
		d.marks = before
		return NoteNotKept
	}
	return NoteKept
}

// Drop removes the bookmark in place i and says so when it cannot.
func (d *Desk) Drop(i int) string {
	before := d.marks
	d.marks = slices.Delete(slices.Clone(d.marks), i, i+1)
	if d.save() != nil {
		d.marks = before
		return NoteNotKept
	}
	return ""
}

// Return shows the bookmark in place i.
func (d *Desk) Return(i int) {
	m := d.marks[i]
	d.page.Subject = m.Subject
	switch m.Subject {
	case History:
		d.page.History = m.History
	case Solar:
		d.page.Solar = m.Solar
	case Exoplanets:
		d.page.Exoplanets = m.Exoplanets
	case Nebulae:
		d.page.Nebulae = m.Nebulae
	}
	d.went()
}
