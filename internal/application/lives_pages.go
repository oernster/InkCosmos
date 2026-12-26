package application

import (
	"fmt"
	"strings"

	"inkcosmos/internal/domain/lives"
	"inkcosmos/internal/domain/stars"
)

// massesHeld says how many masses there are to choose from.
func (d *Desk) massesHeld(showing int) string {
	all := d.Tracks.All
	if showing > 1 {
		return fmt.Sprintf("one of %d masses", len(all))
	}
	return fmt.Sprintf("%d masses, %s to %s", len(all), figure(all[0].Mass, few), suns(all[len(all)-1].Mass, few))
}

// chartLives draws the tracks on axes that hold all of them, with the Sun of
// today beside one star.
func (d *Desk) chartLives(p *LivesPage, tracks []lives.Track, age float64) {
	const (
		most = 8 // powers of ten written
		room = 2 // times: the Sun's mark is kept off the edges
	)
	least, brightest := lives.Sun, lives.Sun
	for _, t := range tracks {
		for _, q := range t.Points {
			least.Light, brightest.Light = min(least.Light, q.Light), max(brightest.Light, q.Light)
			least.Surface, brightest.Surface = min(least.Surface, q.Surface), max(brightest.Surface, q.Surface)
		}
	}
	across, marked := heats(least.Surface, brightest.Surface)
	up := decades(min(least.Light, lives.Sun.Light/room), max(brightest.Light, lives.Sun.Light*room))
	p.Heats, p.Lights = marked, up.powers(most, func(v float64) string {
		if v >= million {
			return large(v, 1)
		}
		return figure(v, 1)
	})
	spot := func(q lives.Point) Spot {
		return Spot{across.along(q.Surface), 1 - up.along(q.Light), stars.ClassOf(q.Surface)}
	}
	for _, t := range tracks {
		var path Path
		for _, q := range t.Points {
			path.Way = append(path.Way, spot(q))
		}
		if q, state := t.At(age); state == lives.Alive {
			at := spot(q)
			path.At = &at
		}
		if len(tracks) > 1 {
			path.Name = suns(t.Mass, few)
		}
		p.Tracks = append(p.Tracks, path)
	}
	if len(tracks) == 1 {
		today := spot(lives.Sun)
		p.Today = &today
	}
}

// oneLife is what is said of one star.
func (d *Desk) oneLife(p *LivesPage, t lives.Track, line axis) {
	age := d.page.Lives.Age
	q, _ := t.At(age)
	p.Heading.Small = stageName(t, age)
	for _, s := range t.Stages {
		p.Stages = append(p.Stages, line.along(s.Age))
	}
	p.Pair = [2]StarDrawn{{"This star", q.Width, stars.ClassOf(q.Surface)}, {"The Sun", lives.Sun.Width, stars.ClassOf(lives.Sun.Surface)}}
	p.Title, p.Words = asWide(q.Width), d.passage().Text()
	p.Facts = []Fact{
		{Name: surfaceName, Value: figure(q.Surface, few) + " K"},
		{Name: lightName, Value: suns(q.Light, few)},
		{Name: massLeft, Value: suns(q.Mass, wideTo)},
	}
	if age == t.Ends() {
		p.Note = modelStops[t.Kind]
	}
}

// wideTo is how many figures a star's width beside the Sun's is told in.
const wideTo = 2

func asWide(width float64) string {
	switch v := rounded(width, wideTo); {
	case v == 1:
		return "As wide as the Sun"
	case v < 1:
		return figure(v, wideTo) + " of the Sun's width"
	}
	return figure(width, wideTo) + " times the Sun's width"
}

// modelStops says what the end of a track is not (FR-084).
var modelStops = [lives.Kinds]string{
	lives.Small:    "The model stops here, the star cooling as a white dwarf.",
	lives.Middling: "The model stops here: no white dwarf is in it.",
	lives.Great:    "The model stops here: what comes next is not in it.",
}

// twoLives are two stars' figures side by side.
func (d *Desk) twoLives(p *LivesPage, tracks []lives.Track, age float64) {
	p.Heading.Small, p.Units = bothAges, inSuns
	p.Compared = []TwoFigures{{Name: widthName}, {Name: surfaceName + ", K"}, {Name: lightName}, {Name: massName}}
	first := 0 // the star that ends first
	if tracks[1].Ends() < tracks[0].Ends() {
		first = 1
	}
	p.Note = fmt.Sprintf("The star of %s ends at %s in this model.", suns(tracks[first].Mass, few), old(tracks[first].Ends()))
	var gone []string
	for i, t := range tracks {
		name := suns(t.Mass, few)
		q, state := t.At(age)
		p.Pair[i].Name = name
		if state == lives.Alive {
			p.Pair[i].Width, p.Pair[i].Class = q.Width, stars.ClassOf(q.Surface)
			for f, v := range []float64{q.Width, q.Surface, q.Light, q.Mass} {
				p.Compared[f].Of[i] = figure(v, few)
			}
			continue
		}
		says, note := endedWord, fmt.Sprintf("The star of %s ended at %s.", name, old(t.Ends()))
		if state == lives.Unsettled {
			says, note = notYetWord, fmt.Sprintf("The star of %s forms until %s.", name, old(t.Begins()))
		}
		gone = append(gone, note)
		for f := range p.Compared {
			p.Compared[f].Of[i] = says
		}
	}
	if len(gone) > 0 {
		p.Note = strings.Join(gone, " ")
	}
}
