package application

import (
	"fmt"
	"strings"

	"remarkablepro-common/domain/letters"

	"inkcosmos/internal/domain/cosmos"
	"inkcosmos/internal/domain/planets"
)

// Subtitle is the line under the app's name on the front page and on About.
const Subtitle = "Explore the universe through space and time"

// Titles of the screens opened over the pages.
const (
	timeTitle        = "Go to a time"
	compareTimeTitle = "Compare with which time?"
	dateTitle        = "Go to a date"
	compareDateTitle = "Compare with which date?"
	findPlanet       = "Find a planet or its star"
	findNebula       = "Find a nebula"
	FilterTitle      = "Show only some planets"
	NoneLikeThat     = "No planet is like that."
	BookmarksTitle   = "Bookmarks"

	KeepLabel   = "Keep this page"
	NoBookmarks = "No pages are kept yet."
	FiguresName = "About these figures"
)

// What the pages say.
const (
	NoteKept    = "This page is kept."
	NoteNotKept = "The bookmarks could not be saved."

	timeHint = "Enter a number, then tap what it counts."
	dateHint = "Day, month and year, as in 20 7 1969."
	notADate = "There is no such day in the calendar."

	alreadyShowing = " is already showing."
	aboutWord      = "About "
	afterBigBang   = " after the Big Bang"
	chartsStart    = "The charts start 1 hour after the Big Bang."
	notShown       = "not shown"
	disputed       = "disputed"
	midnight       = "midnight, universal time"

	temperatureName = "Temperature"
	redshiftName    = "Redshift"
	sizeName        = "Size beside today"

	// ToScale is said on every map of the planets (FR-041).
	ToScale = "Orbits to scale; the Sun and planets drawn larger"
	// WhatYears says what the catalogue's years are (FR-061).
	WhatYears = "The year is when each was found, as listed today."
	// TapCharts tells what a tap on the history's charts does.
	TapCharts = "Tap either chart to go to that time."
)

var heldDates = fmt.Sprintf("The atlas runs from %d to %d.", planets.FirstYear, planets.LastYear)

func heldTimes(now float64) string {
	return fmt.Sprintf("The atlas runs from %s to %s after the Big Bang.", age(cosmos.Hour), age(now))
}

// heading is a time in the two lines a page has for it: the word years goes
// on the second where a large number fills the first.
func heading(when string) Heading {
	h := Heading{Big: when, Small: strings.TrimSpace(afterBigBang)}
	if number, years := strings.CutSuffix(when, "illion years"); years {
		h.Big, h.Small = number+"illion", "years"+afterBigBang
	}
	return h
}

// words are a subject's name and the word for what kind of figure it shows
// (FR-002).
var words = [subjects]struct{ name, kind string }{
	History:    {"Cosmic history", "Modelled"},
	Solar:      {"Solar System", "Calculated"},
	Exoplanets: {"Exoplanets", "Catalogue"},
	Nebulae:    {"Nebulae", "Photographs"},
}

func (s Subject) String() string { return words[s].name }

// Kind is what kind of figure a subject shows.
func (s Subject) Kind() string { return words[s].kind }

// Credit is the credit along the foot of the page showing (FR-003).
func (d *Desk) Credit() string {
	switch d.page.Subject {
	case History:
		return "Model: flat ΛCDM, Planck 2018 figures. Words: Wikipedia, CC BY-SA 4.0."
	case Solar:
		return "Positions: from NASA JPL's DE440, 1900 to 2100. Words: Wikipedia, CC BY-SA 4.0."
	case Exoplanets:
		return fmt.Sprintf("Data: NASA Exoplanet Archive, %s confirmed planets, %s.", Count(len(d.Catalogue.Planets)), d.Catalogue.Dated)
	case Nebulae:
		if d.page.Nebulae.Nebula != "" {
			return "Picture: from Wikimedia Commons. Words: Wikipedia, CC BY-SA 4.0."
		}
		return "Pictures: Wikimedia Commons, each credited on its own page. Words: Wikipedia, CC BY-SA 4.0."
	}
	return ""
}

// mostLetters is how many letters the search takes: as many as fit its box.
const mostLetters = 22

// Entered is the search's letters once a key has been tapped.
func Entered(typed, types string, deletes bool) string {
	return letters.Entered(typed, types, deletes, mostLetters)
}

// Bookmarks are the pages kept, the latest first (FR-006). Keeps is false on
// the front page, which is not one to keep.
func (d *Desk) Bookmarks() (rows []Row, keeps bool) {
	for i, m := range d.marks {
		rows = append(rows, Row{At: i, Name: d.nameOf(m), Under: m.Subject.String(), Removable: true})
	}
	return rows, d.page.Subject != Front
}

// nameOf is what a bookmark shows of its subject.
func (d *Desk) nameOf(m Page) string {
	pair := func(a, b string) string { return a + " with " + b }
	switch m.Subject {
	case History:
		if m.History.Also != 0 {
			return pair(d.named(m.History.Time), d.named(m.History.Also))
		}
		at, _, _ := cosmos.Around(d.events, m.History.Time)
		if at >= 0 && d.events[at].Is(m.History.Time) {
			return d.events[at].Name
		}
		return age(m.History.Time)
	case Solar:
		if m.Solar.Also.Held() {
			return pair(shortDay(m.Solar.Date), shortDay(m.Solar.Also))
		}
		return m.Solar.Planet.String() + ", " + dayOf(m.Solar.Date)
	case Nebulae:
		return nameNebulae(m.Nebulae)
	}
	if m.Exoplanets.Planet != "" {
		return m.Exoplanets.Planet
	}
	name := fmt.Sprintf("Found by %d", m.Exoplanets.Year)
	if c := chosen(m.Exoplanets.Filter); c != "" {
		name += ", some only"
	}
	return name
}
