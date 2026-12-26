// Package layout is where everything sits on the atlas's screens, in pixels, in
// each layout: the places of the approved mock-ups and of the screens drawn to
// match them. It draws nothing.
package layout

import (
	"image"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/screens"
)

// The corner menu's buttons, top to bottom (FR-010).
const (
	MenuFigures = iota
	MenuAbout
	MenuLicence
	MenuClose
	MenuBack
	MenuButtons
)

// The controls along the foot of a subject's page, left to right: the second
// and third are the subject's own. The front page has the last alone.
const (
	NavContents = iota
	NavFirst
	NavSecond
	NavBookmarks
	NavAll // from one of a list back to all of them
)

// Margin is the empty edge at each side of every screen.
const Margin = 40

// Type sizes in pixels (NFR-LEGIBLE-001): sentences, buttons and figures are
// ReadPx or more, a long passage LongPx; what is smaller labels a drawing, notes,
// counts or credits.
const (
	ReadPx   = 52
	NamePx   = 60
	TitlePx  = 64
	AppPx    = 120
	BigPx    = 50
	LongPx   = 44
	ChoicePx = 42
	LabelPx  = 40
	ComingPx = 38 // the list of what is ahead
	AxisPx   = 36
	CreditPx = 32
	LeastPx  = 30
)

// Step is from one line of ReadPx to the next; those of the smaller sizes
// follow.
const (
	Step      = 66
	LongStep  = 56
	LabelStep = 50
	LeastStep = 40
)

// The head of every page: the icon, the title over the app's name and the
// rule beneath them.
const (
	TitleY    = 66
	AppNameY  = 112
	KindY     = 80
	HeadRule  = 126
	headSide  = 100
	headLeft  = 42
	headTop   = 12
	KindLeft  = 180
	KindRight = 60 // from the right edge, in portrait
)

func rect(x, y, w, h int) image.Rectangle { return screens.Rect(x, y, w, h) }

// When is the time a page shows with an arrow either side.
type When struct {
	Earlier, Later image.Rectangle
	Big, Small     image.Point // the middles of the two baselines
	Room           int
}

func when(x, y, w int) When {
	const (
		arrowW, arrowH = 140, 104
		bigY, smallY   = 58, 98
		inside         = 5 // from an arrow to the words
	)
	return When{
		Earlier: rect(x, y, arrowW, arrowH), Later: rect(x+w-arrowW, y, arrowW, arrowH),
		Big: image.Pt(x+w/2, y+bigY), Small: image.Pt(x+w/2, y+smallY), Room: w - 2*(arrowW+inside),
	}
}

// Column is where a page's words and figures go: from X, Room wide, their
// title on the baseline TitleY and the first words under it at WordsY.
type Column struct{ X, Room, TitleY, WordsY int }

// Geometry is one layout. The embedded one is the shared screens'; Reader the
// shared story page as the article and the lists use it.
type Geometry struct {
	screens.Geometry
	Reader screens.Geometry

	NavRule, NavY, CreditY, CreditPx int
	MenuControl                      image.Rectangle
	Icon                             image.Rectangle
	When                             When

	Front      Front
	History    History
	Solar      Solar
	Pair       Pair
	Exoplanets Exoplanets
	Card       Card
	Nebulae    Gallery
	Photograph Photograph
	Galaxies   Galaxies
	Kinds      Kinds
	Lives      Lives
	Nearby     Nearby
	Future     Future
	Eclipses   Eclipses
	Eclipse    Eclipse
	Sky        Sky
	Rising     Rising
	Place      Place
	Lists      Lists
	// Filter are the answers' buttons, a set for each question; each has its
	// question over it. Apply is beside Back.
	Filter [][]image.Rectangle
	Apply  image.Rectangle
	// Time, Date, Moment and Position are the pads; Moment is a date with a time of
	// day.
	Time, Date, Moment, Position Pad
}

// Wide reports whether g is the landscape layout.
func (g Geometry) Wide() bool { return g.Width > g.Height }

// Right is the edge everything ends at.
func (g Geometry) Right() int { return g.Width - Margin }

// Room is the width between the margins.
func (g Geometry) Room() int { return g.Width - Margin - Margin }

// Foot is the lowest a page's own parts reach: the credit is under it.
func (g Geometry) Foot() int { return g.CreditY - g.CreditPx }

// For is the geometry of layout l.
func For(l surface.Layout) Geometry {
	if l == surface.Portrait {
		return Portrait
	}
	return Landscape
}

const (
	footTall = 156 // from the rule over the controls to the frame's foot
	navDrop  = 40
	creditUp = 36
	menuBars = 64
	barUp    = 176 // from that rule up to the buttons that turn pages
	// kindsFoot is from that rule up to the foot of a group's kinds.
	kindsFoot = 80
)

// base fills in what both layouts share.
func base(l surface.Layout) Geometry {
	g := Geometry{Geometry: screens.For(l, MenuButtons)}
	g.NavRule = g.Height - footTall
	g.NavY, g.CreditY = g.NavRule+navDrop, g.NavRule-creditUp
	g.MenuControl = rect(g.Right()-menuBars, g.NavY, menuBars, screens.FootHeight)
	g.Icon = rect(headLeft, headTop, headSide, headSide)
	g.Reader = g.Paged(Margin, g.NavRule-barUp, 0)
	g.front()
	g.nebulae()
	g.lists()
	g.filter()
	g.place()
	return g
}

// The two layouts.
var (
	Landscape = landscape()
	Portrait  = portrait()
)

func landscape() Geometry {
	g := base(surface.Landscape)
	g.CreditPx = CreditPx
	g.When = when(1400, 10, 720)
	side := Column{X: 1370, Room: 750, TitleY: 210, WordsY: 292}
	g.History = History{
		Column: side, Read: rect(side.X, 0, side.Room, 110), RowStep: 78, RowGap: 40,
		Size: image.Rect(190, 200, 1310, 630), Epochs: image.Rect(190, 660, 1310, 716), Made: image.Rect(190, 800, 1310, 1230),
	}
	g.Solar = Solar{Column: side, Map: rect(40, 150, 1290, 1060), Lines: 5, RowStep: 72, RowGap: 24, Read: rect(side.X, 0, 490, 110), Run: rect(side.X+510, 0, 240, 110), Steps: steps(1370, 0, 238, 100, 256), StepsNamed: true}
	g.Solar.years(1268)
	g.Pair = Pair{
		Maps:  [2]image.Rectangle{rect(40, 150, 1030, 860), rect(1090, 150, 1030, 860)},
		Lines: [2]Column{{X: 40, Room: 970, WordsY: 1066}, {X: 1090, Room: 970, WordsY: 1066}},
		Years: Years{Y: 1200, Left: 90, Right: 2070}, One: rect(40, 1276, 700, 100), Steps: steps(1370, 1276, 238, 100, 256),
	}
	g.Exoplanets = Exoplanets{
		Chart: image.Rect(150, 210, 1310, 1130), Toggles: [2]image.Rectangle{rect(150, 1230, 570, 100), rect(740, 1230, 570, 100)}, NoteY: 1376,
		List: side, HintStep: 44, RowsTop: 276, RowH: 100, Count: 9,
	}
	g.Exoplanets.List.TitleY = 200
	g.Card = Card{Drawing: rect(40, 150, 1290, 1060), NoteY: 1264, Column: side, Back: rect(side.X, 1284, side.Room, 100), RowStep: 78}
	g.Photograph = widePhotograph(side)
	g.Kinds = wideKinds(side, g.NavRule-kindsFoot)
	g.Lives = wideLives(side)
	g.Nearby = wideNearby(side)
	g.Future = wideFuture(side)
	g.wideEclipses(side)
	g.wideGalaxies(side)
	g.wideSky(side)
	g.pads(300, 116, 200, 380)
	return g
}

func portrait() Geometry {
	g := base(surface.Portrait)
	g.CreditPx = LeastPx
	g.When = when(300, 142, 1020)
	side := Column{X: 60, Room: 1500}
	at := func(title, words int) Column { side.TitleY, side.WordsY = title, words; return side }
	g.History = History{
		Column: at(1186, 1258), Read: rect(side.X, 0, side.Room, 100), RowStep: 72, RowGap: 16,
		Size: image.Rect(190, 320, 1560, 640), Epochs: image.Rect(190, 668, 1560, 724), Made: image.Rect(190, 806, 1560, 1070),
	}
	g.Solar = Solar{Column: at(1296, 1366), Map: rect(60, 270, 1500, 840), Lines: 2, RowStep: 70, RowGap: 14, Read: rect(side.X, 0, 430, 96), Run: rect(side.X+450, 0, 230, 96), Steps: steps(780, 0, 252, 96, 264)}
	g.Solar.years(1168)
	g.Pair = Pair{
		Maps:  [2]image.Rectangle{rect(60, 270, 1500, 680), rect(60, 970, 1500, 680)},
		Lines: [2]Column{{X: 740, Room: 540, WordsY: 500}, {X: 740, Room: 540, WordsY: 1200}},
		Years: Years{Y: 1716, Left: 110, Right: 1510}, One: rect(60, 1810, 600, 96), Steps: steps(720, 1810, 272, 96, 284),
	}
	g.Exoplanets = Exoplanets{
		Chart: image.Rect(190, 340, 1560, 930), Toggles: [2]image.Rectangle{rect(60, 1030, 740, 96), rect(820, 1030, 740, 96)}, NoteY: 1164,
		List: at(1226, 0), HintStep: 40, RowsTop: 1286, RowH: 96, Count: 5,
	}
	g.Card = Card{Drawing: rect(60, 150, 1500, 700), NoteY: 896, Column: at(1000, 1072), Back: rect(side.X, 1810, side.Room, 96), RowStep: 72}
	g.Photograph = tallPhotograph(side)
	g.Kinds = tallKinds(side, g.NavRule-kindsFoot)
	g.Lives = tallLives(side)
	g.Nearby = tallNearby(side)
	g.Future = tallFuture(side)
	g.tallEclipses(side)
	g.tallGalaxies(side)
	g.tallSky(side)
	g.pads(280, 150, 240, 620)
	return g
}

func steps(x, y, w, h, step int) (out [3]image.Rectangle) {
	for i := range out {
		out[i] = rect(x+i*step, y, w, h)
	}
	return out
}
