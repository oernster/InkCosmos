package application

import (
	"fmt"
	"math"
	"strings"

	"inkcosmos/internal/domain/lives"
	"inkcosmos/internal/domain/passage"
	"inkcosmos/internal/domain/stars"
)

// LivesAt is where the life of a star stands: the mass of the star, that of the
// one compared, 0 for none, with the age of both.
type LivesAt struct{ Mass, Also, Age float64 }

// compareMass is the second mass a comparison starts with, in Suns.
const compareMass = 5

// LivesPage is one star at an age (FR-080 to FR-084), else two at one (FR-085).
type LivesPage struct {
	Heading Heading
	// Tracks are the stars' paths over the chart; Today is the Sun's own place on
	// it, left out where two stars show.
	Tracks        []Path
	Today         *Spot
	Heats, Lights []Tick
	Ages          []Tick
	Now           float64   // the place of the age along the line of ages
	Stages        []float64 // those of the one star's stages
	Masses        []MassChoice
	Pair          [2]StarDrawn // the star and the Sun, else the two stars
	Title, Words  string
	Facts         []Fact
	Compared      []TwoFigures
	Note          string
	Units         string
}

// Spot is a star's place on the chart, both ways from 0 to 1 from its top left,
// with its class there.
type Spot struct {
	Across, Down float64
	Class        stars.Class
}

// Path is a star's way over the chart; At is where it is, nil once it has no
// track. Name is empty for the only star.
type Path struct {
	Name string
	Way  []Spot
	At   *Spot
}

// MassChoice is a mass with whether there is one less and one more; Of says how
// many there are.
type MassChoice struct {
	Name, Of   string
	Less, More bool
}

// StarDrawn is one of two stars drawn to one scale: Width is beside the Sun's, 0
// for one that is not there.
type StarDrawn struct {
	Name  string
	Width float64
	Class stars.Class
}

// TwoFigures are the same figure of two stars.
type TwoFigures struct {
	Name string
	Of   [2]string
}

const (
	born        = "born"
	surfaceName = "Surface"
	lightName   = "Brightness"
	massLeft    = "Mass left"
	widthName   = "Width"
	massName    = "Mass"
	bothAges    = "two stars at one age"
	inSuns      = "Width, brightness and mass: Sol is 1"
	endedWord   = "ended"
	notYetWord  = "not yet"
)

// TodayName is what Sol's own mark is called; TooSmall stands where one of
// the two drawn is too small to be seen.
const (
	TodayName = "Sol today"
	TooSmall  = "The small one is not to scale."
)

// suns writes a width, a brightness or a mass beside Sol's.
func suns(v float64, figures int) string { return figure(v, figures) + inSol }

// showing are the tracks showing; tracksOf those of l.
func (d *Desk) showing() []lives.Track { return d.tracksOf(d.page.Lives) }

func (d *Desk) tracksOf(l LivesAt) []lives.Track {
	all := d.Tracks
	out := []lives.Track{all.All[all.Nearest(l.Mass)]}
	if l.Also != 0 {
		out = append(out, all.All[all.Nearest(l.Also)])
	}
	return out
}

// spanned are the first age and the last at which any of tracks has a star.
func spanned(tracks []lives.Track) (from, to float64) {
	from = math.Inf(1)
	for _, t := range tracks {
		from, to = min(from, t.Begins()), max(to, t.Ends())
	}
	return from, to
}

// lineOfAges is the line the ages of the tracks showing stand on.
func lineOfAges(tracks []lives.Track) (axis, []Tick) {
	const most = 5 // written along it
	from, to := spanned(tracks)
	if len(tracks) == 1 {
		return lifetime(to)
	}
	line := axis{from: decades(from, from).from, to: to}
	return line, line.powers(most, func(v float64) string { return large(v, few) })
}

func (d *Desk) usableLives(l LivesAt) LivesAt {
	if l.Mass <= 0 {
		l = LivesAt{Mass: lives.Sun.Mass, Age: lives.Sun.Age}
	}
	settled := func(mass float64) float64 { return d.Tracks.All[d.Tracks.Nearest(mass)].Mass }
	l.Mass = settled(l.Mass)
	if l.Also != 0 {
		l.Also = settled(l.Also)
	}
	if l.Also == l.Mass {
		l.Also = 0
	}
	return d.aged(l)
}

// aged is l with an age one of its stars has.
func (d *Desk) aged(l LivesAt) LivesAt {
	from, to := spanned(d.tracksOf(l))
	l.Age = min(max(l.Age, from), to)
	return l
}

func (d *Desk) moveLives(n int) {
	if to, ok := lives.Next(d.showing(), d.page.Lives.Age, n); ok {
		d.page.Lives.Age = to
	}
}

// Age goes to the age at a place along the line of ages: that of a stage no
// further than reach from it, if there is one (FR-083).
func (d *Desk) Age(along, reach float64) {
	tracks := d.showing()
	line, _ := lineOfAges(tracks)
	from, to := spanned(tracks)
	age := min(max(line.at(along), from), to)
	for _, t := range tracks {
		for _, s := range t.Stages {
			if off := math.Abs(line.along(s.Age) - along); off <= reach {
				reach, age = off, s.Age
			}
		}
	}
	d.page.Lives.Age = age
}

// stepped is the place of the next mass; the one before for a negative n, of
// one of the stars showing; it passes over the other's (FR-082).
func (d *Desk) stepped(star, n int) (to int, ok bool) {
	tracks := d.showing()
	to = d.Tracks.Nearest(tracks[star].Mass) + n
	if len(tracks) > 1 && to == d.Tracks.Nearest(tracks[len(tracks)-1-star].Mass) {
		to += n
	}
	return to, to >= 0 && to < len(d.Tracks.All)
}

// Mass changes the mass of a star showing: n is -1 for the next one less and 1
// for the next one more.
func (d *Desk) Mass(star, n int) {
	to, ok := d.stepped(star, n)
	if !ok {
		return
	}
	l := d.page.Lives
	if star == 0 {
		l.Mass = d.Tracks.All[to].Mass
	} else {
		l.Also = d.Tracks.All[to].Mass
	}
	d.page.Lives = d.aged(l)
}

// Compare shows a second star beside the one showing (FR-085).
func (d *Desk) Compare() {
	l := d.page.Lives
	if l.Also != 0 {
		return
	}
	l.Also = compareMass
	if l = d.usableLives(l); l.Also == 0 { // it is the one showing
		l.Also = lives.Sun.Mass
		l = d.usableLives(l)
	}
	d.page.Lives = l
}

// aloneLives leaves the second star out.
func (d *Desk) aloneLives() {
	d.page.Lives.Also = 0
	d.page.Lives = d.aged(d.page.Lives)
}

// Lives is the page of the life of a star.
func (d *Desk) Lives() LivesPage {
	tracks, at := d.showing(), d.page.Lives.Age
	line, ticks := lineOfAges(tracks)
	p := LivesPage{Ages: ticks, Now: line.along(at)}
	p.Heading.Big = old(at)
	_, p.Heading.Earlier = lives.Next(tracks, at, -1)
	_, p.Heading.Later = lives.Next(tracks, at, 1)
	for i, t := range tracks {
		_, less := d.stepped(i, -1)
		_, more := d.stepped(i, 1)
		p.Masses = append(p.Masses, MassChoice{suns(t.Mass, few), d.massesHeld(len(tracks)), less, more})
	}
	d.chartLives(&p, tracks, at)
	if len(tracks) > 1 {
		d.twoLives(&p, tracks, at)
	} else {
		d.oneLife(&p, tracks[0], line)
	}
	if now := d.Model.Now(); at > now {
		p.Note = strings.TrimSpace(p.Note + " " + fmt.Sprintf("No star has lived so long: the universe is %s old.", age(now)))
	}
	return p
}

// old writes a star's age.
func old(years float64) string { return of(large(years, few), "year") }

// livesPassage is what is said of the stage of the one star showing.
func (d *Desk) livesPassage() passage.Passage {
	tracks := d.showing()
	if len(tracks) > 1 {
		return passage.Passage{}
	}
	return d.Book.Lives[told(tracks[0], d.page.Lives.Age)]
}

// nameLives is what a bookmark of a life is called.
func nameLives(l LivesAt) string {
	name := suns(l.Mass, few)
	if l.Also != 0 {
		name += " with " + suns(l.Also, few)
	}
	return name + " at " + old(l.Age)
}
