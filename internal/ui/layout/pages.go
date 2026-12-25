package layout

import (
	"image"

	"remarkablepro-common/ui/keys"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/exoplanets"
)

// Front is the front page: the icon beside the app's name over its tagline,
// then the subjects' tiles.
type Front struct {
	Mark        image.Rectangle
	NameY, TagY int
	Tiles       []Tile
}

// Tile is a subject's: its drawing with its name and words, in the middle of a
// tile taller than it is wide, else beside the drawing.
type Tile struct {
	Box, Art image.Rectangle
	Name     image.Point
	Words    Column
	Middle   bool
}

func (g *Geometry) front() {
	const (
		top, foot, gap = 250, 220, 30
		markLeft       = 62
		markTop        = 32
		mark           = 176
	)
	g.Front = Front{Mark: rect(markLeft, markTop, mark, mark), NameY: 128, TagY: 196}
	n := len(application.Subjects)
	tall := g.Height - top - foot
	for i := range n {
		if g.Wide() {
			w := (g.Room() - gap*(n-1)) / n
			r := rect(Margin+i*(w+gap), top, w, tall)
			g.Front.Tiles = append(g.Front.Tiles, Tile{
				Box: r, Art: image.Rect(r.Min.X+60, r.Min.Y+60, r.Max.X-60, r.Max.Y-420), Middle: true,
				Name: image.Pt(r.Min.X+w/2, r.Max.Y-320), Words: Column{X: r.Min.X + 50, Room: w - 90, WordsY: r.Max.Y - 230},
			})
			continue
		}
		h := (tall - gap*(n-1)) / n
		r := rect(Margin, top+i*(h+gap), g.Room(), h)
		x := r.Min.X + 740
		g.Front.Tiles = append(g.Front.Tiles, Tile{
			Box: r, Art: rect(r.Min.X+50, r.Min.Y+50, 620, h-100),
			Name: image.Pt(x, r.Min.Y+180), Words: Column{X: x, Room: r.Dx() - 780, WordsY: r.Min.Y + 280},
		})
	}
}

// History is the cosmic history's page: the chart of size, the epochs and the
// chart of what there was, one over the other on one line of time.
type History struct {
	Column
	Size, Epochs, Made image.Rectangle
	// Read is the button's size; it goes under the figures.
	Read            image.Rectangle
	RowStep, RowGap int
}

// Snap is how near a named event a tap on a chart counts as on it (FR-022).
const Snap = 14

// Years is the line of years: from Left to Right on Y.
type Years struct{ Y, Left, Right int }

// YearsTall is how much height a tap on the line of years has, YearsUp of it
// over the line.
const (
	YearsTall = 110
	YearsUp   = 50
)

// Box is where a tap on the line counts.
func (y Years) Box() image.Rectangle {
	return rect(y.Left, y.Y-YearsUp, y.Right-y.Left, YearsTall)
}

// Solar is the Solar System's page on one date. The Sun is Left of the middle
// of the map to leave room for the buttons on it.
type Solar struct {
	Column
	Map   image.Rectangle
	Left  int
	Years Years
	// Read and Steps go under the figures, in one row when the steps have no
	// name over them.
	Read            image.Rectangle
	Steps           [3]image.Rectangle
	StepsNamed      bool
	RowStep, RowGap int
}

func (s *Solar) years(y int) {
	const inset = 50
	s.Years = Years{Y: y, Left: s.Map.Min.X + inset, Right: s.Map.Max.X - inset}
}

// MapButton is the place of the button numbered i on a map.
func MapButton(m image.Rectangle, i int) image.Rectangle {
	const side, step, top, edge = 116, 126, 24, 140
	return rect(m.Max.X-edge, m.Min.Y+top+i*step, side, side)
}

// Pair is the Solar System on two dates: the Sun is Middle from each map's
// left edge and the date and the distances go in Lines.
type Pair struct {
	Maps   [2]image.Rectangle
	Middle int
	Lines  [2]Column
	Years  Years
	One    image.Rectangle
	Steps  [3]image.Rectangle
}

// Exoplanets is the catalogue's page: a chart with the buttons that choose it
// and the list of a year's planets.
type Exoplanets struct {
	Chart   image.Rectangle
	Toggles [2]image.Rectangle
	NoteY   int
	List    Column
	// RowsTop is where the rows start, HintStep further down for each line
	// of what the filter chose.
	HintStep, RowsTop, RowH, Count int
}

// Row is the place of row i with a filter's name taking so many lines.
func (e Exoplanets) Row(i, lines int) image.Rectangle {
	return rect(e.List.X, e.RowsTop+lines*e.HintStep+i*e.RowH, e.List.Room, e.RowH)
}

// Arrow is the place of the arrow to the page before or after, i being 0 or 1.
func (e Exoplanets) Arrow(i, lines int) image.Rectangle {
	const w, h, down = 140, 96, 24
	r := rect(e.List.X, e.Row(e.Count, lines).Min.Y+down, w, h)
	return r.Add(image.Pt(i*(e.List.Room-w), 0))
}

// Card is the page of one planet of another star.
type Card struct {
	Column
	Drawing image.Rectangle
	NoteY   int
	Back    image.Rectangle
	RowStep int
}

// Lists is where a list's parts sit: the button over the bookmarks, a list's
// rows and the search's over its keys.
type Lists struct {
	Action      image.Rectangle
	Rows, Found []image.Rectangle
	Typed       image.Rectangle
	Keys        []keys.Key
}

// letters are the rows of the search's board: planets have figures in their
// names.
var letters = []string{"1234567890", "qwertyuiop", "asdfghjkl", "zxcvbnm"}

const (
	listTop   = 150
	rowHeight = 150
	gap       = 20
)

func (g *Geometry) lists() {
	const (
		actionH = 110
		typedH  = 110
	)
	bar := g.Reader.StoryBack.Min.Y - gap
	l := &g.Lists
	l.Action = rect(Margin, listTop, g.Room(), actionH)
	for y := l.Action.Max.Y + gap; y+rowHeight <= bar; y += rowHeight {
		l.Rows = append(l.Rows, rect(Margin, y, g.Room(), rowHeight))
	}
	l.Typed = rect(Margin, listTop, g.Room(), typedH)
	board := bar - keys.Tall(letters)
	l.Keys = keys.Board(image.Pt(Margin, board), g.Room(), letters)
	across := 1
	if g.Wide() {
		across = 2
	}
	w := (g.Room() - (across-1)*Margin) / across
	for y := l.Typed.Max.Y + gap; y+rowHeight <= board; y += rowHeight {
		for i := range across {
			l.Found = append(l.Found, rect(Margin+i*(w+Margin), y, w, rowHeight))
		}
	}
}

// FilterUp is how far over its answers a question's baseline is.
const FilterUp = 24

func (g *Geometry) filter() {
	const (
		across      = 3
		high, title = 120, 90
		between     = 40
	)
	answers := []int{1 + int(exoplanets.Ways), exoplanets.WidthChoices, exoplanets.DistanceChoices}
	w := (g.Room() - (across-1)*gap) / across
	y := listTop
	for _, n := range answers {
		y += title
		var out []image.Rectangle
		for i := range n {
			out = append(out, rect(Margin+i%across*(w+gap), y+i/across*(high+gap), w, high))
		}
		g.Filter = append(g.Filter, out)
		y = out[n-1].Max.Y + between
	}
	back := g.Reader.StoryBack
	g.Apply = image.Rect(back.Max.X+between, back.Min.Y, g.Right(), back.Max.Y)
}

// What the pads' own keys do: a unit by its place among the application's,
// else the date is entered or today's.
const (
	Unit  = keys.Own
	Enter = keys.Own + 100 + iota
	Today
)

// Pad is a pad: the fields typed in, its keys and the baselines of the lines
// under them, each with its name over it.
type Pad struct {
	Fields []image.Rectangle
	Keys   []keys.Key
	NoteY  int
}

// pads places the pads: digits in three columns, w by h each, with the keys
// that enter beside them.
func (g *Geometry) pads(w, h, fieldsTop, top int) {
	const (
		apart   = 24
		three   = 3
		nine    = 9
		rows    = 4
		besideW = 440
		fieldH  = 120
		noteUp  = 60
	)
	left := (g.Width - three*(w+apart) - besideW) / 2
	digit := func(column, row, wide int) image.Rectangle {
		return rect(left+column*(w+apart), top+row*(h+apart), wide*w+(wide-1)*apart, h)
	}
	beside := func(row, tall int) image.Rectangle {
		return rect(left+three*(w+apart), top+row*(h+apart), besideW, tall*h+(tall-1)*apart)
	}
	var digits []keys.Key
	for i := range nine {
		digits = append(digits, keys.Key{Box: digit(i%three, i/three, 1), Types: string(rune('1' + i))})
	}
	digits = append(digits, keys.Key{Box: digit(0, three, 1), Types: "0"})
	digits = digits[:len(digits):len(digits)] // each pad adds its own
	width := three*(w+apart) + besideW
	pad := Pad{NoteY: g.Reader.StoryBack.Min.Y - noteUp}

	g.Time, g.Date = pad, pad
	g.Time.Fields = []image.Rectangle{rect(left, fieldsTop, width, fieldH)}
	g.Time.Keys = append(digits, keys.Key{Box: digit(1, three, 1), Types: application.Point}, keys.Key{Box: digit(2, three, 1), Does: keys.Delete, Label: "Delete"})
	for i, u := range application.Units {
		g.Time.Keys = append(g.Time.Keys, keys.Key{Box: beside(i, 1), Does: Unit + keys.Doing(i), Label: u.Name})
	}
	each := (width - (three-1)*apart) / three
	for i := range three {
		g.Date.Fields = append(g.Date.Fields, rect(left+i*(each+apart), fieldsTop, each, fieldH))
	}
	g.Date.Keys = append(digits, keys.Key{Box: digit(1, three, 2), Does: keys.Delete, Label: "Delete"},
		keys.Key{Box: beside(0, rows/2), Does: Enter, Label: "Enter"}, keys.Key{Box: beside(rows/2, rows/2), Does: Today, Label: "Today"})
}
