// Package paint draws the atlas's frames in one layout, each with the places on
// it that answer a tap, so that what is drawn and what answers cannot differ.
// It places what the application worded; it words nothing itself but its own
// buttons and the names of its charts.
package paint

import (
	"fmt"
	"image"
	"image/color"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/text"
	"remarkablepro-common/ui/album"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/reader"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/spots"

	"inkcosmos/internal/application"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/theme"
)

// Act is what a tap asks for. The comment beside one that needs it says what a
// Spot's At is.
type Act int

const (
	Go       Act = iota + 1 // the control along the foot
	Menu                    // the corner menu
	Back                    // to what was showing before
	Turn                    // the page to turn to
	Open                    // the subject's place among those with a tile
	Move                    // -1 for earlier, 1 for later
	Read                    // the article
	Alone                   // one time again
	Chart                   // the place along the history's charts
	Year                    // the place along the line of years
	Body                    // the planet
	View                    // the view's place among those offered
	Stride                  // the step of the arrows
	Run                     // the date by itself or stop it
	Found                   // the place along the chart of years
	BySize                  // 1 for the chart of width and orbit
	From                    // the list's first row
	Look                    // the thing's place in its catalogue
	ToList                  // from a planet to its year
	Sort                    // the kind of nebula, 0 for all
	Fill                    // the screen with the picture
	Pick                    // the answer; the question is over it in the hundreds
	Apply                   // the filter's answers
	Key                     // the key's place on the keyboard or pad showing
	Field                   // the date's field
	Keep                    // the page
	Bookmark                // the bookmark
	Remove                  // the bookmark
	Class                   // the class of star
	Group                   // the group's place
	Tale                    // a star's life
	Part                    // the black hole's part
	Stage                   // the stage of a star's life
	Follow                  // to where the stage is told further
)

// answers is how far apart the questions' answers are numbered.
const answers = 100

// Picked is the question and the answer a Pick is of.
func Picked(at int) (question, answer int) { return at / answers, at % answers }

// Spot is a place on a frame that answers a tap.
type Spot = spots.Spot[Act]

// Drawn is a frame with the places on it that answer. Cut are the words that
// had to be shortened to fit, of which there are none.
type Drawn struct {
	Frame *image.RGBA
	Spots []Spot
	Cut   []string
}

// menuButtons are the menu's buttons in their places, all but Close, which
// names the app.
var menuButtons = [layout.MenuButtons]string{
	layout.MenuFigures: application.FiguresName, layout.MenuAbout: screens.AboutLabel,
	layout.MenuLicence: screens.LicenceLabel, layout.MenuBack: screens.BackLabel,
}

// Credits are what About says the atlas ships from others (FR-003).
var Credits = []screens.Credit{
	{Project: "Positions: fitted to JPL's DE440", Terms: "Free to pass on"},
	{Project: "Planets of other stars: NASA Exoplanet Archive", Terms: "Its acknowledgement is in About these figures"},
	{Project: "Stars: the HYG database 4.4, by astronexus", Terms: "CC BY-SA 4.0"},
	{Project: "Pictures of nebulae: Wikimedia Commons", Terms: "Each one's maker and licence are under it"},
	{Project: "Words: Wikipedia", Terms: "CC BY-SA 4.0"},
}

// Painter draws frames in one layout's geometry.
type Painter struct {
	g       layout.Geometry
	fonts   *canvas.Fonts
	screens *screens.Painter
	reader  *screens.Painter
	about   screens.About
	// icon and mark are the app's icon as drawn on the pages and on the front
	// one; nil for none.
	icon, mark image.Image
	// whole and small are the nebulae's pictures.
	whole, small *album.Album[string]
}

// New is a painter drawing in g with fonts for the app about describes,
// showing the nebulae's pictures.
func New(g layout.Geometry, fonts *canvas.Fonts, about screens.About, pictures Pictures) *Painter {
	p := &Painter{g: g, fonts: fonts, about: about, screens: screens.NewPainter(g.Geometry, fonts), reader: screens.NewPainter(g.Reader, fonts)}
	p.whole, p.small = pictures.albums()
	if m := about.Mark; m != nil {
		at := func(r image.Rectangle) image.Image { return canvas.Fit(m, canvas.Inside(m.Bounds().Size(), r.Size())) }
		p.icon, p.mark = at(g.Icon), at(g.Front.Mark)
	}
	return p
}

// Has reports whether every style an article is drawn in has a letter for r.
func Has(fonts *canvas.Fonts) func(rune) bool {
	return func(r rune) bool { return fonts.Has(r, canvas.Sans, canvas.SansBold, canvas.SerifItalic) }
}

// Geometry is where everything sits; Shared where the shared screens' parts do.
func (p *Painter) Geometry() layout.Geometry { return p.g }
func (p *Painter) Shared() screens.Geometry  { return p.g.Geometry }

// Menu draws the corner menu (FR-010).
func (p *Painter) Menu() *image.RGBA {
	labels := menuButtons
	labels[layout.MenuClose] = screens.CloseLabel(p.about.Title)
	return p.screens.Menu(labels[:])
}

// About draws the About screen.
func (p *Painter) About(a screens.About) *image.RGBA { return p.screens.About(a) }

// Choices draws a list of choices.
func (p *Painter) Choices(title string, labels []string, marked int) *image.RGBA {
	return p.screens.Choices(title, labels, marked)
}

// Story and Licence draw a page of the licence or of the figures' sources,
// whose Back goes back to the menu.
func (p *Painter) Story(v story.View, page int) *image.RGBA {
	return p.screens.Story(v, page, screens.BackLabel)
}

func (p *Painter) Licence(v story.View, page int) *image.RGBA { return p.Story(v, page) }

// StoryPages is how many pages they take.
func (p *Painter) StoryPages(v story.View) int { return p.screens.StoryPages(v) }

// Message draws a screen that says something in words, with the menu's
// button.
func (p *Painter) Message(title, detail string) Drawn {
	return Drawn{Frame: p.screens.Fault(title, detail, p.g.MenuControl), Spots: []Spot{{Box: p.g.MenuControl, Act: Menu}}}
}

// Lay splits an article into this layout's pages.
func (p *Painter) Lay(v story.View) screens.StoryLayout { return p.reader.LayStory(v) }

// Article draws a page of an article laid out by Lay (FR-012).
func (p *Painter) Article(r reading.Reading, l screens.StoryLayout, page int) Drawn {
	s := p.on(reader.Page(p.reader, p.g.Reader, p.fonts, r, l, page, ""))
	s.Turns(s.g.Reader, page, l.Pages(), Back, Turn)
	return s.menu()
}

// sheet is a frame being drawn.
type sheet struct {
	spots.Sheet[Act]
	p *Painter
	g layout.Geometry
}

func (p *Painter) on(c canvas.Canvas) *sheet {
	return &sheet{Sheet: spots.Sheet[Act]{Canvas: c}, p: p, g: p.g}
}

func (p *Painter) sheet() *sheet { return p.on(canvas.NewWhite(p.fonts, p.g.Width, p.g.Height)) }

// menu draws the corner menu's button alone along the foot and answers the
// frame.
func (s *sheet) menu() Drawn {
	screens.MenuControl(s.Canvas, s.g.MenuControl)
	s.Spot(s.g.MenuControl, Menu, 0)
	return Drawn{Frame: s.Img, Spots: s.Spots, Cut: s.Cut}
}

const ruleWidth = 3

// foot draws the credit over a subject's controls and answers the frame. y is
// how far down the page's own parts reach, which is not into the credit.
func (s *sheet) foot(of application.Subject, credit string, y int) Drawn {
	return s.footed(controls[of], of.String(), credit, y)
}

// footed is foot for the page called name with its own controls.
func (s *sheet) footed(of []control, name, credit string, y int) Drawn {
	if y > s.g.Foot() {
		s.Cut = append(s.Cut, fmt.Sprintf("the foot of %s by %d px", name, y-s.g.Foot()))
	}
	s.label(credit, s.g.Width/2, s.g.CreditY, s.g.Room(), s.g.CreditPx, canvas.Sans, canvas.Middle)
	s.Fill(image.Rect(0, s.g.NavRule, s.g.Width, s.g.NavRule+ruleWidth), theme.Black)
	labels, before := make([]string, len(of)), len(s.Spots)
	for i, c := range of {
		labels[i] = c.label
	}
	sign := func(c canvas.Canvas, i int, _ bool) { of[i].sign.draw(c) }
	s.Foot(s.p.screens, screens.Foot{Labels: labels, Sign: sign, Left: layout.Margin, Top: s.g.NavY, Menu: s.g.MenuControl}, screens.NoControl, Go, Menu)
	for i, c := range of { // what each is among the layout's, not its place
		s.Spots[before+i].At = c.nav
	}
	return Drawn{Frame: s.Img, Spots: s.Spots, Cut: s.Cut}
}

// head draws the head of a subject's page: the icon, its name over the app's
// and the word for its kind of figure (FR-002).
func (s *sheet) head(of application.Subject) { s.titled(of.String(), of.Kind()) }

// under is head for a page called name under a subject's own, which says whose
// where there is room.
func (s *sheet) under(name string, of application.Subject) {
	if !s.g.Wide() {
		s.titled(name, "")
		return
	}
	s.titled(name, of.String())
}

func (s *sheet) titled(name, kind string) {
	mid := s.g.Width / 2
	s.picture(s.p.icon, s.g.Icon)
	s.StyledText(name, mid, layout.TitleY, layout.TitlePx, canvas.SerifBold, theme.Black, canvas.Middle)
	s.StyledText(s.p.about.Title, mid, layout.AppNameY, layout.CreditPx, canvas.SerifItalic, theme.Black, canvas.Middle)
	if s.g.Wide() {
		s.StyledText(kind, layout.KindLeft, layout.KindY, layout.ReadPx, canvas.Sans, theme.Black, canvas.Start)
	} else {
		s.StyledText(kind, s.g.Width-layout.KindRight, layout.KindY, layout.LabelPx, canvas.Sans, theme.Black, canvas.End)
	}
	s.Fill(image.Rect(0, layout.HeadRule, s.g.Width, layout.HeadRule+ruleWidth), theme.Black)
}

// picture draws the icon in the middle of r, if there is one.
func (s *sheet) picture(img image.Image, r image.Rectangle) {
	if img != nil {
		size := img.Bounds().Size()
		s.Picture(img, screens.Rect(r.Min.X+(r.Dx()-size.X)/2, r.Min.Y+(r.Dy()-size.Y)/2, size.X, size.Y))
	}
}

// when draws the time shown between its arrows.
func (s *sheet) when(h application.Heading) {
	at := s.g.When
	s.Arrow(at.Earlier, -1, h.Earlier, Move, -1)
	s.Arrow(at.Later, 1, h.Later, Move, 1)
	s.shrunk(h.Big, at.Big, at.Room, canvas.SansBold, canvas.Middle, layout.BigPx, layout.LabelPx)
	s.label(h.Small, at.Small.X, at.Small.Y, at.Room, layout.LeastPx, canvas.Sans, canvas.Middle)
}

// label draws one line, cut to room.
func (s *sheet) label(words string, x, y, room, px int, st canvas.Style, a canvas.Anchor) {
	fitted := text.FitWords(words, s.StyledFits(room, px, st))
	if fitted != words {
		s.Cut = append(s.Cut, words)
	}
	s.StyledText(fitted, x, y, px, st, theme.Black, a)
}

// shrunk draws one line at the largest size from one to another that room
// holds.
func (s *sheet) shrunk(words string, at image.Point, room int, st canvas.Style, a canvas.Anchor, from, to int) {
	px := from
	for px > to && s.StyledWidth(words, px, st) > room {
		px--
	}
	s.label(words, at.X, at.Y, room, px, st, a)
}

// edged draws a line with a white edge, so that it reads on any colour or line
// (NFR-COLOUR-002).
func (s *sheet) edged(words string, x, y, px int, st canvas.Style, a canvas.Anchor) {
	const edge = 4
	for dx := -edge; dx <= edge; dx += edge {
		for dy := -edge; dy <= edge; dy += edge {
			s.StyledText(words, x+dx, y+dy, px, st, theme.White, a)
		}
	}
	s.StyledText(words, x, y, px, st, theme.Black, a)
}

// warn says something in the colour of notes, in most lines of room; it answers
// the next baseline.
func (s *sheet) warn(words string, at image.Point, room, most int) int {
	const px, st = layout.LabelPx, canvas.SansBold
	s.Fit(words, room, most, px, st)
	for _, l := range s.Wrapped(words, room, most, px, st) {
		s.SolidText(l, at.X, at.Y, px, st, theme.Note, canvas.Start)
		at.Y += layout.LabelStep
	}
	return at.Y
}

// words draws a title and what is said beneath it in a column; it answers the
// baseline of the last line.
func (s *sheet) words(c layout.Column, title, said string) int {
	s.title(c, title)
	return s.said(said, c.X, c.WordsY, c.Room) - layout.Step
}

// title draws a column's title.
func (s *sheet) title(c layout.Column, title string) {
	s.shrunk(title, image.Pt(c.X, c.TitleY), c.Room, canvas.SansBold, canvas.Start, layout.NamePx, layout.LabelPx)
}

// said draws sentences down to the foot of the page at most; it answers the
// next baseline.
func (s *sheet) said(words string, x, y, room int) int {
	return s.Block(words, image.Pt(x, y), room, layout.Step, (s.g.Foot()-y)/layout.Step+1, layout.ReadPx, canvas.Sans)
}

// facts draws figures from the baseline y, a rule under each; it answers the
// next baseline. A figure is made smaller to
// stand beside its name, else goes under it.
func (s *sheet) facts(all []application.Fact, x, y, room, step int) int {
	return s.figures(all, x, y, room, step, layout.ReadPx)
}

// figures is facts in letters px tall.
func (s *sheet) figures(all []application.Fact, x, y, room, step, px int) int {
	const apart, ruleDown, under = 20, 22, 44
	for _, f := range all {
		s.StyledText(f.Name, x, y, px, canvas.Sans, theme.Black, canvas.Start)
		beside := room - s.StyledWidth(f.Name, px, canvas.Sans) - apart
		if s.StyledWidth(f.Value, min(px, layout.LabelPx), canvas.SansBold) > beside {
			y, beside = y+layout.Step, room
		}
		s.shrunk(f.Value, image.Pt(x+room, y), beside, canvas.SansBold, canvas.End, px, layout.LabelPx)
		if f.Under != "" {
			y = s.Block(f.Under, image.Pt(x, y+under), room, layout.LeastStep, 2, layout.LeastPx, canvas.Sans) - layout.LeastStep
		}
		s.thin(x, x+room, y+ruleDown)
		y += step
	}
	return y
}

// thin draws a thin line across.
func (s *sheet) thin(from, to, y int) { s.Fill(image.Rect(from, y, to, y+2), theme.Line) }

// marker draws the red triangle that marks the time shown, its tip at x, y.
func (s *sheet) marker(x, y float64) {
	const half, tall = 24, 40
	points := [][2]float64{{x - half, y - tall}, {x + half, y - tall}, {x, y}}
	s.Polygon(points, theme.Marker)
	screens.Strokes(s.Canvas, theme.Black, 2, append(points, points[0]))
}

// dot draws a disc with a black edge.
func (s *sheet) dot(x, y, r, edge float64, col color.Color) {
	s.Disc(x, y, r, theme.Black)
	s.Disc(x, y, r-edge, col)
}

// between is the pixel at a part of the way from one to another.
func between(from, to int, part float64) float64 { return float64(from) + part*float64(to-from) }
