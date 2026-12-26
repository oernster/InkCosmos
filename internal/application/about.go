package application

import (
	"fmt"

	"remarkablepro-common/application/story"

	"inkcosmos/internal/domain/cosmos"
	"inkcosmos/internal/domain/planets"
	"inkcosmos/internal/domain/sky"
	"inkcosmos/internal/domain/stars"
)

// Source is a work the atlas is built from: what it calls itself on the page of
// its figures and the terms it is under.
type Source struct{ Name, Terms string }

// The sources of the figures, each on the pages of the subjects it is used for
// alone (FR-004).
var (
	planck = Source{"Planck 2018 results VI, table 2 (arXiv:1807.06209)", "Published figures, cited."}
	de440  = Source{"JPL Planetary Ephemeris DE440, in its short form DE440s", "Free to pass on; the curves here are the atlas's own, fitted to it."}
	table  = Source{"NASA Exoplanet Archive, Planetary Systems Composite Parameters", "The archive asks for its acknowledgement, given below."}

	hyg = Source{"HYG star database, version 4.4", "By astronexus, under CC BY-SA 4.0. The stars here are a part of it."}

	metisse = Source{"METISSE's sample tracks of stars, made with MESA by Poojan Agrawal (doi 10.5281/zenodo.17513335)", "Under CC BY 4.0. The tracks here are a part of them, rounded."}

	geonames = Source{"GeoNames, its cities of over 5,000 people", "Under CC BY 4.0. Sections of a city are left out here and places rounded to about 100 metres."}

	espenak = Source{"NASA's tables of eclipses, 1901 to 2100", eclipseCredit}

	desi = Source{"DESI Data Release 1, the catalogues of galaxies and quasars for studies of structure, southern part", "By the DESI Collaboration, under CC BY 4.0. The dots here are a part of them, rounded."}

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
	hypothetical:  "hypothetical, foreseen by a theory that no measurement has confirmed",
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
	case Future:
		return []string{
			aboutSol,
			planck.line(),
			fmt.Sprintf("The size and temperature come from the same model as the cosmic history, followed %s on. They hold only if dark energy stays as it is, which nobody knows; further ahead neither is shown.", age(cosmos.Ahead)),
			"When each thing comes is what its article gives. Those further off than the last stars are worked out from theory and could be wrong by many times over.",
			"What is marked Hypothetical follows from a theory that no measurement has confirmed.",
			wikipedia.line(),
		}
	case Eclipses:
		return []string{
			aboutSol,
			espenak.line(),
			"Times are in universal time, to the nearest minute, for when the eclipse is greatest. The further ahead an eclipse is, the less surely its time is known, since the Earth does not turn quite evenly.",
			"The parts of the world are those NASA names, their short forms written out. They are broad: a place in one of them may miss the eclipse.",
			"Sol is drawn as it looks where the eclipse is greatest. In the list the ring of an annular eclipse is drawn wider than it is, so that it can be seen. The Moon and the Earth's shadow are to one scale.",
		}
	case Sky:
		return []string{
			aboutSol,
			de440.line(),
			fmt.Sprintf("The Moon's position is within 100 km of its source too. Heights are to the middle of each as seen from your place, for %d to %d.", planets.FirstYear, planets.LastYear),
			"Rising and setting are for the upper edge on a level horizon, with the air lifting what is there by 34 minutes of arc as almanacs take it. Hills, buildings, your own height and the weather change what you see. Heights leave the air out.",
			"What is above the horizon is drawn whether or not it is dark. Uranus is hard to see without help and Neptune cannot be.",
			hyg.line(),
			fmt.Sprintf("The %s stars are those brighter than magnitude %.0f, where they stood in 2000; the few that move the most have shifted by a tenth of a degree since or will.", Count(len(d.Night)), sky.Faintest),
			geonames.line(),
			"Clocks go by the time zones of the IANA. Future changes to them are not known, so a time far ahead may be an hour out.",
			"Your place is kept in the atlas's own settings on this tablet. It is sent nowhere and written in no log.",
			wikipedia.line(),
		}
	case Solar:
		return []string{
			aboutSol,
			de440.line(),
			fmt.Sprintf("Positions run from %d to %d and are within 100 km of their source. Nothing is worked out beyond those years.", planets.FirstYear, planets.LastYear),
			"Each day is shown at midnight, universal time. The drawing is seen from above Sol's north; how far a planet is above or below the Earth's orbit is not drawn but is in its distances. Jupiter and all beyond it are the middle of each with its moons. The dots of the asteroid belt show where it lies; none is an asteroid of its own.",
			"Light takes the time given over the distance on that day. Pluto takes longer to go round than the years held, so its orbit is drawn as the ellipse it is on that day. Charon goes round Pluto on a circle fitted to JPL's satellite ephemeris PLU060. Other moons are left out.",
			wikipedia.line(),
		}
	case Nebulae:
		return []string{
			commons.line(),
			fmt.Sprintf("The %d nebulae are those with a picture that may be passed on freely. Each picture is made smaller and otherwise as its maker left it; the gallery shows the middle of it and Fill the screen the whole.", len(d.Sources.Nebulae.All)),
			"Many are made of light the eye cannot see or of colours chosen to tell one gas from another, so the eye would not see a nebula as its picture shows it.",
			"The pictures are not to one scale.",
			wikipedia.line(),
		}
	case Galaxies:
		return []string{
			aboutSol,
			desi.line(),
			fmt.Sprintf("The map holds what DESI measured in two thin strips along the sky's equator, out of %s galaxies and quasars in the southern part of its first release. It is a slice and not the whole: where a strip has none, the telescope did not look or could not see.", Count(d.Survey.Measured)),
			"A redshift is turned into a distance and a time by the model of the cosmic history. The distance is as it would be measured today; a galaxy is seen where it was when its light left.",
			planck.line(),
			commons.line(),
			fmt.Sprintf("The %d photographs of galaxies are those that may be passed on freely, made smaller and otherwise as their makers left them. Many are in light the eye cannot see or in colours chosen to tell one kind from another; they are not to one scale.", len(d.Sources.Galaxies.All)),
			"The drawing of a quasar follows its article and is not to scale. Not every quasar has jets.",
			"The masses of the black holes are those of their articles; each radius follows from the mass for one that does not spin, twice the constant of gravity times the mass over the speed of light squared.",
			wikipedia.line(),
			d.Survey.Thanks,
		}
	case Kinds:
		return []string{
			aboutSol,
			hyg.line(),
			fmt.Sprintf("The chart shows %s stars of it: those bright enough to see by eye and those within %d light years. Each stands by the type it is listed under and by the light it gives that the eye can see, so it is a chart of the stars we notice and of our neighbours, not of all there are.", Count(len(d.Stars.Dots)), stars.Near),
			"A white dwarf stands by the heat its type tells. The types come from many observers and some are rough.",
			"The surface, mass, width, brightness and share of each class are those of the article Stellar classification. The kinds are lit up by the size written in a star's type: IV for a subgiant, III for a giant and I for a supergiant.",
			"Drawings are not to scale unless they say so. The rings about the black hole are, for one that does not spin.",
			wikipedia.line(),
		}
	case Lives:
		return []string{
			aboutSol,
			metisse.line(),
			fmt.Sprintf("Each of the %d masses has a track of its own, for a star made of much the same as Sol. No track is worked out between two masses; between two points of one track the figures are.", len(d.Tracks.All)),
			fmt.Sprintf("A track starts as the star settles to burning hydrogen, %s after it began to form for a star like Sol. It stops where the model does, which is before a star like Sol becomes a white dwarf and before a heavy one meets its end. Those of half of Sol's mass and less are followed until they cool as white dwarfs.", old(d.Tracks.All[d.Tracks.Nearest(1)].Begins())),
			"The ages of some tracks step back where two parts of them were joined, in most by less than ten thousand years. The points before such a step that are older than what follows are left out: a hundred each for the stars of 0.3 to 0.6 times Sol's mass, all from after the core's hydrogen is used up.",
			"Sol as it is today is drawn from its measured heat, light and width; the model's Sol at the same age is within 1% of each.",
			"Stars are drawn round and in the plain colour of their class. A real star loses its mass unevenly; two in a pair may change each other's lives, which these tracks leave out.",
			wikipedia.line(),
		}
	case Nearby:
		still := 0
		for _, i := range d.Stars.Neighbours {
			if !d.Stars.All[i].Known {
				still++
			}
		}
		return []string{
			aboutSol,
			hyg.line(),
			fmt.Sprintf("The map holds the %s stars of it within %d light years, seen from north of the plane of our Galaxy. How far a star is above or below that plane is not drawn but is in its distance.", Count(len(d.Stars.Neighbours)), stars.Near),
			"Within 20 light years it is given those of Wikipedia's List of nearest stars that it lacks, most of them brown dwarfs. Where it gives no brightness for one of them, the page says that it is not known.",
			"Nine stars it lists as near are left out: the satellite Gaia finds them hundreds to thousands of light years away or not at all.",
			"The list is not complete. Faint stars are missing, more of them the further out the map goes, so it shows fewer faint stars far away than there are.",
			fmt.Sprintf("The arrows move each star in a straight line at the speed listed. For %s of them no speed towards us or away is listed, nor for a main star they go with; they are shown today alone. Two stars going round each other are not turned about.", Count(still)),
			fmt.Sprintf("Stars now more than %d light years away that will come nearer are not in it.", stars.Near),
			"The magnitude tells how bright a star looks from here: the less it is, the brighter the star. Somebody with good eyes sees stars down to about 6.5 on a dark night.",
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
