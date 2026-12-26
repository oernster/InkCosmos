package application

import (
	"fmt"

	"remarkablepro-common/application/story"

	"inkcosmos/internal/domain/planets"
)

// Source is a work the atlas is built from: what it calls itself on the page of
// its figures and the terms it is under.
type Source struct{ Name, Terms string }

// The sources of the figures, each on the page of one subject only (FR-004).
var (
	planck = Source{"Planck 2018 results VI, table 2 (arXiv:1807.06209)", "Published figures, cited."}
	de440  = Source{"JPL Planetary Ephemeris DE440, in its short form DE440s", "Free to pass on; the curves here are the atlas's own, fitted to it."}
	table  = Source{"NASA Exoplanet Archive, Planetary Systems Composite Parameters", "The archive asks for its acknowledgement, given below."}

	commons = Source{"Wikimedia Commons", "Each picture is under its own licence, given with its maker under it."}

	// wikipedia is that of the words, on the page of each subject that has them.
	wikipedia = Source{"Wikipedia", "Whole sentences of its articles, unchanged, under CC BY-SA 4.0. Each article opens with Read about it."}
)

// Figures is the page About these figures for the subject showing (FR-004): its
// sources, what they leave out and what the model takes for granted. The front
// page has every subject's.
func (d *Desk) Figures() story.View {
	v := story.View{Title: FiguresName}
	of := []Subject{d.page.Subject}
	if d.page.Subject == Front {
		of = Subjects
	}
	for _, s := range of {
		v.Body = append(v.Body, story.Block{Text: s.String() + ": " + kinds[s.Kind()], Heading: true})
		for _, words := range d.figuresOf(s) {
			v.Body = append(v.Body, story.Block{Text: words})
		}
	}
	return v
}

// kinds say what each word for a kind of figure means (FR-002).
var kinds = map[string]string{
	"Modelled":    "modelled, from equations and measured figures",
	"Calculated":  "calculated, from measured motions",
	"Catalogue":   "a catalogue, as astronomers have published it",
	"Photographs": "photographs, as astronomers have made them",
}

func (s Source) line() string { return "Source: " + s.Name + ". " + s.Terms }

func (d *Desk) figuresOf(s Subject) []string {
	switch s {
	case History:
		return []string{
			planck.line(),
			"The model is a flat universe of matter, radiation and a dark energy that never changes: 67.4 km/s of growth for each megaparsec, matter 31.5% of everything today and light at 2.7255 K. Neutrinos are counted as weightless throughout.",
			fmt.Sprintf("It makes the universe %s old. It is not used before the first hour; what happened then is told in words alone. The temperature is that of the light left over from the Big Bang.", age(d.Model.Now())),
			"When matter and dark energy took over comes from the model. The other events have the times their articles give; one written with About is known only roughly.",
			wikipedia.line(),
		}
	case Solar:
		return []string{
			de440.line(),
			fmt.Sprintf("Positions run from %d to %d and are within 100 km of their source. Nothing is worked out beyond those years.", planets.FirstYear, planets.LastYear),
			"Each day is shown at midnight, universal time. The drawing is seen from above the Sun's north; how far a planet is above or below the Earth's orbit is not drawn but is in its distances. Jupiter and the planets beyond it are the middle of each with its moons.",
			"Light takes the time given over the distance on that day. Pluto and the moons are left out.",
			wikipedia.line(),
		}
	case Nebulae:
		return []string{
			commons.line(),
			fmt.Sprintf("The %d nebulae are those with a picture that may be passed on freely. Each picture is made smaller and otherwise as its maker left it; the gallery shows the middle of it and Fill the screen the whole.", len(d.Atlas.All)),
			"Many are made of light the eye cannot see or of colours chosen to tell one gas from another, so the eye would not see a nebula as its picture shows it.",
			"The pictures are not to one scale.",
			wikipedia.line(),
		}
	}
	return []string{
		table.line(),
		fmt.Sprintf("The table holds one row for each of %s confirmed planets as it was on %s. A row gathers the best figures of several studies, so they need not agree with one another.", Count(len(d.Catalogue.Planets)), d.Catalogue.Dated),
		"The year is when each planet was found, as listed today. Planets since withdrawn are not in it, so an early year shows fewer than were announced then.",
		"Most planets are found by watching a star dim or sway, which shows large planets close to their stars first. What is listed is not what is typical.",
		"Some widths are estimated from a mass and some masses from a width; the planet's page says so. A figure given only as a limit is written with under or over and is not drawn.",
		"This research has made use of the NASA Exoplanet Archive, which is operated by the California Institute of Technology, under contract with the National Aeronautics and Space Administration under the Exoplanet Exploration Program.",
	}
}
