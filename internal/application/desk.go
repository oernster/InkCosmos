// Package application is what the atlas does: what each subject's page shows and
// every way the reader changes it, the pads and lists opened over them and the
// words they say. It reaches the disk and the clock only through its ports.
package application

import (
	"fmt"
	"slices"
	"time"

	"remarkablepro-common/application/logging"

	"inkcosmos/internal/domain/cities"
	"inkcosmos/internal/domain/cosmos"
	"inkcosmos/internal/domain/eclipses"
	"inkcosmos/internal/domain/exoplanets"
	"inkcosmos/internal/domain/galaxies"
	"inkcosmos/internal/domain/gallery"
	"inkcosmos/internal/domain/lives"
	"inkcosmos/internal/domain/passage"
	"inkcosmos/internal/domain/planets"
	"inkcosmos/internal/domain/sky"
	"inkcosmos/internal/domain/stars"
)

// Logger is where failures go.
type Logger = logging.Logger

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

// State is what the atlas remembers when it is closed.
type State struct {
	Bookmarks []Page
	Place     Place
}

// Store keeps the state.
type Store interface {
	// Read is the state kept; the zero one when there is none.
	Read() (State, error)
	Write(State) error
}

// Sources are what the pages show: the model, the planets' positions, the
// catalogue, the photographs of nebulae, of galaxies and of what is at the centre
// of galaxies, the survey of galaxies, the stars with the guide to their kinds,
// the lives of stars, the eclipses, the cities, the stars drawn on the sky and the
// words.
type Sources struct {
	Model     *cosmos.Model
	System    *planets.System
	Catalogue *exoplanets.Catalogue
	Nebulae   *gallery.Atlas
	Galaxies  *gallery.Atlas
	Centres   *gallery.Atlas
	Survey    galaxies.Survey
	Stars     *stars.Catalogue
	Guide     stars.Guide
	Tracks    *lives.Tracks
	Shadows   *eclipses.Catalogue
	Cities    *cities.Atlas
	Night     []sky.Star
	Book      passage.Book
}

// Ports are the desk's ways out. Zone is a time zone by its name.
type Ports struct {
	Store Store
	Log   Logger
	Now   func() time.Time
	Zone  func(name string) (*time.Location, error)
}

// Desk is what is showing. Only the run loop uses it.
type Desk struct {
	Sources
	ports  Ports
	events []cosmos.Event
	ahead  []cosmos.Coming
	charts Charts
	scale  Scale
	page   Page
	marks  []Page
	// place is where the reader is and zone the clock there; nil while there is no
	// place.
	place Place
	zone  *time.Location
	// strips are what each strip of galaxies has on its map, once it has been
	// shown.
	strips [][]MapDot
	// running says that the Solar System's date is moving by itself.
	running bool
}

// Open is the desk on the front page with every subject as it first shows
// (FR-009), the bookmarks and the place. A state that cannot be read is logged and
// leaves none of them.
func Open(from Sources, ports Ports) *Desk {
	st, err := ports.Store.Read()
	if err != nil {
		ports.Log.Printf("the bookmarks and the place: %v", err)
	}
	d := &Desk{Sources: from, ports: ports, events: from.Model.Events(), ahead: cosmos.Comings(), strips: make([][]MapDot, len(galaxies.Strips)), place: st.Place}
	d.charts, d.scale = d.drawCharts(), d.measureScale()
	if d.zone = d.zoneOf(st.Place); d.zone == nil {
		d.place = Place{}
	}
	d.page = d.usable(Page{})
	for _, m := range st.Bookmarks {
		if m.Subject > Front && m.Subject < subjects {
			d.marks = append(d.marks, d.usable(m).alone())
		}
	}
	return d
}

// save keeps the bookmarks and the place, logging a failure.
func (d *Desk) save() error {
	err := d.ports.Store.Write(State{Bookmarks: d.marks, Place: d.place})
	if err != nil {
		d.ports.Log.Printf("keeping the bookmarks and the place: %v", err)
	}
	return err
}

// Subject is the subject showing.
func (d *Desk) Subject() Subject { return d.page.Subject }

// Show goes to a subject as it was last left since the atlas opened (FR-001).
func (d *Desk) Show(s Subject) { d.page.Subject = s }

// Move answers the arrows by the time or the thing shown: n is -1 for earlier
// and 1 for later. It stays where there is nothing further.
func (d *Desk) Move(n int) {
	switch d.page.Subject {
	case History:
		d.moveHistory(n)
	case Solar:
		d.moveSolar(n)
	case Exoplanets:
		d.moveExoplanets(n)
	case Nebulae, Galaxies:
		d.moveGallery(n)
	case Kinds:
		d.moveKinds(n)
	case Lives:
		d.moveLives(n)
	case Nearby:
		d.moveNearby(n)
	case Future:
		d.moveFuture(n)
	case Eclipses:
		d.moveEclipses(n)
	case Sky:
		d.moveSky(n)
	}
}

// Comparing reports whether two times or two stars are showing.
func (d *Desk) Comparing() bool {
	return d.page.Subject == History && d.page.History.Also != 0 ||
		d.page.Subject == Solar && d.page.Solar.Also != planets.Date{} ||
		d.page.Subject == Lives && d.page.Lives.Also != 0
}

// Alone goes back from two times or stars to the first given.
func (d *Desk) Alone() {
	d.page.History.Also = 0
	d.page.Solar.Also = planets.Date{}
	d.aloneLives()
}

// Article is the title of the article about what is showing; empty when there
// is none.
func (d *Desk) Article() string { return d.passage().Article }

func (d *Desk) passage() passage.Passage {
	switch d.page.Subject {
	case History:
		return d.Book.Events[d.eventShown().Key]
	case Solar:
		return d.Book.Planets[d.page.Solar.about()]
	case Nebulae, Galaxies:
		if p, ok := d.photograph(); ok {
			return p.Passage
		}
		if d.page.Subject == Galaxies {
			return d.galaxiesPassage()
		}
	case Kinds:
		return d.kindsPassage()
	case Lives:
		return d.livesPassage()
	case Nearby:
		return d.Book.Stars[d.page.Nearby.Star]
	case Future:
		return d.Book.Ahead[d.page.Future.Event]
	case Eclipses:
		return passage.Passage{Article: d.eclipseArticle()}
	case Sky:
		return d.skyPassage()
	}
	return passage.Passage{}
}

// Look opens the planet, the photograph, the star or the eclipse in a place of its
// catalogue, the kind of star in its group or what lies ahead in its place; Leave
// goes back to the list.
func (d *Desk) Look(i int) {
	switch d.page.Subject {
	case Nebulae, Galaxies:
		d.lookPhotograph(i)
	case Kinds:
		d.lookKind(i)
	case Nearby:
		d.lookStar(i)
	case Future:
		d.page.Future.Event = d.ahead[i].Key
	case Eclipses:
		d.page.Eclipses.Day = d.Shadows.All[i].Day()
	default:
		d.lookPlanet(i)
	}
}

func (d *Desk) Leave() {
	switch d.page.Subject {
	case Nebulae, Galaxies:
		at, _ := d.gallery()
		at.Photograph = ""
	case Kinds:
		d.leaveKind()
	case Eclipses:
		d.leaveEclipse()
	default:
		d.page.Exoplanets.Planet = ""
	}
}

// From turns a list or the gallery to the page starting at a row.
func (d *Desk) From(row int) {
	switch d.page.Subject {
	case Nebulae, Galaxies:
		at, _ := d.gallery()
		at.From = row
	case Eclipses:
		d.eclipsesFrom(row)
	default:
		d.page.Exoplanets.From = max(0, row)
	}
}

// Search is what a search shows: a row for each thing found; None is said in
// their place when there are none.
type Search struct {
	Title, Typed string
	Rows         []Row
	None         string
}

// Find searches the subject showing for a word starting with typed (FR-066,
// FR-068, FR-105, FR-113, FR-123).
func (d *Desk) Find(typed string) Search {
	s, none := Search{Typed: typed}, ""
	switch d.page.Subject {
	case Nebulae:
		s.Title, none = findNebula, "No nebula has a word starting with %s."
		s.Rows = d.findPhotographs(typed)
	case Galaxies:
		s.Title, none = findGalaxy, "No galaxy has a word starting with %s."
		s.Rows = d.findPhotographs(typed)
	case Nearby:
		s.Title, none = findStar, "No nearby star has a word starting with %s."
		s.Rows = d.starRows(d.Stars.Find(typed))
	default:
		s.Title, none = findPlanet, "No planet or star has a word starting with %s."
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
	if mark.Subject == Sky { // the moment kept is this one and not whenever it is looked at
		mark.Sky.Minute = minuteOf(d.skyTime(mark.Sky))
	}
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
