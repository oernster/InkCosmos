package layout

import (
	"image"
	"math"
	"testing"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/keys"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/cosmos"
	"inkcosmos/internal/domain/galaxies"
)

var both = []Geometry{Landscape, Portrait}

// apart fails when any two of the places named overlap or one leaves within.
func apart(t *testing.T, screen string, within image.Rectangle, places ...image.Rectangle) {
	t.Helper()
	for i, r := range places {
		if r.Empty() || !r.In(within) {
			t.Errorf("%s: place %d at %v leaves %v", screen, i, r, within)
		}
		for j, o := range places[:i] {
			if r.Overlaps(o) {
				t.Errorf("%s: places %d at %v and %d at %v overlap", screen, j, o, i, r)
			}
		}
	}
}

func boxes(board []keys.Key) (out []image.Rectangle) {
	for _, k := range board {
		out = append(out, k.Box)
	}
	return out
}

// cells are the places of pictures, each with its parts in it.
func cells(t *testing.T, all []PictureCell) (out []image.Rectangle) {
	t.Helper()
	for _, c := range all {
		out = append(out, c.Box)
		if !c.Picture.In(c.Box) || !c.Name.In(c.Box) {
			t.Error("a picture's parts leave its place")
		}
	}
	return out
}

func photographs(t *testing.T, g Gallery) []image.Rectangle {
	t.Helper()
	return join(cells(t, g.Cells), g.Kinds, g.Arrows[:])
}

func join(all ...[]image.Rectangle) (out []image.Rectangle) {
	for _, a := range all {
		out = append(out, a...)
	}
	return out
}

// Nothing on a screen lies on anything else or on the controls along the foot.
func TestThePartsOfEachScreenStayApart(t *testing.T) {
	t.Parallel()
	for _, g := range both {
		name := string(g.Layout)
		page := image.Rect(Margin, 0, g.Right(), g.Foot())
		bar := []image.Rectangle{g.Reader.StoryBack, g.Reader.StoryNext}
		body := image.Rect(Margin, HeadRule, g.Right(), g.NavRule)

		tiles := []image.Rectangle{g.Front.Mark}
		for _, f := range g.Front.Tiles {
			tiles = append(tiles, f.Box)
			if !f.Art.In(f.Box) || !f.Name.In(f.Box) {
				t.Errorf("%s: a tile's parts leave it", name)
			}
		}
		apart(t, name+" front", image.Rect(Margin, 0, g.Right(), g.NavRule), tiles...)
		if len(g.Front.Tiles) != len(application.Subjects) {
			t.Errorf("%s: %d tiles", name, len(g.Front.Tiles))
		}

		arrows := []image.Rectangle{g.Icon, g.When.Earlier, g.When.Later}
		apart(t, name+" history", page, append(arrows, g.History.Size, g.History.Epochs, g.History.Made)...)
		apart(t, name+" solar", page, append(arrows, g.Solar.Map, g.Solar.Years.Box())...)
		apart(t, name+" two dates", page, append(append(arrows, g.Pair.Maps[:]...), append(g.Pair.Steps[:], g.Pair.One, g.Pair.Years.Box())...)...)
		e := g.Exoplanets
		rows := []image.Rectangle{e.Chart, e.Toggles[0], e.Toggles[1], e.Arrow(0, 0), e.Arrow(1, 0)}
		for i := range e.Count {
			rows = append(rows, e.Row(i, 0))
		}
		apart(t, name+" exoplanets", page, append(arrows, rows...)...)
		apart(t, name+" card", page, g.Icon, g.Card.Drawing, g.Card.Back)
		sky := g.Galaxies
		apart(t, name+" nebulae", page, append(photographs(t, g.Nebulae), g.Icon)...)
		apart(t, name+" galaxies", page, join(photographs(t, sky.Gallery), sky.Views, []image.Rectangle{g.Icon})...)
		apart(t, name+" photograph", page, g.Icon, g.Photograph.Picture, g.Photograph.Arrows[0], g.Photograph.Arrows[1])
		apart(t, name+" map of galaxies", page, join(sky.Views, sky.Map.Reaches, []image.Rectangle{g.Icon, sky.Map.Map, sky.Map.Read})...)
		for _, c := range []Centre{sky.Quasar, sky.Holes} {
			apart(t, name+" centre of a galaxy", page, join(sky.Views, cells(t, c.Pictures), []image.Rectangle{g.Icon, c.Box, c.Read})...)
		}
		for of, l := range map[string]Life{"one life": g.Lives.One, "two lives": g.Lives.Two} {
			parts := append([]image.Rectangle{l.Chart, l.LifeAges(), l.Box, l.Button}, l.Masses...)
			apart(t, name+" "+of, page, append(arrows, parts...)...)
			for _, m := range l.Masses {
				less, more := MassEnds(m)
				apart(t, name+" a mass", m, less, more)
			}
		}
		coming := []image.Rectangle{g.Icon, g.Future.Read, g.Future.Arrows[0], g.Future.Arrows[1]}
		for i := range len(cosmos.Comings()) {
			coming = append(coming, g.Future.Coming(i))
		}
		apart(t, name+" far future", page, coming...)
		of := g.Eclipses
		apart(t, name+" eclipses", page, join([]image.Rectangle{g.Icon, of.Arrows[0], of.Arrows[1]}, of.Choices, of.Rows)...)
		apart(t, name+" one eclipse", page, g.Icon, g.Eclipse.Box, g.Eclipse.Read, g.Eclipse.Arrows[0], g.Eclipse.Arrows[1])
		around := append([]image.Rectangle{g.Nearby.Map}, g.Nearby.Reaches...)
		if g.Nearby.Listed.Y > 0 { // the button has a place of its own
			around = append(around, g.Nearby.Read)
		}
		apart(t, name+" nearby stars", page, append(arrows, around...)...)
		for _, m := range []image.Rectangle{g.Solar.Map, g.Pair.Maps[0], g.Pair.Maps[1]} {
			apart(t, name+" map", m, MapRoom(m), MapButton(m, 0), MapButton(m, 1), MapButton(m, 2), MapButton(m, 3))
		}

		apart(t, name+" bookmarks", body, join([]image.Rectangle{g.Lists.Action}, g.Lists.Rows, bar)...)
		apart(t, name+" find", body, join([]image.Rectangle{g.Lists.Typed}, g.Lists.Found, boxes(g.Lists.Keys), bar)...)
		apart(t, name+" filter", body, join(append(g.Filter, []image.Rectangle{g.Reader.StoryBack, g.Apply})...)...)
		apart(t, name+" time", body, join(g.Time.Fields, boxes(g.Time.Keys), bar)...)
		apart(t, name+" date", body, join(g.Date.Fields, boxes(g.Date.Keys), bar)...)
		apart(t, name+" moment", body, join(g.Moment.Fields, boxes(g.Moment.Keys), bar)...)
		apart(t, name+" position", body, join(g.Position.Fields, boxes(g.Position.Keys), bar)...)
		over := g.Sky
		apart(t, name+" sky", page, append(arrows, join(over.Steps, over.Views, []image.Rectangle{over.Box, over.Change, over.Read})...)...)
		apart(t, name+" rising", page, append(arrows, join(g.Rising.Rows, g.Rising.Views, []image.Rectangle{g.Rising.Change})...)...)
		where := g.Place
		apart(t, name+" place", image.Rect(Margin, 0, g.Right(), g.Height), join(where.Rows, boxes(where.Keys), []image.Rectangle{where.Typed, where.Position, where.Back})...)
		if !where.Forget.In(image.Rect(Margin, where.Rows[0].Min.Y, g.Right(), where.Position.Min.Y)) {
			t.Errorf("%s: the button that forgets the place is at %v", name, where.Forget)
		}
		if len(g.Moment.Fields) != len(application.AskMoment().Fields) || len(g.Position.Fields) != len(application.AskPosition().Fields) {
			t.Errorf("%s: a pad has the wrong fields", name)
		}
		if len(g.Time.Fields) != len(application.AskTime(false).Fields) || len(g.Date.Fields) != len(application.AskDate(false).Fields) {
			t.Errorf("%s: a pad has the wrong fields", name)
		}
		if !g.MenuControl.In(image.Rect(0, g.NavRule, g.Width, g.Height)) {
			t.Errorf("%s: the menu's button is at %v", name, g.MenuControl)
		}
	}
	if For(surface.Portrait).Wide() || !For(surface.Landscape).Wide() {
		t.Error("the layouts are the wrong way round")
	}
}

// FR-102: a tap on the map is told by how far it is from the Sun.
func TestATapOnTheNearbyStars(t *testing.T) {
	t.Parallel()
	for _, g := range both {
		x, y := g.Nearby.Middle()
		right, down, near := g.Nearby.Touched(image.Pt(int(x)+TouchNear, int(y+g.Nearby.Radius())))
		if right != near || down != 1 {
			t.Errorf("%s: the tap is at %v, %v", g.Layout, right, down)
		}
	}
}

// FR-121: a tap on the map of the galaxies is told by where things are drawn.
func TestATapOnTheGalaxies(t *testing.T) {
	t.Parallel()
	const turn, part, near = -0.4, 0.6, 0.002
	for _, g := range both {
		m := g.Galaxies.Map
		x, y := m.At(turn, part)
		if gotTurn, gotPart := m.Tapped(image.Pt(int(x), int(y))); math.Abs(gotTurn-turn) > near || math.Abs(gotPart-part) > near {
			t.Errorf("%s: the tap is at %v, %v", g.Layout, gotTurn, gotPart)
		}
		for _, end := range []float64{-galaxies.Half, 0, galaxies.Half} {
			if x, y := m.At(end, 1); !image.Pt(int(x), int(y)).In(m.Map) {
				t.Errorf("%s: the map ends at %v, %v", g.Layout, x, y)
			}
		}
	}
}

// Every key of a board enters or does something of its own; the middle of each
// answers it.
func TestEveryKeyAnswers(t *testing.T) {
	t.Parallel()
	for _, g := range both {
		for name, board := range map[string][]keys.Key{"find": g.Lists.Keys, "time": g.Time.Keys, "date": g.Date.Keys, "moment": g.Moment.Keys, "place": g.Place.Keys} {
			type answer struct {
				types string
				does  keys.Doing
			}
			seen := map[answer]bool{}
			for _, k := range board {
				a := answer{k.Types, k.Does}
				if seen[a] || k.Types == "" && (k.Does == keys.Typing || k.Label == "") {
					t.Errorf("%s: the key %+v of %s", g.Layout, k, name)
				}
				seen[a] = true
			}
		}
	}
}

// NFR-LEGIBLE-001: what is read is 52 px or more and nothing is under 30.
func TestTheSizesOfTheWords(t *testing.T) {
	t.Parallel()
	const read, least = 52, 30
	if min(ReadPx, NamePx, TitlePx) < read || min(BigPx, LabelPx, AxisPx, CreditPx, LeastPx, Landscape.CreditPx, Portrait.CreditPx, Landscape.Photograph.WordsPx, Portrait.Photograph.WordsPx) < least {
		t.Error("some words are too small")
	}
}
