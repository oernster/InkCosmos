package layout

import (
	"image"

	"remarkablepro-common/ui/keys"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/sky"
)

// Sky is the page of the sky over a place: the drawing over the buttons that say
// how far an arrow goes, with what is told of the body looked at.
type Sky struct {
	Box   image.Rectangle
	Moves Said // the words before the steps
	Steps []image.Rectangle
	Views []image.Rectangle
	// Place is the place's name; where In has room, its region and country go
	// there and else after its name.
	Place  Named
	In     Named
	Change image.Rectangle
	Title  Said
	// Words are not said where they have no size.
	WordsY, Room int
	Words        []Size
	// FactsY is the figures' first baseline where no words are; they stand
	// FactsAcross to a line, FactsRoom wide.
	FactsY, FactsAcross, FactsRoom, FactsStep, FactsPx int
	Note                                               Next
	Read                                               image.Rectangle
}

// Rising is the page of rising and setting: a day across with a row for each body
// and when it rises and sets at the end of it.
type Rising struct {
	Views  []image.Rectangle
	Place  Named
	Change image.Rectangle
	Rows   []image.Rectangle
	// From and To are the ends of the day; Rises and Sets the middles of the
	// columns, Each as wide as a time may be.
	From, To, Rises, Sets, Each int
	HeadY, HoursY, NoteY        int
	NotePx                      int
}

// Named is a name about the middle of a line, in the first of its sizes that
// holds it.
type Named struct {
	X, Middle, Room int
	Sizes           []Size
}

// Place is the screen that asks for a place: the box typed in over the cities
// found, a button, a note and the keys.
type Place struct {
	Typed image.Rectangle
	Rows  []image.Rectangle
	// InX is where a city's region goes from its row's left edge.
	InX, TextX, NameDown int
	// Told is what is said while no city is listed; Forget is a button there.
	Told     Said
	Forget   image.Rectangle
	Now      Named // beside it, which place is set
	Position image.Rectangle
	Note     Said
	Keys     []keys.Key
	Back     image.Rectangle
}

const (
	skySteps, skyViews = int(application.SkySteps), 2
	// changeWide is how wide the button that changes the place is.
	changeWide = 260
	// placeAfter is where a place's name goes beside the views' buttons.
	viewsWide, placeAfter = 760, 790
	fromName              = 20 // from a name to the button after it
)

// oneLine are the sizes of a place's name beside buttons.
var oneLine = []Size{{46, 0, 1}, {34, 38, 2}, {LeastPx, 34, 3}}

func (g *Geometry) sky(x, room, viewsAt, viewTall int) Sky {
	const down, tall, before = 16, 88, 420
	const wordsDown = 60
	s := g.Sky
	y := s.Box.Max.Y + down
	s.Moves = Said{image.Pt(s.Box.Min.X, y+wordsDown), before, Size{46, 0, 1}}
	s.Steps = across(skySteps, skySteps, s.Box.Min.X+before, y, s.Box.Dx()-before, tall, gap, 0)
	s.Views = across(skyViews, skyViews, x, viewsAt, room, viewTall, gap, 0)
	return s
}

func (g *Geometry) wideSky(side Column) {
	const viewsY, viewTall = 150, 92
	g.Sky.Box = rect(40, 150, 1290, 1136)
	s := g.sky(side.X, side.Room, viewsY, viewTall)
	s.Change = rect(side.X+side.Room-changeWide, 270, changeWide, viewTall)
	s.Place = Named{side.X, 304, side.Room - changeWide - fromName, []Size{{NamePx, 0, 1}, {LabelPx, 44, 2}, {LeastPx, 34, 2}}}
	s.In = Named{side.X, 384, side.Room, []Size{{LabelPx, 0, 1}, {LeastPx, 34, 2}}}
	s.Title = Said{image.Pt(side.X, 490), side.Room, Size{NamePx, 0, 1}}
	s.WordsY, s.Room = 560, side.Room
	s.Words = []Size{{LongPx, 57, 5}, {LabelPx, 50, 6}, {AxisPx, 45, 7}}
	s.FactsAcross, s.FactsRoom, s.FactsStep, s.FactsPx = 1, side.Room, 72, ReadPx
	s.Note = Next{4, Size{ComingPx, 46, 3}}
	s.Read = rect(side.X, 1290, side.Room, 100)
	g.Sky = s
	g.rising(Margin, g.Room(), viewsY, 122, 440, 120, 330, 200)
	g.Rising.NotePx = AxisPx
}

func (g *Geometry) tallSky(side Column) {
	const viewsY, viewTall = 1438, 88
	g.Sky.Box = rect(60, 264, 1500, 1060)
	s := g.sky(side.X, viewsWide, viewsY, viewTall)
	s.Change = rect(side.X+side.Room-changeWide, viewsY, changeWide, viewTall)
	s.Place = Named{side.X + placeAfter, viewsY + viewTall/2, side.Room - placeAfter - changeWide - fromName, oneLine}
	s.Title = Said{image.Pt(side.X, 1602), 960, Size{56, 0, 1}}
	s.Room = side.Room
	s.FactsY, s.FactsAcross, s.FactsRoom, s.FactsStep, s.FactsPx = 1694, 2, 730, 66, 46
	s.Note = Next{0, Size{ComingPx, 48, 2}}
	s.Read = rect(1040, 1554, 520, viewTall)
	g.Sky = s
	g.rising(side.X, side.Room, 264, 130, 370, 95, 275, 170)
	g.Rising.NotePx = 34
}

// rising places the page: under is what the hours and the note take, times the
// width of the columns of times whose middles are riseIn and setIn into it.
func (g *Geometry) rising(x, room, top, under, times, riseIn, setIn, each int) {
	const (
		viewTall          = 92
		head, rowsDown    = 196, 8
		names             = 270
		footRoom          = 80
		headUp            = 14
		hoursDown, noteAt = 52, 100
	)
	r := Rising{
		Views:  across(skyViews, skyViews, x, top, viewsWide, viewTall, gap, 0),
		Change: rect(x+room-changeWide, top, changeWide, viewTall),
		Place:  Named{x + placeAfter, top + viewTall/2, room - placeAfter - changeWide - fromName, oneLine},
		From:   x + names, To: x + room - times, HeadY: top + head - headUp, Each: each,
	}
	r.Rises, r.Sets = r.To+riseIn, r.To+setIn
	from := top + head + rowsDown
	tall := g.NavRule - footRoom - top - head - under
	const rows = int(sky.Bodies)
	for i := range rows {
		r.Rows = append(r.Rows, image.Rect(x, from+i*tall/rows, x+room, from+(i+1)*tall/rows))
	}
	r.HoursY, r.NoteY = from+tall+hoursDown, from+tall+noteAt
	g.Rising = r
}

func (g *Geometry) place() {
	const (
		typedY, typedH, rowsY  = 160, 120, 310
		inside, nameDown, back = 20, 70, 110
		buttonDown, buttonH    = 30, 104
		noteDown, told         = 160, 70
		forgetUp, forgetW      = 20, 700
	)
	p := Place{Typed: rect(Margin, typedY, g.Room(), typedH), TextX: Margin + inside, NameDown: nameDown}
	rows, step := 5, 104
	p.InX = 560
	keysY := g.Height - Margin - keys.Tall(keys.Letters)
	p.Back = rect(g.Width-340, 24, 300, 84)
	if !g.Wide() {
		rows, step, p.InX = 8, 124, 480
		p.Back = rect(Margin, g.Height-Margin-back, g.Room(), back)
		keysY = p.Back.Min.Y - gap - keys.Tall(keys.Letters)
	}
	for i := range rows {
		p.Rows = append(p.Rows, rect(Margin, rowsY+i*step, g.Room(), step))
	}
	y := p.Rows[rows-1].Max.Y
	p.Told = Said{image.Pt(p.TextX, rowsY+told), g.Room() - inside - inside, Size{ReadPx, Step, rows}}
	p.Forget = rect(Margin, y-buttonH-forgetUp, forgetW, buttonH)
	p.Now = Named{p.Forget.Max.X + inside, p.Forget.Min.Y + buttonH/2, g.Right() - p.Forget.Max.X - inside, []Size{{ReadPx, 0, 1}, {ComingPx, 44, 2}, {LeastPx, 34, 3}}}
	p.Position = rect(Margin, y+buttonDown, g.Room(), buttonH)
	p.Note = Said{image.Pt(g.Width/2, p.Position.Min.Y+noteDown), g.Room(), Size{AxisPx, 0, 1}}
	p.Keys = keys.Board(image.Pt(Margin, keysY), g.Room(), keys.Letters)
	g.Place = p
}
